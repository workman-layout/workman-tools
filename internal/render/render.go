// Package render draws a keyboard, layout, and overlays as SVG.
package render

import (
	"fmt"
	"html"
	"strings"
	"unicode/utf8"

	"github.com/workman-layout/workman-tools/internal/keygeom"
	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/labels"
	"github.com/workman-layout/workman-tools/internal/overlay"
)

// Theme controls colors, sizes, and font.
type Theme struct {
	Font       string
	Unit       float64
	KeyFill    string
	ModFill    string
	Stroke     string
	LabelColor string
	ShiftColor string
	ModColor   string
	// TextSymbols renders modifier keys as small lowercase words.
	TextSymbols bool
	// KeyIDs adds a data-key attribute (the key ID, such as KeyQ) to each key
	// shape, so a page can find and restyle keys.
	KeyIDs bool
	// Debug draws key geometry and layout diagnostics over the keyboard.
	Debug bool
	// Hits, with Debug, marks each key's hit target and finger. Nil skips it.
	Hits *keymodel.Board
}

// DefaultTheme matches the workman_layout.svg style with a cross-platform (macOS, Windows, Ubuntu) system font stack.
func DefaultTheme() Theme {
	return Theme{
		Font:       `-apple-system, BlinkMacSystemFont, "SF Pro Text", "Helvetica Neue", Helvetica, "Segoe UI", Ubuntu, "Liberation Sans", Arial, "Apple Symbols", "Segoe UI Symbol", "DejaVu Sans", "Noto Sans Symbols 2", sans-serif`,
		Unit:       60,
		KeyFill:    "#ffffff",
		ModFill:    "#e4e7ec",
		Stroke:     "#b9bfca",
		LabelColor: "#1f2430",
		ShiftColor: "#6b7280",
		ModColor:   "#4b5563",
	}
}

const pad = 1.0

func esc(s string) string { return html.EscapeString(s) }

