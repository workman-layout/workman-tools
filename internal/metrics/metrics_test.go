package metrics

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/fingers"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
	"github.com/workman-layout/workman-tools/internal/layout"
	"github.com/workman-layout/workman-tools/internal/sim"
)

var board = keymodel.New(settings.Default())

func run(t *testing.T, layoutName, text string) Metrics {
	t.Helper()
	l, err := layout.Builtin(layoutName)
	if err != nil {
		t.Fatal(err)
	}
	return Compute(sim.Type(text, sim.CommonSet(l), l, board), board)
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestEmpty(t *testing.T) {
	m := run(t, "qwerty", "")
	if m.Keystrokes != 0 || m.TravelM != 0 || m.SFUPct() != 0 || m.HandPct(fingers.Left) != 0 || m.MeanHandRun() != 0 {
		t.Errorf("%+v", m)
	}
}

func TestSFUFuelWorkman(t *testing.T) {
	// f-u, u-e, e-l: only u-e shares a finger (right middle).
	m := run(t, "workman", "fuel")
	if m.Keystrokes != 4 || m.Pairs != 3 || m.SameFinger != 1 {
		t.Errorf("%+v", m)
	}
	if !near(m.SFUPct(), 100.0/3) || !near(m.KeystrokesPerSFU(), 4) {
		t.Errorf("SFU %v per %v", m.SFUPct(), m.KeystrokesPerSFU())
	}
}

// With SFUIncludesSpaces, SFU divides by total keystrokes, spaces included.
func TestSFUIncludesSpaces(t *testing.T) {
	cfg := settings.Default().WithSFUSpaces()
	b := keymodel.New(cfg)
	l, err := layout.Builtin("qwerty")
	if err != nil {
		t.Fatal(err)
	}
	m := Compute(sim.Type("ed ed ed", sim.CommonSet(l), l, b), b)
	if !near(m.SFUPct(), 37.5) || !near(m.KeystrokesPerSFU(), 8.0/3) {
		t.Errorf("SFU %v per %v", m.SFUPct(), m.KeystrokesPerSFU())
	}
	if m := run(t, "qwerty", "ed ed ed"); !near(m.SFUPct(), 100) {
		t.Errorf("default SFU %v, want 100", m.SFUPct())
	}
}

// Under compat, pair rates divide by keystrokes, as the old applet did. A
// text where every pair is same-hand or same-finger shows the difference.
func TestPairRatesDenominator(t *testing.T) {
	cb := keymodel.New(settings.Compat())
	l, err := layout.Builtin("qwerty")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		text      string
		hand, fin float64 // per pair, then per keystroke
		sf        bool
	}{
		{"asdf asdf asdf", 100, 75, false},
		{"as as as", 100, 50, false},
		{"edcd edcd edcd", 100, 75, true},
		{"ed ed ed", 100, 50, true},
	} {
		def := run(t, "qwerty", c.text)
		old := Compute(sim.Type(c.text, sim.CommonSet(l), l, cb), cb)
		get := func(m Metrics) float64 {
			if c.sf {
				return m.SFUPct()
			}
			return m.SHUPct()
		}
		if !near(get(def), c.hand) || !near(get(old), c.fin) {
			t.Errorf("%q: per pair %v (want %v), per keystroke %v (want %v)", c.text, get(def), c.hand, get(old), c.fin)
		}
	}
}

func TestRepeatKeyIsSHUNotSFU(t *testing.T) {
	m := run(t, "qwerty", "ll")
	if m.Pairs != 1 || m.RepeatKey != 1 || m.SameFinger != 0 || m.SameHand != 1 || m.RollsIn+m.RollsOut != 0 {
		t.Errorf("%+v", m)
	}
	// Doubles do not lower the same-hand rate: both words are one-handed.
	for _, w := range []string{"atach", "attach"} {
		if got := run(t, "workman", w).SHUPct(); !near(got, 100) {
			t.Errorf("%s: SHU = %v, want 100", w, got)
		}
	}
}

