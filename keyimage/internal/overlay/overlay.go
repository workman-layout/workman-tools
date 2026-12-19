// Package overlay applies color coding and heatmaps on top of a layout.
package overlay

import (
	"fmt"
	"math"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Overlay is a parsed overlay file.
//
// Types:
//
//	fill  keys: id -> color; optional stroke: outline color for those keys
//	heatmap values: id -> number; drawn as contour bands (low..high) with outlines
//	heatfill  values: id -> number; each key filled with its gradient color; optional stroke: outline color
type Overlay struct {
	Name     string             `yaml:"name"`
	Type     string             `yaml:"type"`
	Keys     map[string]string  `yaml:"keys"`
	Values   map[string]float64 `yaml:"values"`
	Gradient []string           `yaml:"gradient"`
	Min      *float64           `yaml:"min"`
	Max      *float64           `yaml:"max"`
	Stroke   string             `yaml:"stroke"` // fill, heatfill: optional outline color for the filled keys
}

// Decor is what an overlay adds to one key.
type Decor struct {
	Fill   string
	Stroke string
}

// HeatmapLayer is one heatmap overlay: normalized intensity (0..1) per key ID.
type HeatmapLayer struct {
	Gradient []string
	T        map[string]float64
}

// Result is the combined effect of all overlays.
type Result struct {
	Keys    map[string]*Decor
	Heatmap []HeatmapLayer
}

// Load reads an overlay from a YAML file.
func Load(path string) (*Overlay, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var o Overlay
	if err := yaml.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("overlay %q: %w", path, err)
	}
	return &o, nil
}

// Apply combines overlays in order; later ones draw on top.
func Apply(ovs []*Overlay) (*Result, error) {
	r := &Result{Keys: map[string]*Decor{}}
	d := func(id string) *Decor {
		if r.Keys[id] == nil {
			r.Keys[id] = &Decor{}
		}
		return r.Keys[id]
	}
	for _, o := range ovs {
		switch o.Type {
		case "fill":
			for id, c := range o.Keys {
				d(id).Fill = c
				if o.Stroke != "" {
					d(id).Stroke = o.Stroke
				}
			}
		case "heatmap", "heatfill":
			grad := o.Gradient
			if len(grad) < 2 {
				if o.Type == "heatmap" {
					grad = []string{"#3b82f6", "#fde047", "#ef4444"}
				} else {
					grad = []string{"#ffffff", "#ff4d4d"}
				}
			}
			lo, hi := bounds(o)
			layer := HeatmapLayer{Gradient: grad, T: map[string]float64{}}
			for id, v := range o.Values {
				t := 0.0
				if hi > lo {
					t = (v - lo) / (hi - lo)
				}
				t = math.Max(0, math.Min(1, t))
				if o.Type == "heatmap" {
					layer.T[id] = t
				} else {
					d(id).Fill = Interpolate(grad, t)
					if o.Stroke != "" {
						d(id).Stroke = o.Stroke
					}
				}
			}
			if o.Type == "heatmap" {
				r.Heatmap = append(r.Heatmap, layer)
			}
		default:
			return nil, fmt.Errorf("overlay %q: unknown type %q (want fill, heatmap, or heatfill)", o.Name, o.Type)
		}
	}
	return r, nil
}

func bounds(o *Overlay) (lo, hi float64) {
	first := true
	for _, v := range o.Values {
		if first || v < lo {
			lo = v
		}
		if first || v > hi {
			hi = v
		}
		first = false
	}
	if o.Min != nil {
		lo = *o.Min
	}
	if o.Max != nil {
		hi = *o.Max
	}
	return
}

// Interpolate returns the color at t (0..1) along a multi-stop gradient of #rrggbb colors.
func Interpolate(stops []string, t float64) string {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	pos := t * float64(len(stops)-1)
	i := int(pos)
	if i >= len(stops)-1 {
		i = len(stops) - 2
	}
	f := pos - float64(i)
	a, b := parse(stops[i]), parse(stops[i+1])
	var c [3]int
	for k := range c {
		c[k] = int(float64(a[k]) + (float64(b[k])-float64(a[k]))*f + 0.5)
	}
	return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])
}

func parse(s string) [3]int {
	var c [3]int
	if len(s) == 7 && s[0] == '#' {
		for k := range c {
			v, _ := strconv.ParseUint(s[1+2*k:3+2*k], 16, 8)
			c[k] = int(v)
		}
	}
	return c
}
