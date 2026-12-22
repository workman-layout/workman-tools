// Package metrics computes typing statistics from a keystroke stream.
package metrics

import (
	"math"
	"sort"

	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/fingers"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
	"github.com/workman-layout/workman-tools/keytester/internal/grades"
	"github.com/workman-layout/workman-tools/keytester/internal/layout"
	"github.com/workman-layout/workman-tools/keytester/internal/sim"
)

// Metrics are raw counts for one layout over one or more texts. Percentages
// are derived by the methods. Metrics values can be combined with Add.
type Metrics struct {
	// PerKeystroke makes the pair rates (SFU, SHU, rolls, scissors, LSB)
	// divide by Keystrokes, as the old applet did. Otherwise they divide by Pairs.
	PerKeystroke bool

	Keystrokes int // analyzed keystrokes (not counting spaces)
	Spaces     int // space keystrokes
	Ignored    int // runes dropped from the text (not on any key)

	Pairs       int // adjacent keystroke pairs (never spanning an unknown character)
	SameFinger  int // pairs on the same finger, different keys
	RepeatKey   int // pairs that press the same key twice
	SameHand    int // pairs on the same hand (includes SameFinger, and RepeatKey unless Settings.RepeatsSameHand is off)
	HandStrokes int // maximal same-hand runs
	Rolls       int // same-hand pairs on different fingers that are neither scissors nor lateral stretches
	Scissors    int // same-hand pairs on adjacent fingers two rows apart (see Classify)
	LSB         int // lateral stretch bigrams: index and middle finger keys at least LSBMinDX apart

	Finger [fingers.Count]int
	Hand   [2]int
	Row    [keymodel.RowCount]int
	Middle int // keystrokes in the two middle columns (T G B | Y H N, 5 | 6)

	TravelM float64 // meters; a finger returns home only when another finger types next (or the run ends)

	StrainSum float64 // sum of the key grade (1 to 5) over graded keystrokes
	Graded    int     // keystrokes on graded keys (excludes number row, \\)

	// Bigrams counts each ordered pair of physical key IDs.
	Bigrams map[[2]string]int

	// Keys counts keystrokes per physical key ID.
	Keys map[string]int
}

// Accumulator tallies metrics from a keystroke stream. It implements
// sim.Sink and keeps only the previous key of the current run.
type Accumulator struct {
	m       Metrics
	b       *keymodel.Board
	prev    keymodel.Key
	hasPrev bool

	// Dense tallies by Key.Idx. They become the Keys and Bigrams maps in Metrics.
	keys    []int
	bigrams []int // n*n, indexed prev.Idx*n + k.Idx
	graded  []bool
	grade   []float64
}

// NewAccumulator returns an Accumulator for board b.
func NewAccumulator(b *keymodel.Board) *Accumulator {
	n := len(b.Keys)
	a := &Accumulator{
		b: b, keys: make([]int, n), bigrams: make([]int, n*n),
		graded: make([]bool, n), grade: make([]float64, n),
	}
	for i, k := range b.Keys {
		a.graded[i] = grades.Graded(k.ID)
		a.grade[i] = grades.Of(k.ID)
	}
	return a
}

// Key tallies one keystroke.
func (a *Accumulator) Key(k keymodel.Key) {
	m, b := &a.m, a.b
	// Travel follows the old applet: a finger that is followed by a
	// different finger returns home, and a finger that repeats moves
	// straight from its previous key. The last key of a run (before a
	// space) returns home too; EndRun adds that.
	if !a.hasPrev || a.prev.Finger != k.Finger {
		if a.hasPrev {
			m.TravelM += b.HomeMeters(a.prev)
		}
		m.TravelM += b.HomeMeters(k)
	} else {
		m.TravelM += b.Meters(keymodel.Distance(a.prev, k))
	}
	a.keys[k.Idx]++
	m.Finger[k.Finger]++
	m.Hand[k.Hand()]++
	m.Row[k.Row]++
	if k.MiddleColumn() {
		m.Middle++
	}
	if a.graded[k.Idx] {
		m.StrainSum += a.grade[k.Idx]
		m.Graded++
	}
	if !a.hasPrev {
		m.HandStrokes++
		a.prev, a.hasPrev = k, true
		return
	}
	p := a.prev
	m.Pairs++
	a.bigrams[p.Idx*len(a.keys)+k.Idx]++
	switch {
	case p.Idx == k.Idx:
		m.RepeatKey++
	case p.Finger == k.Finger:
		m.SameFinger++
	}
	if p.Hand() == k.Hand() {
		// A repeated key extends the hand run. It is a same-hand pair only
		// when the settings say so (the old applet did not count it).
		if p.Idx == k.Idx {
			if a.b.Settings.RepeatsSameHand {
				m.SameHand++
			}
		} else {
			m.SameHand++
			switch Classify(p, k) {
			case PairRoll:
				m.Rolls++
			case PairScissor:
				m.Scissors++
			case PairLSB:
				m.LSB++
			}
		}
	} else {
		m.HandStrokes++
	}
	a.prev = k
}