func TestRepeatKeyCompatNotSHU(t *testing.T) {
	l, err := layout.Builtin("qwerty")
	if err != nil {
		t.Fatal(err)
	}
	b := keymodel.New(settings.Compat())
	m := Compute(sim.Type("ll", sim.CommonSet(l), l, b), b)
	if m.Pairs != 1 || m.RepeatKey != 1 || m.SameHand != 0 {
		t.Errorf("%+v", m)
	}
}

func TestPairsSpanIgnoredOnlyInCompat(t *testing.T) {
	// A tab is never typed. By default it ends the run like a space; in compat
	// e-t is a pair.
	m := run(t, "qwerty", "he\tthe")
	if m.Pairs != 3 || m.Bigrams[[2]string{"KeyE", "KeyT"}] != 0 {
		t.Errorf("default: pairs = %d, want 3 without e-t", m.Pairs)
	}
	l, err := layout.Builtin("qwerty")
	if err != nil {
		t.Fatal(err)
	}
	b := keymodel.New(settings.Compat())
	m = Compute(sim.Type("he\tthe", sim.CommonSet(l), l, b), b)
	if m.Pairs != 4 || m.Bigrams[[2]string{"KeyE", "KeyT"}] != 1 {
		t.Errorf("compat: pairs = %d, want 4 with e-t", m.Pairs)
	}
	m = run(t, "qwerty", "he the")
	if m.Pairs != 3 || m.Bigrams[[2]string{"KeyE", "KeyT"}] != 0 {
		t.Errorf("pairs = %d, want 3 without e-t", m.Pairs)
	}
}

func TestHandStrokes(t *testing.T) {
	// QWERTY "operation": o p e r a t i o n -> R R L L L L R R R: 3 strokes.
	m := run(t, "qwerty", "operation")
	// o,p right; e,r,a,t left; i,o,n right (n is a right-hand key).
	if m.HandStrokes != 3 {
		t.Errorf("strokes = %d", m.HandStrokes)
	}
	if !near(m.MeanHandRun(), 3) {
		t.Errorf("mean run = %v", m.MeanHandRun())
	}
	// Two runs count strokes independently: "a a" has 2 runs, 2 strokes.
	if m := run(t, "qwerty", "a a"); m.HandStrokes != 2 {
		t.Errorf("strokes across gap = %d", m.HandStrokes)
	}
}

func TestPercentagesSum(t *testing.T) {
	text := strings.Repeat("The quick brown fox jumps over the lazy dog; maybe, perhaps. 123\n", 20)
	for _, name := range layout.BuiltinNames() {
		m := run(t, name, text)
		var f float64
		for i := fingers.Finger(0); i < fingers.Count; i++ {
			f += m.FingerPct(i)
		}
		h := m.HandPct(fingers.Left) + m.HandPct(fingers.Right)
		var r float64
		for i := 0; i < keymodel.RowCount; i++ {
			r += m.RowPct(i)
		}
		if !near(f, 100) || !near(h, 100) || !near(r, 100) {
			t.Errorf("%s: finger=%v hand=%v row=%v", name, f, h, r)
		}
		if m.SFUPct() > 100 || m.SHUPct() > 100 || m.SameFinger > m.SameHand {
			t.Errorf("%s: bad pair counts %+v", name, m)
		}
	}
}

func TestMiddleAndRows(t *testing.T) {
	// QWERTY: t,g,b,y,h,n are middle; a is not.
	m := run(t, "qwerty", "tgbyhna")
	if m.Middle != 6 || !near(m.MiddlePct(), 600.0/7) {
		t.Errorf("middle = %d", m.Middle)
	}
	if m.Row[keymodel.RowTop] != 2 || m.Row[keymodel.RowHome] != 3 || m.Row[keymodel.RowBottom] != 2 {
		t.Errorf("rows = %v", m.Row)
	}
}

