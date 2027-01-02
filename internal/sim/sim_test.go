package sim

import (
	"testing"

	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/fingers"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
	"github.com/workman-layout/workman-tools/internal/layout"
)

func get(t *testing.T, name string) *layout.Layout {
	t.Helper()
	l, err := layout.Builtin(name)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func ids(r Run) []string {
	var out []string
	for _, k := range r {
		out = append(out, k.ID)
	}
	return out
}

func TestIgnoredBreakRunsUnlessCompat(t *testing.T) {
	q := get(t, "qwerty")
	set := CommonSet(q)
	res := Type("he\tthe", set, q, keymodel.New(settings.Default()))
	if len(res.Runs) != 2 || res.Typed != 5 || res.Ignored != 1 {
		t.Fatalf("default: runs=%d typed=%d ignored=%d", len(res.Runs), res.Typed, res.Ignored)
	}
	res = Type("he\tthe", set, q, keymodel.New(settings.Compat()))
	if len(res.Runs) != 1 || res.Typed != 5 || res.Ignored != 1 {
		t.Fatalf("compat: runs=%d typed=%d ignored=%d", len(res.Runs), res.Typed, res.Ignored)
	}
	if got := ids(res.Runs[0]); len(got) != 5 || got[1] != "KeyE" || got[2] != "KeyT" {
		t.Errorf("run = %v", got)
	}
}

func TestCaseAndShiftedPunctuationFold(t *testing.T) {
	q := get(t, "qwerty")
	res := Type("A:?", CommonSet(q), q, keymodel.New(settings.Default()))
	if len(res.Runs) != 1 || res.Typed != 3 {
		t.Fatalf("got %+v", res)
	}
	want := []string{"KeyA", "Semicolon", "Slash"}
	for i, id := range ids(res.Runs[0]) {
		if id != want[i] {
			t.Errorf("key %d = %s, want %s", i, id, want[i])
		}
	}
}

func TestIgnoredCharacters(t *testing.T) {
	q := get(t, "qwerty")
	res := Type("a1b\tc\n-\u00e9'd\r", CommonSet(q), q, keymodel.New(settings.Default()))
	// Tab and the accented letter are not on any key, so they are skipped and
	// split the run. Newline is the Enter key. The carriage return is skipped
	// without counting.
	if res.Typed != 8 || len(res.Runs) != 3 {
		t.Errorf("typed=%d runs=%d", res.Typed, len(res.Runs))
	}
	if res.Ignored != 2 {
		t.Errorf("ignored=%d, want 2", res.Ignored)
	}
}

func TestDigitsPunctuationSpaceEnter(t *testing.T) {
	q := get(t, "qwerty")
	res := Type("a 1!\n-_\"[", CommonSet(q), q, keymodel.New(settings.Default()))
	want := []string{"Digit1", "Digit1", "Enter", "Minus", "Minus", "Quote", "BracketLeft"}
	if len(res.Runs) != 2 || res.Ignored != 0 {
		t.Fatalf("got %+v", res)
	}
	got := ids(res.Runs[1])
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("key %d = %s, want %s", i, got[i], want[i])
		}
	}
}

func TestSpaceBreaksRunsWithoutCounting(t *testing.T) {
	q := get(t, "qwerty")
	res := Type(" ab  cd ", CommonSet(q), q, keymodel.New(settings.Default()))
	// ab | cd: space ends a run but is not a keystroke or an ignored character.
	if len(res.Runs) != 2 || res.Typed != 4 || res.Ignored != 0 {
		t.Errorf("runs=%d typed=%d ignored=%d", len(res.Runs), res.Typed, res.Ignored)
	}
	for _, r := range res.Runs {
		for _, k := range r {
			if k.ID == "Space" {
				t.Error("Space was typed as a key")
			}
		}
	}
}

