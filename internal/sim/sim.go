// Package sim turns text into keystrokes on a layout.
package sim

import (
	"unicode/utf8"

	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/layout"
)

// Run is a sequence of consecutive analyzed keystrokes. Only space ends a run
// (thumbs are not modeled). Ignored characters are skipped, so the keystrokes
// on either side are adjacent. Enter is a keystroke (right pinky).
type Run []keymodel.Key

// Counts are the keystroke tallies for one text on one layout.
type Counts struct {
	Typed   int // analyzed keystrokes (not counting spaces)
	Spaces  int // space keystrokes (thumb; not analyzed, but part of the total keys)
	Ignored int // runes dropped (not in the analyzed set)
}

// Result is the collected keystroke stream for one text on one layout.
type Result struct {
	Runs []Run
	Counts
}

// Sink receives the keystroke stream from Stream.
type Sink interface {
	// Key is called for each analyzed keystroke.
	Key(k keymodel.Key)
	// EndRun is called when a run ends (at a space, and at the end of the
	// text). It may be called when no keys have been sent since the last one.
	EndRun()
}

// CommonSet returns the characters that every layout can type.
// Analyzing only these keeps the keystroke stream identical across layouts.
func CommonSet(layouts ...*layout.Layout) map[rune]bool {
	var set map[rune]bool
	for _, l := range layouts {
		r := l.Runes()
		if set == nil {
			set = r
			continue
		}
		for c := range set {
			if !r[c] {
				delete(set, c)
			}
		}
	}
	if set == nil {
		set = map[rune]bool{}
	}
	return set
}

// Type simulates typing text on layout l and collects the runs. It is Stream
// with a sink that keeps the whole stream in memory.
func Type(text string, set map[rune]bool, l *layout.Layout, b *keymodel.Board) Result {
	var c collector
	counts := Stream(text, set, l, b, &c)
	return Result{Runs: c.runs, Counts: counts}
}

type collector struct {
	runs []Run
	cur  Run
}

func (c *collector) Key(k keymodel.Key) { c.cur = append(c.cur, k) }

func (c *collector) EndRun() {
	if len(c.cur) > 0 {
		c.runs = append(c.runs, c.cur)
		c.cur = nil
	}
}

// Stream simulates typing text on layout l, sending each keystroke
// to out. Characters are folded by the board's settings (curly quotes, em
// dashes) and then kept only if they are in set.
//
// With the default settings curly quotes are typed as the straight quotes on
// their keys; the compat settings skip them as the old applet did. Carriage
// returns are skipped without counting. The layout says which key types each
// character, shifted or not. Shift itself is not modeled: it has no cost and
// does not break adjacency.
//
// Space ends the current run (out.EndRun) and is counted in Spaces, but it is
// not an analyzed keystroke. Ignored characters are counted and end the run,
// unless the settings let pairs span them (compat, as in the old applet). Enter is typed like any other key. out.EndRun is also called once at
// the end of the text.
func Stream(text string, set map[rune]bool, l *layout.Layout, b *keymodel.Board, out Sink) Counts {
	var n Counts
	tab := newKeyTable(set, l, b)
	for _, c := range text {
		if c == '\r' {
			continue
		}
		fa, fb, nf := b.Settings.FoldPair(c)
		for i := 0; i < nf; i++ {
			f := fa
			if i == 1 {
				f = fb
			}
			if f == ' ' {
				out.EndRun() // a word break: no pair spans it
				n.Spaces++
				continue
			}
			k, ok := tab.lookup(f)
			if !ok {
				n.Ignored++ // never typed; pairs span it only in compat
				if !b.Settings.PairsSpanSkipped {
					out.EndRun()
				}
				continue
			}
			out.Key(k)
			n.Typed++
		}
	}
	out.EndRun()
	return n
}

// keyTable maps a character straight to its key. It folds the set filter,
// Layout.KeyFor, and Board.Key into one lookup, built once per Stream call.
// ASCII is an array index; other characters use a map.
type keyTable struct {
	ascii [128]keymodel.Key
	has   [128]bool
	other map[rune]keymodel.Key
}

