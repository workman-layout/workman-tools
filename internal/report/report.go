// Package report renders layout comparisons as text tables.
package report

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/fingers"
	"github.com/workman-layout/workman-tools/internal/layout"
	"github.com/workman-layout/workman-tools/internal/metrics"
)

// Column is one layout's results.
type Column struct {
	Layout  *layout.Layout
	Metrics metrics.Metrics
}

type row struct {
	label  string
	values []float64
	format string
	best   int // -1: lowest value is marked; 0: nothing marked
}

// Table writes a comparison for one text (or the combined total): one column
// per layout, one row per metric. With two or more layouts, the lowest travel, strain, and
// middle-column values are marked with "*". Other metrics are not ranked because the page treats
// them as trade-offs rather than better or worse.
func Table(w io.Writer, title string, cols []Column, b *keymodel.Board) {
	if len(cols) == 0 {
		return
	}
	fmt.Fprintf(w, "%s\n%s\n", title, strings.Repeat("=", len(title)))
	m0 := cols[0].Metrics
	fmt.Fprintf(w, "%d total keys (%d spaces), %d characters ignored, %d adjacent pairs\n\n", m0.TotalKeys(), m0.Spaces, m0.Ignored, m0.Pairs)

	vals := func(f func(metrics.Metrics) float64) []float64 {
		out := make([]float64, len(cols))
		for i, c := range cols {
			out[i] = f(c.Metrics)
		}
		return out
	}
	rows := []row{
		{"Finger travel (m)", vals(func(m metrics.Metrics) float64 { return m.TravelM }), "%.2f", -1},
		{"Same finger (SFU) %", vals(metrics.Metrics.SFUPct), "%.2f", 0},
		{"Keystrokes per SFU", vals(metrics.Metrics.KeystrokesPerSFU), "%.2f", 0},
		{"Same hand (SHU) %", vals(metrics.Metrics.SHUPct), "%.2f", 0},
		{"Keystrokes per hand stroke", vals(metrics.Metrics.MeanHandRun), "%.2f", 0},
		{"Middle columns %", vals(metrics.Metrics.MiddlePct), "%.2f", -1},
		{"Rolls in %", vals(metrics.Metrics.RollInPct), "%.2f", 0},
		{"Rolls out %", vals(metrics.Metrics.RollOutPct), "%.2f", 0},
		{"Scissors %", vals(metrics.Metrics.ScissorPct), "%.2f", 0},
		{"Lateral stretches %", vals(metrics.Metrics.LSBPct), "%.2f", 0},
		{"Avg key strain (1-5)", vals(metrics.Metrics.AvgStrain), "%.2f", -1},
		{"Left hand %", vals(func(m metrics.Metrics) float64 { return m.HandPct(fingers.Left) }), "%.2f", 0},
		{"Right hand %", vals(func(m metrics.Metrics) float64 { return m.HandPct(fingers.Right) }), "%.2f", 0},
		{"Number row %", vals(func(m metrics.Metrics) float64 { return m.RowPct(keymodel.RowNumber) }), "%.2f", 0},
		{"Top row %", vals(func(m metrics.Metrics) float64 { return m.RowPct(keymodel.RowTop) }), "%.2f", 0},
		{"Home row %", vals(func(m metrics.Metrics) float64 { return m.RowPct(keymodel.RowHome) }), "%.2f", 0},
		{"Bottom row %", vals(func(m metrics.Metrics) float64 { return m.RowPct(keymodel.RowBottom) }), "%.2f", 0},
	}
	for f := fingers.Finger(0); f < fingers.Count; f++ {
		f := f
		rows = append(rows, row{f.String() + " %", vals(func(m metrics.Metrics) float64 { return m.FingerPct(f) }), "%.2f", 0})
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprint(tw, "Metric")
	for _, c := range cols {
		fmt.Fprintf(tw, "\t%s", c.Layout.Name)
	}
	fmt.Fprintln(tw)
	for _, r := range rows {
		// Mark the lowest value, only when there is something to compare it to.
		// Ties are all marked; if every layout ties, nothing is marked.
		min, max := r.values[0], r.values[0]
		for _, v := range r.values {
			if v < min {
				min = v
			}
			if v > max {
				max = v
			}
		}
		ranked := r.best == -1 && len(r.values) > 1 && min != max
		fmt.Fprint(tw, r.label)
		for _, v := range r.values {
			s := fmt.Sprintf(r.format, v)
			if ranked && v == min {
				s += " *"
			}
			fmt.Fprintf(tw, "\t%s", s)
		}
		fmt.Fprintln(tw)
	}
	tw.Flush()
	if len(cols) > 1 {
		fmt.Fprintln(w, "\n* lowest of the layouts compared (travel, strain, and middle columns only)")
	}

	topBigrams(w, "same-finger", cols, b, func(bg metrics.Bigram) bool { return bg.SameFinger })
	topBigrams(w, "inward roll", cols, b, func(bg metrics.Bigram) bool { return bg.RollIn })
	topBigrams(w, "outward roll", cols, b, func(bg metrics.Bigram) bool { return bg.RollOut })
	topBigrams(w, "scissor", cols, b, func(bg metrics.Bigram) bool { return bg.Scissor })
	topBigrams(w, "lateral-stretch", cols, b, func(bg metrics.Bigram) bool { return bg.LSB })
}

// topBigrams writes the ten most frequent bigrams of one kind, per layout,
// each as a percent of pairs.
func topBigrams(w io.Writer, kind string, cols []Column, b *keymodel.Board, only func(metrics.Bigram) bool) {
	const topN = 10
	fmt.Fprintf(w, "\nTop %d %s bigrams (%% of pairs)\n", topN, kind)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprint(tw, "Rank")
	for _, c := range cols {
		fmt.Fprintf(tw, "\t%s", c.Layout.Name)
	}
	fmt.Fprintln(tw)
	tops := make([][]metrics.Bigram, len(cols))
	for i, c := range cols {
		tops[i] = c.Metrics.TopBigrams(b, topN, only)
	}
	for rank := 0; rank < topN; rank++ {
		fmt.Fprintf(tw, "%d", rank+1)
		for i, c := range cols {
			if rank >= len(tops[i]) {
				fmt.Fprint(tw, "\t-")
				continue
			}
			bg := tops[i][rank]
			label := keyLabel(c.Layout, bg.From) + keyLabel(c.Layout, bg.To)
			p := 0.0
			if c.Metrics.Pairs > 0 {
				p = 100 * float64(bg.Count) / float64(c.Metrics.Pairs)
			}
			fmt.Fprintf(tw, "\t%s %.2f", label, p)
		}
		fmt.Fprintln(tw)
	}
	tw.Flush()
	fmt.Fprintln(w)
}

// HeatFill writes a keyimage "heatfill" overlay (YAML) giving each key's share of
// keystrokes, in percent, on a blue gradient from 0 to max. Keys are listed in board order.
// The overlay's name and layout are both the layout name; keyimage -outdir names the file
// after it and draws that layout. Write "---" between overlays to make a multi-document stream.
func HeatFill(w io.Writer, name string, m metrics.Metrics, b *keymodel.Board, max float64) {
	fmt.Fprintf(w, "name: %s\n", name)
	fmt.Fprintf(w, "layout: %s\n", name)
	fmt.Fprintln(w, "type: heatfill")
	fmt.Fprintln(w, `gradient: ["#ffffff", "#e4e8f6", "#7f8ccb"]`)
	fmt.Fprintln(w, "min: 0")
	fmt.Fprintf(w, "max: %.2f\n", max)
	fmt.Fprintln(w, `stroke: "#000000"`)
	fmt.Fprintln(w, "legend: true")
	fmt.Fprintln(w, "values:")
	for _, k := range b.Keys {
		p := 0.0
		if m.Keystrokes > 0 {
			p = 100 * float64(m.Keys[k.ID]) / float64(m.Keystrokes)
		}
		fmt.Fprintf(w, "  %s: %.2f\n", k.ID, p)
	}
}

// MaxKeyPct is the largest single-key share of keystrokes, in percent.
func MaxKeyPct(m metrics.Metrics) float64 {
	max := 0.0
	for _, n := range m.Keys {
		if m.Keystrokes > 0 && 100*float64(n)/float64(m.Keystrokes) > max {
			max = 100 * float64(n) / float64(m.Keystrokes)
		}
	}
	return max
}

// keyLabel is the one-character label for a key in the bigram table: its
// unshifted character in upper case, or ↵ for Enter.
func keyLabel(l *layout.Layout, id string) string {
	if id == keymodel.EnterID {
		return "↵"
	}
	return strings.ToUpper(string(l.Char(id)))
}
