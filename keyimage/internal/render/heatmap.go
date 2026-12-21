package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/workman-layout/workman-tools/keyimage/internal/keyboard"
	"github.com/workman-layout/workman-tools/keyimage/internal/overlay"
)

// Heatmap levels of the summed intensity field. Each level is drawn as a filled,
// outlined region; higher levels are drawn on top.
var heatmapLevels = []float64{0.1, 0.3, 0.5, 0.7, 0.9}

const (
	heatmapStep   = 3.0  // grid resolution in px
	heatmapSigma  = 0.42 // gaussian spread, in key units
	heatmapMargin = 2.0  // grid padding around the keyboard, in key units
)

// writeHeatmap draws the contour bands of one heatmap layer.
func writeHeatmap(b *strings.Builder, kb *keyboard.Keyboard, layer overlay.HeatmapLayer, u float64) {
	type src struct{ x, y, amp float64 }
	var srcs []src
	for _, k := range kb.Keys {
		if t, ok := layer.T[k.ID]; ok {
			srcs = append(srcs, src{pad + (k.X+k.W/2)*u, pad + (k.Y+k.H/2)*u, 0.15 + 0.85*t})
		}
	}
	if len(srcs) == 0 {
		return
	}

	x0, y0 := pad-heatmapMargin*u, pad-heatmapMargin*u
	w := int((kb.Width+2*heatmapMargin)*u/heatmapStep) + 1
	h := int((kb.Height+2*heatmapMargin)*u/heatmapStep) + 1
	sigma := heatmapSigma * u
	f := make([]float64, w*h)
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			px, py := x0+float64(i)*heatmapStep, y0+float64(j)*heatmapStep
			v := 0.0
			for _, s := range srcs {
				dx, dy := px-s.x, py-s.y
				v += s.amp * math.Exp(-(dx*dx+dy*dy)/(2*sigma*sigma))
			}
			f[j*w+i] = v
		}
	}

	for _, lv := range heatmapLevels {
		color := overlay.Interpolate(layer.Gradient, lv)
		edge := overlay.Interpolate([]string{color, "#000000"}, 0.35)
		var d strings.Builder
		for _, loop := range heatmaps(f, w, h, lv) {
			for n, p := range loop {
				c := 'L'
				if n == 0 {
					c = 'M'
				}
				fmt.Fprintf(&d, "%c%.1f %.1f", c, x0+p[0]*heatmapStep, y0+p[1]*heatmapStep)
			}
			d.WriteString("Z")
		}
		if d.Len() == 0 {
			continue
		}
		fmt.Fprintf(b, `<path d="%s" fill="%s" fill-opacity="0.55" fill-rule="evenodd" stroke="%s" stroke-width="1.5" stroke-linejoin="round"/>`+"\n", d.String(), color, edge)
	}
}

type seg struct{ a, b int } // edge keys of the two endpoints

// heatmaps runs marching squares on f at level lv and returns closed loops in
// grid coordinates. The field must be below lv along its border.
func heatmaps(f []float64, w, h int, lv float64) [][][2]float64 {
	pts := map[int][2]float64{}
	at := func(i, j int) float64 { return f[j*w+i] }
	// Edge keys: horizontal edge between (i,j)-(i+1,j) is 2*(j*w+i); vertical edge (i,j)-(i,j+1) is 2*(j*w+i)+1.
	hedge := func(i, j int) int {
		k := 2 * (j*w + i)
		if _, ok := pts[k]; !ok {
			a, c := at(i, j), at(i+1, j)
			pts[k] = [2]float64{float64(i) + (lv-a)/(c-a), float64(j)}
		}
		return k
	}
	vedge := func(i, j int) int {
		k := 2*(j*w+i) + 1
		if _, ok := pts[k]; !ok {
			a, c := at(i, j), at(i, j+1)
			pts[k] = [2]float64{float64(i), float64(j) + (lv-a)/(c-a)}
		}
		return k
	}

	var segs []seg
	for j := 0; j < h-1; j++ {
		for i := 0; i < w-1; i++ {
			tl, tr, br, bl := at(i, j), at(i+1, j), at(i+1, j+1), at(i, j+1)
			c := 0
			if tl >= lv {
				c |= 1
			}
			if tr >= lv {
				c |= 2
			}
			if br >= lv {
				c |= 4
			}
			if bl >= lv {
				c |= 8
			}
			if c == 0 || c == 15 {
				continue
			}
			T := func() int { return hedge(i, j) }
			B := func() int { return hedge(i, j+1) }
			L := func() int { return vedge(i, j) }
			R := func() int { return vedge(i+1, j) }
			add := func(a, b int) { segs = append(segs, seg{a, b}) }
			center := (tl+tr+br+bl)/4 >= lv
			switch c {
			case 1, 14:
				add(L(), T())
			case 2, 13:
				add(T(), R())
			case 3, 12:
				add(L(), R())
			case 4, 11:
				add(R(), B())
			case 6, 9:
				add(T(), B())
			case 7, 8:
				add(L(), B())
			case 5:
				if center {
					add(T(), R())
					add(L(), B())
				} else {
					add(L(), T())
					add(R(), B())
				}
			case 10:
				if center {
					add(L(), T())
					add(R(), B())
				} else {
					add(T(), R())
					add(L(), B())
				}
			}
		}
	}

	byKey := map[int][]int{}
	for n, s := range segs {
		byKey[s.a] = append(byKey[s.a], n)
		byKey[s.b] = append(byKey[s.b], n)
	}
	used := make([]bool, len(segs))
	var loops [][][2]float64
	for n := range segs {
		if used[n] {
			continue
		}
		used[n] = true
		start, cur := segs[n].a, segs[n].b
		loop := [][2]float64{pts[start]}
		for cur != start {
			loop = append(loop, pts[cur])
			next := -1
			for _, m := range byKey[cur] {
				if !used[m] {
					next = m
					break
				}
			}
			if next < 0 {
				break
			}
			used[next] = true
			if segs[next].a == cur {
				cur = segs[next].b
			} else {
				cur = segs[next].a
			}
		}
		loops = append(loops, loop)
	}
	return loops
}