func newKeyTable(set map[rune]bool, l *layout.Layout, b *keymodel.Board) *keyTable {
	t := &keyTable{}
	for c, in := range set {
		if !in {
			continue
		}
		id, ok := l.KeyFor(c)
		if !ok {
			continue
		}
		k, _ := b.Key(id)
		if c >= 0 && c < 128 {
			t.ascii[c], t.has[c] = k, true
			continue
		}
		if t.other == nil {
			t.other = map[rune]keymodel.Key{}
		}
		t.other[c] = k
	}
	return t
}

func (t *keyTable) lookup(c rune) (keymodel.Key, bool) {
	if uint32(c) < 128 {
		return t.ascii[c], t.has[c]
	}
	k, ok := t.other[c]
	return k, ok
}

// IndexSink is a Sink that takes keys by index (keymodel.Key.Idx). It avoids
// copying the Key struct for each keystroke.
type IndexSink interface {
	KeyIdx(i int)
	EndRun()
}

// StreamIdx is Stream for an IndexSink. It gives the same keystrokes and
// counts, but looks up ASCII bytes in a flat table without decoding runes or
// folding them (folding only changes non-ASCII characters).
func StreamIdx(text string, set map[rune]bool, l *layout.Layout, b *keymodel.Board, out IndexSink) Counts {
	return streamIdx(text, set, l, b, out, nil)
}

// StreamAcc is StreamIdx for a caller that tallies in a flat array, which the
// compiler can inline (an interface call per keystroke is slow in WebAssembly).
// keys[i] is incremented for each keystroke on key i, and pair[p*len(keys)+i]
// for each adjacent pair p, i. starts and ends count the runs that begin and
// end on each key.
func StreamAcc(text string, set map[rune]bool, l *layout.Layout, b *keymodel.Board, keys, pair, starts, ends []int) Counts {
	return streamIdx(text, set, l, b, nil, &flatTally{keys, pair, starts, ends})
}

type flatTally struct{ keys, pair, starts, ends []int }

func streamIdx(text string, set map[rune]bool, l *layout.Layout, b *keymodel.Board, out IndexSink, t *flatTally) Counts {
	const (
		skip  = -1 // carriage return: not counted
		space = -2
		none  = -3 // not typed: counted as ignored
	)
	var n Counts
	tab := newKeyTable(set, l, b)
	var ascii [128]int16
	for c := range ascii {
		switch {
		case c == '\r':
			ascii[c] = skip
		case c == ' ':
			ascii[c] = space
		case tab.has[c]:
			ascii[c] = int16(tab.ascii[c].Idx)
		default:
			ascii[c] = none
		}
	}
	spans := b.Settings.PairsSpanSkipped
	prev := -1
	nk := len(b.Keys)
	key := func(i int) {
		if t == nil {
			out.KeyIdx(i)
			return
		}
		t.keys[i]++
		if prev < 0 {
			t.starts[i]++
		} else {
			t.pair[prev*nk+i]++
		}
		prev = i
	}
	end := func() {
		if t == nil {
			out.EndRun()
			return
		}
		if prev >= 0 {
			t.ends[prev]++
			prev = -1
		}
	}
	for i := 0; i < len(text); {
		if c := text[i]; c < utf8.RuneSelf {
			i++
			switch v := ascii[c]; {
			case v >= 0:
				key(int(v))
				n.Typed++
			case v == space:
				end()
				n.Spaces++
			case v == none:
				n.Ignored++
				if !spans {
					end()
				}
			}
			continue
		}
		c, size := utf8.DecodeRuneInString(text[i:])
		i += size
		fa, fb, nf := b.Settings.FoldPair(c)
		for j := 0; j < nf; j++ {
			f := fa
			if j == 1 {
				f = fb
			}
			if f == ' ' {
				end()
				n.Spaces++
				continue
			}
			k, ok := tab.lookup(f)
			if !ok {
				n.Ignored++
				if !spans {
					end()
				}
				continue
			}
			key(k.Idx)
			n.Typed++
		}
	}
	end()
	return n
}