// EndRun finishes the current run. It does nothing if the run is empty.
func (a *Accumulator) EndRun() {
	if a.hasPrev {
		a.m.TravelM += a.b.HomeMeters(a.prev)
		a.hasPrev = false
	}
}

// Metrics ends any open run and returns the totals, including c.
func (a *Accumulator) Metrics(c sim.Counts) Metrics {
	a.EndRun()
	m := a.m
	m.Keystrokes, m.Spaces, m.Ignored = c.Typed, c.Spaces, c.Ignored
	m.PerKeystroke = a.b.Settings.PairRates == settings.RatePerKeystroke
	n := len(a.keys)
	m.Keys = make(map[string]int)
	m.Bigrams = make(map[[2]string]int)
	for i, v := range a.keys {
		if v != 0 {
			m.Keys[a.b.Keys[i].ID] = v
		}
	}
	for i, v := range a.bigrams {
		if v != 0 {
			m.Bigrams[[2]string{a.b.Keys[i/n].ID, a.b.Keys[i%n].ID}] = v
		}
	}
	return m
}

// Stream types text on layout l and tallies its metrics in one pass, without
// holding the keystroke stream in memory.
func Stream(text string, set map[rune]bool, l *layout.Layout, b *keymodel.Board) Metrics {
	a := NewAccumulator(b)
	c := sim.Stream(text, set, l, b, a)
	return a.Metrics(c)
}

// Compute tallies metrics for a collected simulation result.
func Compute(res sim.Result, b *keymodel.Board) Metrics {
	a := NewAccumulator(b)
	for _, run := range res.Runs {
		for _, k := range run {
			a.Key(k)
		}
		a.EndRun()
	}
	return a.Metrics(res.Counts)
}

// Add folds o into m.
func (m *Metrics) Add(o Metrics) {
	m.PerKeystroke = m.PerKeystroke || o.PerKeystroke
	m.Keystrokes += o.Keystrokes
	m.Spaces += o.Spaces
	m.Ignored += o.Ignored
	m.Pairs += o.Pairs
	m.SameFinger += o.SameFinger
	m.RepeatKey += o.RepeatKey
	m.SameHand += o.SameHand
	m.HandStrokes += o.HandStrokes
	m.Rolls += o.Rolls
	m.Scissors += o.Scissors
	m.LSB += o.LSB
	for i := range m.Finger {
		m.Finger[i] += o.Finger[i]
	}
	for i := range m.Hand {
		m.Hand[i] += o.Hand[i]
	}
	for i := range m.Row {
		m.Row[i] += o.Row[i]
	}
	m.Middle += o.Middle
	m.TravelM += o.TravelM
	m.StrainSum += o.StrainSum
	m.Graded += o.Graded
	if m.Bigrams == nil {
		m.Bigrams = map[[2]string]int{}
	}
	if m.Keys == nil {
		m.Keys = map[string]int{}
	}
	for k, v := range o.Keys {
		m.Keys[k] += v
	}
	for k, v := range o.Bigrams {
		m.Bigrams[k] += v
	}
}

// TotalKeys is every key pressed: the analyzed keystrokes plus spaces. It is
// the total shown in the report. The finger, hand, row, and middle-column
// percentages divide by Keystrokes, which does not include spaces, as the old
// applet's did.
func (m Metrics) TotalKeys() int { return m.Keystrokes + m.Spaces }

func pct(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return 100 * float64(n) / float64(d)
}

// pairDen is the denominator of the pair rates: adjacent pairs, or analyzed
// keystrokes when PerKeystroke is set (the old applet).
func (m Metrics) pairDen() int {
	if m.PerKeystroke {
		return m.Keystrokes
	}
	return m.Pairs
}

// SFUPct is same-finger pairs (different keys) as a share of pairs (of
// keystrokes under PerKeystroke).
func (m Metrics) SFUPct() float64 { return pct(m.SameFinger, m.pairDen()) }

// SHUPct is same-hand pairs (different keys) as a share of pairs.
func (m Metrics) SHUPct() float64 { return pct(m.SameHand, m.pairDen()) }

// RollPct is rolls as a share of pairs.
func (m Metrics) RollPct() float64 { return pct(m.Rolls, m.pairDen()) }