// SVG renders the keyboard with labels from lay and decorations from ov (may be nil).
func SVG(kb *keygeom.Keyboard, lay *labels.Layout, ov *overlay.Result, th Theme) string {
	u := th.Unit
	w := kb.Width*u + 2*pad
	h := kb.Height*u + 2*pad
	if th.Debug {
		h += 16 // room for the debug footer
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" font-family="%s">`+"\n", w, h, esc(th.Font))
	b.WriteString("<g>\n")
	fmt.Fprintf(&b, "<style>.k{fill:%s;stroke:%s;stroke-width:1.2}.m{fill:%s;stroke:%s}.l{fill:%s;font-size:22px;font-weight:600}.s{fill:%s;font-size:15px;font-weight:500}.t{fill:%s;font-size:22px;font-weight:400}.w{fill:%s;font-size:15px;font-weight:400}</style>\n",
		th.KeyFill, th.Stroke, th.ModFill, th.Stroke, th.LabelColor, th.ShiftColor, th.ModColor, th.ShiftColor)

	decor := func(k keygeom.Key) *overlay.Decor {
		if ov == nil {
			return nil
		}
		return ov.Keys[k.ID]
	}

	// Pass 1: key backgrounds.
	for _, k := range kb.Keys {
		class := "k"
		if k.Mod {
			class = "k m"
		}
		style := ""
		if dec := decor(k); dec != nil && dec.Fill != "" {
			style = fmt.Sprintf(` style="fill:%s"`, dec.Fill)
		}
		if th.KeyIDs {
			style += fmt.Sprintf(` data-key="%s"`, esc(k.ID))
		}
		fmt.Fprintf(&b, "<%s class=\"%s\"%s %s/>\n", shapeTag(k), class, style, shapeAttrs(k, u))
	}

	// Pass 2: contour bands, clipped to the keyboard.
	if ov != nil && len(ov.Heatmap) > 0 {
		fmt.Fprintf(&b, `<defs><clipPath id="kbd"><rect x="%g" y="%g" width="%g" height="%g"/></clipPath></defs>`+"\n", pad, pad, kb.Width*u, kb.Height*u)
		b.WriteString(`<g clip-path="url(#kbd)">` + "\n")
		for _, layer := range ov.Heatmap {
			writeHeatmap(&b, kb, layer, u)
		}
		b.WriteString("</g>\n")
	}

	// Pass 2b: custom key outlines, drawn above all backgrounds (and heatmaps) so
	// neighboring keys' default strokes don't cover their bottom/right edges.
	for _, k := range kb.Keys {
		if dec := decor(k); dec != nil && dec.Stroke != "" {
			fmt.Fprintf(&b, "<%s %s style=\"fill:none;stroke:%s;stroke-width:1.2\"/>\n", shapeTag(k), shapeAttrs(k, u), dec.Stroke)
		}
	}

	// Pass 3: labels.
	for _, k := range kb.Keys {
		x, y := pad+k.X*u, pad+k.Y*u
		kw, kh := k.W*u, k.H*u
		cx := x + kw/2
		base, shift, tClass := label(k, lay, th.TextSymbols)
		switch {
		case base == "":
		case k.Mod && shift == "":
			// Modifier keys: bottom aligned, left on the left half, right on the right half.
			tx, anchor := x+8, "start"
			if k.X+k.W/2 > kb.Width/2 {
				tx, anchor = x+kw-8, "end"
			}
			fmt.Fprintf(&b, `<text class="%s" x="%g" y="%g" text-anchor="%s">%s</text>`+"\n", tClass, tx, y+kh-8, anchor, esc(base))
		case shift != "":
			fmt.Fprintf(&b, `<text class="s" x="%g" y="%g" text-anchor="middle">%s</text>`+"\n", cx, y+23, esc(shift))
			fmt.Fprintf(&b, `<text class="%s" x="%g" y="%g" text-anchor="middle">%s</text>`+"\n", tClass, cx, y+46, esc(base))
		default:
			off := 8.0 // ~0.36em for 22px glyphs
			if tClass == "w" {
				off = 5.4 // ~0.36em for 15px text
			}
			fmt.Fprintf(&b, `<text class="%s" x="%g" y="%g" text-anchor="middle">%s</text>`+"\n", tClass, cx, y+kh/2+off, esc(base))
		}
	}

	// Pass 4: subtle tactile bumps on the home-row index keys (F and J).
	for _, k := range kb.Keys {
		if k.ID != "KeyF" && k.ID != "KeyJ" {
			continue
		}
		fmt.Fprintf(&b, `<rect x="%g" y="%g" width="14" height="2.5" rx="1.25" style="fill:%s;opacity:0.55"/>`+"\n",
			pad+k.X*u+k.W*u/2-7, pad+k.Y*u+k.H*u-11, th.Stroke)
	}

	if th.Debug {
		writeDebug(&b, kb, lay.Keys, th.Hits, u)
	}

	b.WriteString("</g>\n</svg>\n")
	return b.String()
}

// shapeTag is the SVG element that draws the key: a polygon for the L-shaped
// ISO Enter, a rectangle for every other key.
func shapeTag(k keygeom.Key) string {
	if len(k.Shape) > 0 {
		return "polygon"
	}
	return "rect"
}

// shapeAttrs are the geometry attributes of the key's element.
func shapeAttrs(k keygeom.Key, u float64) string {
	if len(k.Shape) == 0 {
		return fmt.Sprintf(`x="%g" y="%g" width="%g" height="%g" rx="0"`, pad+k.X*u, pad+k.Y*u, k.W*u, k.H*u)
	}
	pts := make([]string, len(k.Shape))
	for i, p := range k.Shape {
		pts[i] = fmt.Sprintf("%g,%g", pad+p[0]*u, pad+p[1]*u)
	}
	return `points="` + strings.Join(pts, " ") + `"`
}

// label picks the text and class for a key. Modifier keys use symbols first.
func label(k keygeom.Key, lay *labels.Layout, text bool) (base, shift, class string) {
	if k.Mod {
		if s, ok := lay.Symbols[k.ID]; ok {
			return s, "", symClass(s, text)
		}
		if l, ok := lay.Keys[k.ID]; ok {
			return l.Base, l.Shift, "t"
		}
		return "", "", "t"
	}
	if l, ok := lay.Keys[k.ID]; ok {
		base, shift = l.Base, l.Shift
		if shift == "" && utf8.RuneCountInString(base) == 1 {
			base = strings.ToUpper(base)
		}
		return base, shift, "l"
	}
	if s, ok := lay.Symbols[k.ID]; ok {
		return s, "", symClass(s, text)
	}
	return "", "", "l"
}

// symClass styles words (and every symbol in text mode) small and subdued;
// single-character glyphs use the larger style.
func symClass(s string, text bool) string {
	if text || utf8.RuneCountInString(s) > 1 {
		return "w"
	}
	return "t"
}