func TestTravel(t *testing.T) {
	// Home keys cost nothing; G is one key unit from F: 2 * 19.05 mm.
	if m := run(t, "qwerty", "asdfjkl;"); m.TravelM != 0 {
		t.Errorf("home travel = %v", m.TravelM)
	}
	if m := run(t, "qwerty", "g"); !near(m.TravelM, 0.0381) {
		t.Errorf("g travel = %v", m.TravelM)
	}
	// A finger that repeats moves straight between keys: f then g is one unit
	// out and back (g is 1 unit from f), not a round trip per key.
	if m := run(t, "qwerty", "fg"); !near(m.TravelM, 0.0381) {
		t.Errorf("fg travel = %v", m.TravelM)
	}
	// Different fingers each go out and return: g (1 unit) then k (home).
	if m := run(t, "qwerty", "gh"); !near(m.TravelM, 4*0.01905) {
		t.Errorf("gh travel = %v", m.TravelM)
	}
	// Same finger, direct path: e is hypot(0.25, 1) units above d (home), so
	// d to e and back is the full trip, and e then d is out then back.
	if m := run(t, "qwerty", "ed"); !near(m.TravelM, 2*math.Hypot(0.25, 1)*0.01905) {
		t.Errorf("ed travel = %v", m.TravelM)
	}
	// A space ends the run and sends the finger home; a repeat then pays again.
	if m := run(t, "qwerty", "g g"); !near(m.TravelM, 4*0.01905) {
		t.Errorf("g g travel = %v", m.TravelM)
	}
	if m := run(t, "qwerty", "gg"); !near(m.TravelM, 0.0381) {
		t.Errorf("gg travel = %v", m.TravelM)
	}
}

func TestAddEqualsConcatenation(t *testing.T) {
	// Texts separated by a space (which ends a run): counts add up exactly.
	x, y := "hello world", "colemak rocks"
	all := run(t, "colemak", x+" "+y)
	sum := run(t, "colemak", x)
	sum.Add(run(t, "colemak", y))
	if sum.Keystrokes != all.Keystrokes || sum.Pairs != all.Pairs || sum.SameFinger != all.SameFinger ||
		sum.HandStrokes != all.HandStrokes || !near(sum.TravelM, all.TravelM) {
		t.Errorf("sum %+v\nall %+v", sum, all)
	}
	for k, v := range all.Bigrams {
		if sum.Bigrams[k] != v {
			t.Errorf("bigram %v: %d vs %d", k, sum.Bigrams[k], v)
		}
	}
	var zero Metrics
	zero.Add(all) // Add into zero value (nil map) must work
	if zero.Keystrokes != all.Keystrokes {
		t.Error("Add into zero value failed")
	}
}

func TestTopBigrams(t *testing.T) {
	m := run(t, "workman", "fuel fuel fuel op")
	top := m.TopBigrams(board, 1, nil)
	if len(top) != 1 || top[0].Count != 3 {
		t.Fatalf("top = %+v", top)
	}
	sf := m.TopBigrams(board, 0, func(b Bigram) bool { return b.SameFinger })
	// u-e (3x) is physical I->K; o-p (1x) is L->O (both right ring).
	if len(sf) != 2 || sf[0].Count != 3 || sf[0].From != "KeyI" || sf[0].To != "KeyK" || sf[1].From != "KeyL" || sf[1].To != "KeyO" {
		t.Fatalf("sf = %+v", sf)
	}
	for _, b := range sf {
		if !b.SameFinger || !b.SameHand {
			t.Errorf("filter leaked %+v", b)
		}
	}
}

