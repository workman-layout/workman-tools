package render

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/workman-layout/workman-tools/internal/charmap"
	"github.com/workman-layout/workman-tools/internal/keygeom"
	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/fingers"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
)

// fingerColors and fingerTags are indexed by fingers.Finger.
var fingerColors = [fingers.Count]string{
	"#2563eb", "#0891b2", "#16a34a", "#ca8a04", // left pinky .. index
	"#ea580c", "#dc2626", "#9333ea", "#4f46e5", // right index .. pinky
}

var fingerTags = [fingers.Count]string{"LP", "LR", "LM", "LI", "RI", "RM", "RR", "RP"}

const (
	debugColor   = "#d6249f"
	debugMissing = "#e11d48"
)

// writeDebug draws geometry and layout diagnostics on top of the keyboard: a
// unit grid, each key's bounding box and origin, its ID, its position and size
// in key units, and a red outline on character keys the layout has no label
// for. With hits set, it also marks each key's hit target and finger. Layout keys that the board does not have are listed under the board.
func writeDebug(b *strings.Builder, kb *keygeom.Keyboard, lay map[string]charmap.Label, hits *keymodel.Board, u float64) {
	b.WriteString(`<g class="debug" font-family="monospace" pointer-events="none">` + "\n")

	// Unit grid.
	for x := 0; x <= int(kb.Width); x++ {
		fmt.Fprintf(b, `<line x1="%g" y1="%g" x2="%g" y2="%g" style="stroke:%s;stroke-width:0.5;opacity:0.25"/>`+"\n",
			pad+float64(x)*u, pad, pad+float64(x)*u, pad+kb.Height*u, debugColor)
	}
	for y := 0; y <= int(kb.Height); y++ {
		fmt.Fprintf(b, `<line x1="%g" y1="%g" x2="%g" y2="%g" style="stroke:%s;stroke-width:0.5;opacity:0.25"/>`+"\n",
			pad, pad+float64(y)*u, pad+kb.Width*u, pad+float64(y)*u, debugColor)
	}

	onBoard := map[string]bool{}
	for _, k := range kb.Keys {
		onBoard[k.ID] = true
		x, y := pad+k.X*u, pad+k.Y*u

		color := debugColor
		if _, ok := lay[k.ID]; !ok && !k.Mod {
			color = debugMissing
			fmt.Fprintf(b, `<rect x="%g" y="%g" width="%g" height="%g" style="fill:%s;opacity:0.12"/>`+"\n", x, y, k.W*u, k.H*u, color)
		}
		// Bounding box (differs from the outline for shaped keys).
		fmt.Fprintf(b, `<rect x="%g" y="%g" width="%g" height="%g" style="fill:none;stroke:%s;stroke-width:1;stroke-dasharray:4 3"/>`+"\n",
			x, y, k.W*u, k.H*u, color)
		// Origin and, for shaped keys, each vertex.
		fmt.Fprintf(b, `<circle cx="%g" cy="%g" r="2.5" style="fill:%s"/>`+"\n", x, y, color)
		for _, p := range k.Shape {
			fmt.Fprintf(b, `<circle cx="%g" cy="%g" r="2" style="fill:none;stroke:%s"/>`+"\n", pad+p[0]*u, pad+p[1]*u, color)
		}
		fmt.Fprintf(b, `<text x="%g" y="%g" style="fill:%s;font-size:8px;font-weight:700">%s</text>`+"\n", x+5, y+10, color, esc(k.ID))
		fmt.Fprintf(b, `<text x="%g" y="%g" style="fill:%s;font-size:8px">%s,%s %sx%s</text>`+"\n",
			x+5, y+k.H*u-4, color, num(k.X), num(k.Y), num(k.W), num(k.H))
	}

	if hits != nil {
		writeHits(b, hits, u)
	}

	var extra []string
	for id := range lay {
		if !onBoard[id] {
			extra = append(extra, id)
		}
	}
	if len(extra) > 0 {
		sort.Strings(extra)
		fmt.Fprintf(b, `<text x="%g" y="%g" style="fill:%s;font-size:10px">layout keys not on board: %s</text>`+"\n",
			pad+2, pad+kb.Height*u+12, debugMissing, esc(strings.Join(extra, ", ")))
	}
	b.WriteString("</g>\n")
}

// writeHits marks the hit target of every key the typing model knows: a dot in
// the finger's color with a crosshair, and the finger tag.
// keymodel measures Y as the row index whatever the hit target, so for the
// center target the dot is drawn half a unit lower, in the middle of the cap.
func writeHits(b *strings.Builder, hits *keymodel.Board, u float64) {
	dy := 0.0
	if hits.Settings.HitTarget == settings.HitCenter {
		dy = 0.5
	}
	for _, k := range hits.Keys {
		x, y := pad+k.X*u, pad+(k.Y+dy)*u
		c := fingerColors[k.Finger]
		fmt.Fprintf(b, `<path d="M%g %gh8M%g %gv8" style="stroke:%s;stroke-width:0.75" transform="translate(-4 -4)"/>`+"\n", x, y+4, x+4, y, c)
		fmt.Fprintf(b, `<circle cx="%g" cy="%g" r="2" style="fill:%s"><title>%s %s (%s, %s)</title></circle>`+"\n",
			x, y, c, esc(k.ID), k.Finger, num(k.X), num(k.Y))
		fmt.Fprintf(b, `<text x="%g" y="%g" text-anchor="middle" style="fill:%s;font-size:8px;font-weight:700">%s</text>`+"\n",
			x, y+11, c, fingerTags[k.Finger])
	}
}

// num formats a key-unit value with at most two decimals.
func num(v float64) string { return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) }
