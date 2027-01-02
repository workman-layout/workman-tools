// Package metrics computes typing statistics from a keystroke stream.
package metrics

import (
	"sort"

	"github.com/workman-layout/workman-tools/internal/grades"
	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/fingers"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
	"github.com/workman-layout/workman-tools/internal/layout"
	"github.com/workman-layout/workman-tools/internal/sim"
)

// Metrics are raw counts for one layout over one or more texts. Percentages
// are derived by the methods. Metrics values can be combined with Add.
type Metrics struct {
	// PerKeystroke makes the pair rates (SFU, SHU, rolls, scissors, LSB)
	// divide by Keystrokes, as the old applet did. Otherwise they divide by Pairs.
	PerKeystroke bool
	// SFUSpaces makes SFU divide by total keystrokes, spaces included.
	SFUSpaces bool

	Keystrokes int // analyzed keystrokes (not counting spaces)
	Spaces     int // space keystrokes
	Ignored    int // runes dropped from the text (not on any key)

	Pairs       int // adjacent keystroke pairs (never spanning an unknown character)
	SameFinger  int // pairs on the same finger, different keys
	RepeatKey   int // pairs that press the same key twice
	SameHand    int // pairs on the same hand (includes SameFinger, and RepeatKey unless Settings.RepeatsSameHand is off)
	HandStrokes int // maximal same-hand runs
	RollsIn     int // same-hand pairs on different fingers, toward the index finger, that are neither scissors nor lateral stretches
	RollsOut    int // the same, away from the index finger
	Scissors    int // same-hand pairs in adjacent columns, top row to bottom row (see Classify)
	LSB         int // lateral stretch bigrams: middle-index pairs in columns 3 and 5, or 6 and 8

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
// sim.Sink and sim.IndexSink. While streaming it only counts keys, key pairs,
// and run starts and ends, by key index. Every other metric is a sum over
// those counts, so Metrics derives them once, in O(keys²) instead of per
// keystroke.
type Accumulator struct {
	b    *keymodel.Board
	prev int // index of the previous key in the current run, or -1

	keys    []int // keystrokes per key
	bigrams []int // n*n, indexed prev*n + k
	starts  []int // runs that begin with the key
	ends    []int // runs that end with the key
}

// NewAccumulator returns an Accumulator for board b.
func NewAccumulator(b *keymodel.Board) *Accumulator {
	n := len(b.Keys)
	return &Accumulator{
		b: b, prev: -1, keys: make([]int, n), bigrams: make([]int, n*n),
		starts: make([]int, n), ends: make([]int, n),
	}
}

// Key tallies one keystroke.
func (a *Accumulator) Key(k keymodel.Key) { a.KeyIdx(k.Idx) }

// KeyIdx tallies one keystroke by key index (Key.Idx).
func (a *Accumulator) KeyIdx(i int) {
	a.keys[i]++
	if a.prev < 0 {
		a.starts[i]++
	} else {
		a.bigrams[a.prev*len(a.keys)+i]++
	}
	a.prev = i
}

// EndRun finishes the current run. It does nothing if the run is empty.
func (a *Accumulator) EndRun() {
	if a.prev >= 0 {
		a.ends[a.prev]++
		a.prev = -1
	}
}

// Metrics ends any open run and returns the totals, including c.
func (a *Accumulator) Metrics(c sim.Counts) Metrics {
	a.EndRun()
	var m Metrics
	b := a.b
	m.Keystrokes, m.Spaces, m.Ignored = c.Typed, c.Spaces, c.Ignored
	m.PerKeystroke = b.Settings.PairRates == settings.RatePerKeystroke
	m.SFUSpaces = b.Settings.SFUIncludesSpaces
	n := len(a.keys)
	m.Keys = make(map[string]int)
	m.Bigrams = make(map[[2]string]int)

	// Per-key tallies. A run start travels from home to the key, and a run
	// end returns home (see the pair rule below).
	for i, v := range a.keys {
		if v == 0 {
			continue
		}
		k := b.Keys[i]
		m.Keys[k.ID] = v
		m.Finger[k.Finger] += v
		m.Hand[k.Hand()] += v
		m.Row[k.Row] += v
		if k.MiddleColumn() {
			m.Middle += v
		}
		if grades.Graded(k.ID) {
			m.StrainSum += grades.Of(k.ID) * float64(v)
			m.Graded += v
		}
		m.TravelM += float64(a.starts[i]+a.ends[i]) * b.HomeMeters(k)
		m.HandStrokes += a.starts[i]
	}

	// Pair tallies.
	for pi, row := 0, 0; pi < n; pi++ {
		if a.keys[pi] == 0 {
			continue
		}
		p := b.Keys[pi]
		row = pi * n
		for ki := 0; ki < n; ki++ {
			v := a.bigrams[row+ki]
			if v == 0 {
				continue
			}
			k := b.Keys[ki]
			m.Bigrams[[2]string{p.ID, k.ID}] = v
			m.Pairs += v
			// Travel follows the old applet: a finger that is followed by a
			// different finger returns home, and a finger that repeats moves
			// straight from its previous key.
			if p.Finger != k.Finger {
				m.TravelM += float64(v) * (b.HomeMeters(p) + b.HomeMeters(k))
			} else {
				m.TravelM += float64(v) * b.Meters(keymodel.Distance(p, k))
			}
			switch {
			case pi == ki:
				m.RepeatKey += v
			case p.Finger == k.Finger:
				m.SameFinger += v
			}
			if p.Hand() == k.Hand() {
				// A repeated key extends the hand run. It is a same-hand pair only
				// when the settings say so (the old applet did not count it).
				if pi == ki {
					if b.Settings.RepeatsSameHand {
						m.SameHand += v
					}
				} else {
					m.SameHand += v
					switch Classify(p, k) {
					case PairRollIn:
						m.RollsIn += v
					case PairRollOut:
						m.RollsOut += v
					case PairScissor:
						m.Scissors += v
					case PairLSB:
						m.LSB += v
					}
				}
			} else {
				m.HandStrokes += v
			}
		}
	}
	return m
}

// Stream types text on layout l and tallies its metrics in one pass, without
// holding the keystroke stream in memory.
func Stream(text string, set map[rune]bool, l *layout.Layout, b *keymodel.Board) Metrics {
	a := NewAccumulator(b)
	c := sim.StreamAcc(text, set, l, b, a.keys, a.bigrams, a.starts, a.ends)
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
	m.SFUSpaces = m.SFUSpaces || o.SFUSpaces
	m.Keystrokes += o.Keystrokes
	m.Spaces += o.Spaces
	m.Ignored += o.Ignored
	m.Pairs += o.Pairs
	m.SameFinger += o.SameFinger
	m.RepeatKey += o.RepeatKey
	m.SameHand += o.SameHand
	m.HandStrokes += o.HandStrokes
	m.RollsIn += o.RollsIn
	m.RollsOut += o.RollsOut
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

// sfuDen is the denominator of SFU: total keystrokes including spaces when
// SFUSpaces is set, otherwise the pair rate denominator.
func (m Metrics) sfuDen() int {
	if m.SFUSpaces {
		return m.TotalKeys()
	}
	return m.pairDen()
}

// SFUPct is same-finger pairs (different keys) as a share of pairs (of
// keystrokes under PerKeystroke, or of total keystrokes including spaces under
// SFUSpaces).
func (m Metrics) SFUPct() float64 { return pct(m.SameFinger, m.sfuDen()) }

// SHUPct is same-hand pairs (different keys) as a share of pairs.
func (m Metrics) SHUPct() float64 { return pct(m.SameHand, m.pairDen()) }

// RollInPct is inward rolls (toward the index finger) as a share of pairs.
func (m Metrics) RollInPct() float64 { return pct(m.RollsIn, m.pairDen()) }

// RollOutPct is outward rolls (away from the index finger) as a share of pairs.
func (m Metrics) RollOutPct() float64 { return pct(m.RollsOut, m.pairDen()) }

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
	if m.SFUSpaces {
		return float64(m.TotalKeys()) / float64(m.SameFinger)
	}
	return float64(m.Keystrokes) / float64(m.SameFinger)
}

// PairKind classifies a pair of different keys.
type PairKind int

const (
	PairOther   PairKind = iota // different hands, same finger, a repeated key, or a number row key
	PairRollIn                  // same hand, different fingers, toward the index finger, comfortable
	PairRollOut                 // same hand, different fingers, away from the index finger, comfortable
	PairScissor                 // adjacent columns, top row to bottom row
	PairLSB                     // middle and index fingers in columns 3 and 5, or 6 and 8
)

// Classify sorts a pair of consecutive keys into a PairKind. All kinds are
// same-hand pairs on different fingers (see keymodel.Key.Column for columns).
// Pairs that touch the number row are PairOther, because that row is not part
// of normal typing. They still count toward finger usage, travel, and same-hand
// and same-finger pairs.
//
// A scissor is a pair in adjacent columns, one on the top row and one on the
// bottom row. A lateral stretch (as in Cyanophage) is a middle-index pair in
// columns 3 and 5, or 6 and 8, on any rows. The two never overlap. Every other
// pair is a roll, inward when it moves toward the index finger and outward otherwise.
func Classify(a, b keymodel.Key) PairKind {
	if a.ID == b.ID || a.Hand() != b.Hand() || a.Finger == b.Finger {
		return PairOther
	}
	if a.Row == keymodel.RowNumber || b.Row == keymodel.RowNumber {
		return PairOther
	}
	dc := a.Column() - b.Column()
	if dc < 0 {
		dc = -dc
	}
	lo := a.Column()
	if b.Column() < lo {
		lo = b.Column()
	}
	switch {
	case dc == 2 && (lo == 3 || lo == 6):
		return PairLSB
	case dc <= 1 && ((a.Row == keymodel.RowTop && b.Row == keymodel.RowBottom) ||
		(a.Row == keymodel.RowBottom && b.Row == keymodel.RowTop)):
		return PairScissor
	}
	if (a.Hand() == fingers.Left) == (b.Finger > a.Finger) {
		return PairRollIn
	}
	return PairRollOut
}

// Bigram is a counted ordered key pair with its finger relationship.
type Bigram struct {
	From, To   string // physical key IDs
	Count      int
	SameFinger bool // same finger on different keys
	SameHand   bool
	RollIn     bool
	RollOut    bool
	Scissor    bool
	LSB        bool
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
		switch Classify(from, to) {
		case PairRollIn:
			bg.RollIn = true
		case PairRollOut:
			bg.RollOut = true
		case PairScissor:
			bg.Scissor = true
		case PairLSB:
			bg.LSB = true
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