func TestCommonSet(t *testing.T) {
	// All built-ins type the same 96 characters (47 keys, shifted and not,
	// plus space and newline), so none are dropped.
	set := CommonSet(get(t, "qwerty"), get(t, "dvorak"), get(t, "colemak"), get(t, "workman"))
	if len(set) != 96 {
		t.Errorf("len = %d, want 96", len(set))
	}
	for _, c := range "abcdefghijklmnopqrstuvwxyz;,./'-[]\\`1234567890= \nABCZ:<>?\"_{}|~!@#$%^&*()+" {
		if !set[c] {
			t.Errorf("%q missing from common set", c)
		}
	}
	// A custom layout that lacks a character removes it for everyone.
	custom, err := layout.New("c",
		&[4][]rune{[]rune("`1234567890-="), []rune(`qwertyuiop[]\`), []rune("asdfghjkl;'"), []rune("zxcvbnm,.\u00e9")},
		&[4][]rune{[]rune("~!@#$%^&*()_+"), []rune(`QWERTYUIOP{}|`), []rune(`ASDFGHJKL:"`), []rune("ZXCVBNM<>\u00c9")})
	if err != nil {
		t.Fatal(err)
	}
	set = CommonSet(get(t, "qwerty"), custom)
	if set['/'] || set['\u00e9'] || set['?'] || len(set) != 94 {
		t.Errorf("custom: len=%d, slash=%v", len(set), set['/'])
	}
}

func TestStreamsIdenticalAcrossLayouts(t *testing.T) {
	ls := []*layout.Layout{get(t, "qwerty"), get(t, "dvorak"), get(t, "colemak"), get(t, "workman")}
	set := CommonSet(ls...)
	b := keymodel.New(settings.Default())
	text := "It's a 'trap'; isn't it? Maybe/maybe not. Don't.\n1 + 2 = 3 (\u201cquoted\u201d) caf\u00e9"
	var typed, ignored, runs int
	for i, l := range ls {
		r := Type(text, set, l, b)
		if i == 0 {
			typed, ignored, runs = r.Typed, r.Ignored, len(r.Runs)
			continue
		}
		if r.Typed != typed || r.Ignored != ignored || len(r.Runs) != runs {
			t.Errorf("%s differs: typed=%d ignored=%d runs=%d", l.Name, r.Typed, r.Ignored, len(r.Runs))
		}
	}
}

func TestWorkmanFuel(t *testing.T) {
	// The page's example: U and E share the right middle finger on Workman.
	w := get(t, "workman")
	res := Type("fuel", CommonSet(w), w, keymodel.New(settings.Default()))
	if len(res.Runs) != 1 || len(res.Runs[0]) != 4 {
		t.Fatalf("got %+v", res)
	}
	r := res.Runs[0]
	if r[1].Finger != fingers.RightMiddle || r[2].Finger != fingers.RightMiddle {
		t.Errorf("u=%v e=%v, want both R-middle", r[1].Finger, r[2].Finger)
	}
}

func TestOperationHandStrokes(t *testing.T) {
	// The page's "o-pe-rat-ion" (Workman, 4 strokes) vs "o-pe-r-a-t-io-n"
	// (Dvorak, 7 strokes) is informal: it also splits same-finger pairs. Here
	// we count pure hand strokes (maximal same-hand runs). Workman: oper|rat|ion
	// has 3 and Dvorak has 6, so the ordering the page claims holds.
	strokes := func(name string) int {
		l := get(t, name)
		res := Type("operation", CommonSet(l), l, keymodel.New(settings.Default()))
		n := 0
		var prev fingers.Hand
		for i, k := range res.Runs[0] {
			if i == 0 || k.Hand() != prev {
				n++
			}
			prev = k.Hand()
		}
		return n
	}
	w, d := strokes("workman"), strokes("dvorak")
	if w != 3 || d != 6 {
		t.Errorf("workman=%d dvorak=%d, want 3 and 6", w, d)
	}
}

func TestEmpty(t *testing.T) {
	q := get(t, "qwerty")
	res := Type("", CommonSet(q), q, keymodel.New(settings.Default()))
	if res.Typed != 0 || len(res.Runs) != 0 {
		t.Errorf("got %+v", res)
	}
}

func TestSpacesAreCounted(t *testing.T) {
	q, _ := layout.Builtin("qwerty")
	res := Type(" ab  cd ", CommonSet(q), q, keymodel.New(settings.Default()))
	if res.Spaces != 4 || res.Typed != 4 || res.Ignored != 0 {
		t.Errorf("spaces %d typed %d ignored %d", res.Spaces, res.Typed, res.Ignored)
	}
}

func TestSettingsChangeText(t *testing.T) {
	q, _ := layout.Builtin("qwerty")
	set := CommonSet(q)
	text := "a\u2019b\u2014c"
	typed := func(s settings.Settings) Result { return Type(text, set, q, keymodel.New(s)) }
	d := typed(settings.Default())
	if d.Typed != 4 || d.Ignored != 1 { // a ' b c; the em dash is skipped
		t.Errorf("default: typed %d ignored %d", d.Typed, d.Ignored)
	}
	c := typed(settings.Compat())
	if c.Typed != 3 || c.Ignored != 2 {
		t.Errorf("compat: typed %d ignored %d", c.Typed, c.Ignored)
	}
	h := settings.Default()
	h.EmDash = settings.EmDashHyphens
	if r := typed(h); r.Typed != 6 || r.Ignored != 0 { // a ' b - - c
		t.Errorf("hyphens: typed %d ignored %d", r.Typed, r.Ignored)
	}
}