func TestStrain(t *testing.T) {
	// QWERTY a (1.5), s (1), q (4), b (5): total 11.5 over 4 keystrokes.
	m := run(t, "qwerty", "asqb")
	if !near(m.StrainSum, 11.5) || !near(m.AvgStrain(), 2.875) {
		t.Errorf("strain sum=%v avg=%v", m.StrainSum, m.AvgStrain())
	}
	// Grades follow the physical key, not the letter: Workman d sits on QWERTY W (2).
	if m := run(t, "workman", "d"); !near(m.AvgStrain(), 2) {
		t.Errorf("workman d strain = %v", m.AvgStrain())
	}
	if run(t, "qwerty", "").AvgStrain() != 0 {
		t.Error("empty strain should be 0")
	}
	// Ungraded keys (number row, backslash, Enter) are skipped in sum and count.
	if m := run(t, "qwerty", "a 1\n"); !near(m.StrainSum, 1.5) || m.Graded != 1 || m.Keystrokes != 3 || !near(m.AvgStrain(), 1.5) {
		t.Errorf("ungraded: sum=%v graded=%d avg=%v", m.StrainSum, m.Graded, m.AvgStrain())
	}
	// Add keeps the weighted mean.
	a, b := run(t, "qwerty", "q"), run(t, "qwerty", "s")
	a.Add(b)
	if !near(a.AvgStrain(), 2.5) {
		t.Errorf("combined avg = %v", a.AvgStrain())
	}
}

func TestSpaceAndEnter(t *testing.T) {
	// Space is not a keystroke and ends the run, so there are no pairs.
	m := run(t, "qwerty", "a b")
	if m.Keystrokes != 2 || m.Pairs != 0 || m.HandStrokes != 2 || m.Keys["Space"] != 0 {
		t.Errorf("%+v", m)
	}
	// Enter is a right-pinky home-row keystroke: ; Enter ; has two pairs, and
	// both are same-finger on different keys.
	m = run(t, "qwerty", ";\n;")
	if m.Keystrokes != 3 || m.Pairs != 2 || m.SameFinger != 2 || m.Keys["Enter"] != 1 || m.Row[keymodel.RowHome] != 3 {
		t.Errorf("; enter ;: %+v", m)
	}
	// Two line breaks in a row are a repeated key.
	m = run(t, "qwerty", "\n\n")
	if m.Keystrokes != 2 || m.RepeatKey != 1 || m.SameFinger != 0 || m.SameHand != 1 {
		t.Errorf("enter enter: %+v", m)
	}
	// Enter is ungraded, so it does not count toward strain.
	m = run(t, "qwerty", "a\n")
	if m.Graded != 1 || !near(m.StrainSum, 1.5) {
		t.Errorf("strain: %+v", m)
	}
}

func TestNumberRowAndTravel(t *testing.T) {
	m := run(t, "qwerty", "12")
	if m.Row[keymodel.RowNumber] != 2 || m.Keystrokes != 2 {
		t.Errorf("rows = %v", m.Row)
	}
	// 1 is on the left pinky, two rows above its home (A); it is 0.75 unit
	// left of A in X (1.0 vs 1.75) and 2 rows up.
	if want := 2 * math.Hypot(0.75, 2) * 19.05 / 1000; !near(run(t, "qwerty", "1").TravelM, want) {
		t.Errorf("1 travel = %v, want %v", run(t, "qwerty", "1").TravelM, want)
	}
	// Shifted symbols count as the base key.
	if m := run(t, "qwerty", "!"); m.Keys["Digit1"] != 1 {
		t.Errorf("! keys = %v", m.Keys)
	}
	// Digit 5 and 6 are middle-column keys.
	if m := run(t, "qwerty", "56"); m.Middle != 2 {
		t.Errorf("middle = %d", m.Middle)
	}
}

func TestTotalKeysIncludeSpaces(t *testing.T) {
	m := run(t, "qwerty", "ab cd")
	if m.Keystrokes != 4 || m.Spaces != 1 || m.TotalKeys() != 5 {
		t.Errorf("keystrokes %d spaces %d total %d", m.Keystrokes, m.Spaces, m.TotalKeys())
	}
	// Percentages divide by keystrokes, not by the total.
	if got := m.HandPct(0) + m.HandPct(1); got < 99.999 || got > 100.001 {
		t.Errorf("hand percentages sum to %v", got)
	}
	var sum Metrics
	sum.Add(m)
	sum.Add(m)
	if sum.Spaces != 2 {
		t.Errorf("Add lost spaces: %d", sum.Spaces)
	}
}

