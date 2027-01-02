package keygeom

import (
	"math"
	"testing"
)

func TestKeyboardsAre15UnitsWide(t *testing.T) {
	for _, n := range []string{"ansi", "iso"} {
		kb, err := Get(n)
		if err != nil {
			t.Fatal(err)
		}
		if kb.Width != 15 || kb.Height != 5 {
			t.Errorf("%s: %v x %v, want 15 x 5", n, kb.Width, kb.Height)
		}
	}
	if _, err := Get("bogus"); err == nil {
		t.Error("unknown keyboard should fail")
	}
}

func TestRowsDoNotOverlap(t *testing.T) {
	for _, n := range Names() {
		kb, _ := Get(n)
		for i, a := range kb.Keys {
			for _, b := range kb.Keys[i+1:] {
				if len(a.Shape) > 0 || len(b.Shape) > 0 {
					continue // bounding boxes of L-shaped keys overlap their neighbors; see TestISO
				}
				if a.X < b.X+b.W-1e-9 && b.X < a.X+a.W-1e-9 && a.Y < b.Y+b.H-1e-9 && b.Y < a.Y+a.H-1e-9 {
					t.Errorf("%s: %s overlaps %s", n, a.ID, b.ID)
				}
			}
		}
	}
}

func TestISO(t *testing.T) {
	kb, _ := Get("iso")
	get := func(id string) Key { k, ok := kb.Key(id); _ = ok; return k }
	// Backslash is on the home row after the apostrophe.
	if b, q := get("Backslash"), get("Quote"); b.Y != 2 || b.X != q.X+q.W {
		t.Errorf("backslash %+v, quote %+v", b, q)
	}
	// The extra key sits between left Shift and Z, so the letters line up with ANSI.
	ansi, _ := Get("ansi")
	for _, id := range []string{"KeyQ", "KeyA", "KeyZ", "Slash"} {
		a, _ := ansi.Key(id)
		if k := get(id); k.X != a.X || k.Y != a.Y {
			t.Errorf("%s: ISO (%v,%v), ANSI (%v,%v)", id, k.X, k.Y, a.X, a.Y)
		}
	}
	if k := get("IntlBackslash"); k.Y != 3 || k.W != 1 {
		t.Errorf("IntlBackslash %+v", k)
	}
	// Enter is an L: two rows tall, 1.5 wide on top and 1.25 on the home row, ending at the right edge.
	e := get("Enter")
	if e.H != 2 || e.X+e.W != 15 || len(e.Shape) != 6 || math.Abs(e.Shape[4][0]-(e.X+0.25)) > 1e-9 {
		t.Errorf("Enter %+v", e)
	}
	// The L's notch is exactly where the backslash ends.
	if bs := get("Backslash"); math.Abs(e.Shape[4][0]-(bs.X+bs.W)) > 1e-9 {
		t.Errorf("Enter notch at %v, backslash ends at %v", e.Shape[4][0], bs.X+bs.W)
	}
	if !IsKey("IntlBackslash") {
		t.Error("IsKey should know the ISO key")
	}
}

func TestApplet(t *testing.T) {
	kb, err := Get("applet")
	if err != nil {
		t.Fatal(err)
	}
	get := func(id string) Key { k, _ := kb.Key(id); return k }
	if kb.Width != 15 || kb.Height != 5 {
		t.Errorf("%v x %v, want 15 x 5", kb.Width, kb.Height)
	}
	// The backslash is the 14th number-row key, before a 1-unit Backspace.
	bs, back, eq := get("Backslash"), get("Backspace"), get("Equal")
	if bs.Y != 0 || bs.X != eq.X+eq.W || back.X != bs.X+bs.W || back.W != 1 || back.X+back.W != 15 {
		t.Errorf("backslash %+v, backspace %+v", bs, back)
	}
	// The first letters sit at the applet's pixel offsets (28, 34, and 44 px over 18 px).
	for id, px := range map[string]float64{"KeyQ": 28, "KeyA": 34, "KeyZ": 44} {
		if k := get(id); math.Abs(k.X-px/18) > 1e-9 {
			t.Errorf("%s at %v, want %v", id, k.X, px/18)
		}
	}
	if k := get("IntlBackslash"); k.Y != 3 || k.W != 1 {
		t.Errorf("blank slot %+v", k)
	}
	// Enter is a backward-L: narrower on the top row, wider on the home row, ending at the right edge.
	e := get("Enter")
	br, q := get("BracketRight"), get("Quote")
	if e.H != 2 || e.X != q.X+q.W || e.X+e.W != 15 || len(e.Shape) != 6 || math.Abs(e.Shape[0][0]-(br.X+br.W)) > 1e-9 || e.Shape[0][0] <= e.X {
		t.Errorf("Enter %+v", e)
	}
}