// ScissorPct is scissor pairs as a share of pairs.
func (m Metrics) ScissorPct() float64 { return pct(m.Scissors, m.pairDen()) }

// LSBPct is lateral stretch bigrams as a share of pairs.
func (m Metrics) LSBPct() float64 { return pct(m.LSB, m.pairDen()) }

// FingerPct is the share of keystrokes typed by finger f.
func (m Metrics) FingerPct(f fingers.Finger) float64 { return pct(m.Finger[f], m.Keystrokes) }

// HandPct is the share of keystrokes typed by hand h.
func (m Metrics) HandPct(h fingers.Hand) float64 { return pct(m.Hand[h], m.Keystrokes) }

// RowPct is the share of keystrokes on row r (keymodel.RowNumber .. keymodel.RowBottom).
func (m Metrics) RowPct(r int) float64 { return pct(m.Row[r], m.Keystrokes) }

// MiddlePct is the share of keystrokes in the two middle columns.
func (m Metrics) MiddlePct() float64 { return pct(m.Middle, m.Keystrokes) }

// AvgStrain is the mean key grade (1 easiest, 5 hardest) per graded keystroke.
func (m Metrics) AvgStrain() float64 {
	if m.Graded == 0 {
		return 0
	}
	return m.StrainSum / float64(m.Graded)
}

// MeanHandRun is the average number of keystrokes per same-hand stroke.
func (m Metrics) MeanHandRun() float64 {
	if m.HandStrokes == 0 {
		return 0
	}
	return float64(m.Keystrokes) / float64(m.HandStrokes)
}

// KeystrokesPerSFU is how many keystrokes pass, on average, per same-finger
// pair ("one double combo every N keystrokes"). Zero when there are none.
func (m Metrics) KeystrokesPerSFU() float64 {
	if m.SameFinger == 0 {
		return 0
	}
	return float64(m.Keystrokes) / float64(m.SameFinger)
}

// PairKind classifies a pair of different keys.
type PairKind int

const (
	PairOther   PairKind = iota // different hands, same finger, or a repeated key
	PairRoll                    // same hand, different fingers, comfortable
	PairScissor                 // adjacent fingers, rows two apart
	PairLSB                     // index and middle finger stretched sideways
)

// LSBMinDX is the smallest horizontal distance, in key units, between an index
// finger key and a middle finger key on the same hand for the pair to count as
// a lateral stretch. Typical neighbors are 0.75 to 1.25 units apart.
const LSBMinDX = 1.75

// Classify sorts a pair of consecutive keys into a PairKind. A pair is counted
// once: scissors take precedence over lateral stretches, and both over rolls.
// Pairs that touch the number row are never scissors or stretches, because
// that row is not part of normal typing. Direction (inward or outward) is not
// distinguished.
func Classify(a, b keymodel.Key) PairKind {
	if a.ID == b.ID || a.Hand() != b.Hand() || a.Finger == b.Finger {
		return PairOther
	}
	if a.Row != keymodel.RowNumber && b.Row != keymodel.RowNumber {
		df := a.Finger - b.Finger
		if df == 1 || df == -1 {
			dr := a.Row - b.Row
			if dr == 2 || dr == -2 {
				return PairScissor
			}
		}
		if isIndexMiddle(a.Finger, b.Finger) && math.Abs(a.X-b.X) >= LSBMinDX {
			return PairLSB
		}
	}
	return PairRoll
}

func isIndexMiddle(f, g fingers.Finger) bool {
	pair := func(x, y fingers.Finger) bool {
		return (f == x && g == y) || (f == y && g == x)
	}
	return pair(fingers.LeftIndex, fingers.LeftMiddle) || pair(fingers.RightIndex, fingers.RightMiddle)
}

// Bigram is a counted ordered key pair with its finger relationship.
type Bigram struct {
	From, To   string // physical key IDs
	Count      int
	SameFinger bool // same finger on different keys
	SameHand   bool
}

// TopBigrams returns the n most frequent bigrams (all when n <= 0), ordered by
// count then key IDs. If only is non-nil, only bigrams for which it returns
// true are included.
func (m Metrics) TopBigrams(b *keymodel.Board, n int, only func(Bigram) bool) []Bigram {
	var out []Bigram
	for k, c := range m.Bigrams {
		from, _ := b.Key(k[0])
		to, _ := b.Key(k[1])
		bg := Bigram{
			From: k[0], To: k[1], Count: c,
			SameFinger: from.Finger == to.Finger && k[0] != k[1],
			SameHand:   from.Hand() == to.Hand(),
		}
		if only == nil || only(bg) {
			out = append(out, bg)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		if out[i].From != out[j].From {
			return out[i].From < out[j].From
		}
		return out[i].To < out[j].To
	})
	if n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}