func TestClassifyQWERTYExamples(t *testing.T) {
	key := func(id string) keymodel.Key { k, _ := board.Key(id); return k }
	cases := []struct {
		a, b string
		want PairKind
	}{
		{"KeyE", "KeyR", PairRollIn},  // toward the index finger
		{"KeyR", "KeyE", PairRollOut}, // away from the index finger
		{"KeyS", "KeyD", PairRollIn},  // adjacent fingers, same row
		{"KeyK", "KeyJ", PairRollIn},  // right hand: toward the index finger
		{"KeyJ", "KeyK", PairRollOut},
		{"KeyE", "KeyX", PairScissor}, // middle top, ring bottom
		{"KeyQ", "KeyC", PairRollIn},  // columns 1 and 3 are not adjacent: not a scissor
		{"KeyC", "KeyQ", PairRollOut}, // order does not matter
		{"KeyX", "KeyE", PairScissor}, // order does not matter
		{"KeyE", "KeyC", PairOther},   // same finger
		{"KeyE", "KeyV", PairScissor}, // middle top, index bottom
		{"KeyI", "KeyM", PairScissor}, // right hand, columns 8 and 7
		{"KeyB", "KeyE", PairLSB},     // columns 5 and 3: not a scissor
		{"KeyG", "KeyE", PairLSB},
		{"KeyT", "KeyE", PairLSB},
		{"KeyT", "KeyW", PairRollOut}, // columns 5 and 2:
		{"KeyY", "KeyI", PairLSB},     // columns 6 and 8
		{"KeyH", "KeyO", PairRollOut}, // columns 6 and 9
		{"KeyT", "KeyS", PairRollOut}, // columns 5 and 2
		{"KeyT", "KeyA", PairRollOut}, // columns 5 and 1
		{"Digit5", "KeyE", PairOther}, // number row pairs are never classified
		{"Digit3", "KeyT", PairOther},
		{"KeyU", "KeyI", PairRollOut}, // columns 7 and 8
		{"KeyR", "KeyG", PairOther},   // never: same finger
		{"KeyE", "KeyJ", PairOther},   // different hands
		{"KeyL", "KeyL", PairOther},   // repeated key
		{"KeyW", "KeyD", PairRollIn},  // ring top, middle home: not a scissor
		{"Digit2", "KeyD", PairOther},
	}
	for _, c := range cases {
		if got := Classify(key(c.a), key(c.b)); got != c.want {
			t.Errorf("%s-%s = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestPairKindCounts(t *testing.T) {
	// e-r inward roll, r-e outward roll, e-x scissor, and "te" is a stretch.
	m := run(t, "qwerty", "erex")
	if m.Pairs != 3 || m.RollsIn != 1 || m.RollsOut != 1 || m.Scissors != 1 || m.LSB != 0 {
		t.Errorf("%+v", m)
	}
	m = run(t, "qwerty", "te")
	if m.LSB != 1 || m.RollsIn+m.RollsOut != 0 {
		t.Errorf("%+v", m)
	}
	if m.RollsIn+m.RollsOut+m.Scissors+m.LSB+m.SameFinger > m.SameHand+m.SameFinger {
		t.Errorf("buckets exceed same-hand pairs: %+v", m)
	}
}

func TestStreamMatchesCompute(t *testing.T) {
	l, err := layout.Builtin("workman")
	if err != nil {
		t.Fatal(err)
	}
	text := "The quick brown fox, jumps over\r\nthe lazy dog. é caf\u00e9 \u201cquoted\u201d  x"
	set := sim.CommonSet(l)
	want := Compute(sim.Type(text, set, l, board), board)
	got := Stream(text, set, l, board)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("stream %+v\ncompute %+v", got, want)
	}
}
