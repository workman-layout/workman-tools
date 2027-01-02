package keymodel

import (
	"math"
	"testing"

	"github.com/workman-layout/workman-tools/internal/keygeom"
	"github.com/workman-layout/workman-tools/internal/keymodel/fingers"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
)

func TestKeyCountAndFingers(t *testing.T) {
	b := New(settings.Default())
	// 13 number row + 13 top + 11 home + 10 bottom + Enter.
	if len(b.Keys) != 48 {
		t.Fatalf("keys = %d, want 48", len(b.Keys))
	}
	perFinger := map[fingers.Finger]int{}
	for _, k := range b.Keys {
		perFinger[k.Finger]++
	}
	want := map[fingers.Finger]int{
		fingers.LeftPinky: 5, fingers.LeftRing: 4, fingers.LeftMiddle: 4, fingers.LeftIndex: 8,
		fingers.RightIndex: 8, fingers.RightMiddle: 4, fingers.RightRing: 4, fingers.RightPinky: 11,
	}
	for f, n := range want {
		if perFinger[f] != n {
			t.Errorf("%v: %d keys, want %d", f, perFinger[f], n)
		}
	}
}

func TestFingerAssignments(t *testing.T) {
	b := New(settings.Default())
	cases := map[string]fingers.Finger{
		"KeyQ": fingers.LeftPinky, "KeyZ": fingers.LeftPinky,
		"KeyT": fingers.LeftIndex, "KeyG": fingers.LeftIndex, "KeyB": fingers.LeftIndex, "KeyR": fingers.LeftIndex,
		"KeyY": fingers.RightIndex, "KeyH": fingers.RightIndex, "KeyN": fingers.RightIndex, "KeyU": fingers.RightIndex,
		"KeyM": fingers.RightIndex, "Comma": fingers.RightMiddle,
		"Slash": fingers.RightPinky, "Semicolon": fingers.RightPinky,
		"Digit1": fingers.LeftPinky, "Digit5": fingers.LeftIndex, "Digit6": fingers.RightIndex,
		"Digit0": fingers.RightPinky, "Minus": fingers.RightPinky, "Backquote": fingers.LeftPinky,
		"BracketLeft": fingers.RightPinky, "Backslash": fingers.RightPinky,
		"Quote": fingers.RightPinky,
	}
	for id, want := range cases {
		k, ok := b.Key(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if k.Finger != want {
			t.Errorf("%s: %v, want %v", id, k.Finger, want)
		}
	}
}

func TestHomes(t *testing.T) {
	b := New(settings.Default())
	want := map[fingers.Finger]string{
		fingers.LeftPinky: "KeyA", fingers.LeftRing: "KeyS", fingers.LeftMiddle: "KeyD", fingers.LeftIndex: "KeyF",
		fingers.RightIndex: "KeyJ", fingers.RightMiddle: "KeyK", fingers.RightRing: "KeyL", fingers.RightPinky: "Semicolon",
	}
	for f, id := range want {
		if got := b.Home(f).ID; got != id {
			t.Errorf("home(%v) = %s, want %s", f, got, id)
		}
	}
}

func TestMiddleColumns(t *testing.T) {
	b := New(settings.Default())
	mid := map[string]bool{"KeyT": true, "KeyG": true, "KeyB": true, "KeyY": true, "KeyH": true, "KeyN": true, "Digit5": true, "Digit6": true}
	for _, k := range b.Keys {
		if k.MiddleColumn() != mid[k.ID] {
			t.Errorf("%s MiddleColumn = %v", k.ID, k.MiddleColumn())
		}
	}
}

func TestDistances(t *testing.T) {
	b := New(settings.Default())
	get := func(id string) Key { k, _ := b.Key(id); return k }
	if d := Distance(get("KeyF"), get("KeyG")); math.Abs(d-1) > 1e-9 {
		t.Errorf("F-G = %v, want 1", d)
	}
	// Q is up-left of A by a quarter unit: hypot(0.25, 1).
	if d := Distance(get("KeyQ"), get("KeyA")); math.Abs(d-math.Hypot(0.25, 1)) > 1e-9 {
		t.Errorf("Q-A = %v", d)
	}
	// Home keys cost nothing.
	if m := b.HomeMeters(get("KeyD")); m != 0 {
		t.Errorf("home distance = %v", m)
	}
	// G is one unit from F: 19.05 mm.
	if m := b.HomeMeters(get("KeyG")); math.Abs(m-0.01905) > 1e-9 {
		t.Errorf("G distance = %v m, want 0.01905", m)
	}
}

func TestStaggerAndExtraKeys(t *testing.T) {
	b := New(settings.Default())
	get := func(id string) Key { k, _ := b.Key(id); return k }
	// Number row 1 sits half a unit left of Q; 2 is half a unit left of W.
	if d := get("KeyQ").X - get("Digit1").X; math.Abs(d-0.5) > 1e-9 {
		t.Errorf("Q-1 offset = %v, want 0.5", d)
	}
	// Space is not on the board.
	if _, ok := b.Key("Space"); ok {
		t.Error("Space should not be a board key")
	}
	// Enter is a right-pinky home-row key, but not a home key, and does not
	// replace the semicolon as the pinky's home.
	e := get("Enter")
	if e.Row != RowHome || e.Finger != fingers.RightPinky || e.Home || e.MiddleColumn() {
		t.Errorf("Enter = %+v", e)
	}
	if b.Home(fingers.RightPinky).ID != "Semicolon" {
		t.Error("right pinky home changed")
	}
	// Enter is 2.625 units from the semicolon: 1 unit to the quote's right edge
	// plus the half-width gap to the cap center.
	if d := Distance(get("Semicolon"), e); math.Abs(d-2.625) > 1e-9 {
		t.Errorf("; to Enter = %v, want 2.625", d)
	}
}

func compatBoard() *Board { return New(settings.Compat()) }

func TestCompatGeometry(t *testing.T) {
	b := compatBoard()
	get := func(id string) Key { k, _ := b.Key(id); return k }
	// Enter is 2 units from the semicolon, and 18 mm is one unit.
	if d := Distance(get("Semicolon"), get("Enter")); math.Abs(d-2) > 1e-9 {
		t.Errorf("; to Enter = %v, want 2", d)
	}
	if m := b.HomeMeters(get("KeyG")); math.Abs(m-0.018) > 1e-9 {
		t.Errorf("G distance = %v m, want 0.018", m)
	}
	// Backslash is on the number row.
	if get("Backslash").Row != RowNumber {
		t.Errorf("backslash row = %d", get("Backslash").Row)
	}
	// Pixel stagger: Q is 28/18 from the left edge, 1 is 1 unit.
	if d := get("KeyQ").X - get("Digit1").X; math.Abs(d-(28.0/18-1)) > 1e-9 {
		t.Errorf("Q-1 offset = %v", d)
	}
	// Z is 44/18 from the left edge; A is 34/18.
	if d := get("KeyZ").X - get("KeyA").X; math.Abs(d-10.0/18) > 1e-9 {
		t.Errorf("Z-A offset = %v", d)
	}
	// Top-left hit target: the backslash is one unit from Equal on the same row.
	if d := Distance(get("Equal"), get("Backslash")); math.Abs(d-1) > 1e-9 {
		t.Errorf("= to \\ = %v, want 1", d)
	}
}

func TestHitTargetOnlyMovesWideKeys(t *testing.T) {
	// Between 1-wide keys the hit target does not change distances; the ANSI
	// backslash is 1.5 wide, so its center is half a unit to the right of its corner.
	center := New(settings.Default())
	s := settings.Default()
	s.HitTarget = settings.HitTopLeft
	corner := New(s)
	for _, pair := range [][2]string{{"KeyQ", "KeyA"}, {"KeyF", "KeyB"}} {
		a, _ := center.Key(pair[0])
		b, _ := center.Key(pair[1])
		c, _ := corner.Key(pair[0])
		d, _ := corner.Key(pair[1])
		if math.Abs(Distance(a, b)-Distance(c, d)) > 1e-9 {
			t.Errorf("%v: center %v, corner %v", pair, Distance(a, b), Distance(c, d))
		}
	}
	a, _ := center.Key("BracketRight")
	b, _ := center.Key("Backslash")
	c, _ := corner.Key("BracketRight")
	d, _ := corner.Key("Backslash")
	if math.Abs(Distance(a, b)-1.25) > 1e-9 || math.Abs(Distance(c, d)-1) > 1e-9 {
		t.Errorf("] to \\: center %v, corner %v", Distance(a, b), Distance(c, d))
	}
}

func TestISOBackslash(t *testing.T) {
	s := settings.Default()
	s.Keyboard = settings.KeyboardISO
	b := New(s)
	k, _ := b.Key("Backslash")
	q, _ := b.Key("Quote")
	// On ISO the backslash is the home-row key after the apostrophe, still typed by the right pinky.
	if k.Row != RowHome || k.Finger != fingers.RightPinky || len(b.Keys) != 48 {
		t.Errorf("ISO backslash = %+v, keys %d", k, len(b.Keys))
	}
	if d := Distance(q, k); math.Abs(d-1) > 1e-9 {
		t.Errorf("' to \\ = %v, want 1", d)
	}
	// The letters are where they are on ANSI.
	ansi := New(settings.Default())
	for _, id := range []string{"KeyQ", "KeyA", "KeyZ", "KeyM"} {
		a, _ := ansi.Key(id)
		i, _ := b.Key(id)
		if a.X != i.X || a.Row != i.Row {
			t.Errorf("%s differs: ANSI %+v ISO %+v", id, a, i)
		}
	}
	if ids := CharKeyIDs(); ids[RowTop][12] != "Backslash" {
		t.Error("layout order must not change with the board")
	}
}

func TestMatchesKeyimageBoard(t *testing.T) {
	// The tester's ANSI board is the shared keygeom board: the keys sit where keyimage draws them.
	s := settings.Default()
	s.HitTarget = settings.HitTopLeft
	b := New(s)
	phys, _ := keygeom.Get("ansi")
	for _, k := range b.Keys {
		if k.ID == EnterID {
			continue
		}
		p, _ := phys.Key(k.ID)
		if k.X != p.X || k.Y != p.Y {
			t.Errorf("%s at (%v,%v), keygeom says (%v,%v)", k.ID, k.X, k.Y, p.X, p.Y)
		}
	}
	// Default Enter offset puts Enter at the center of keyimage's Enter cap.
	e, _ := New(settings.Default()).Key(EnterID)
	enter, _ := phys.Key("Enter")
	semi, _ := New(settings.Default()).Key("Semicolon")
	if math.Abs(e.X-(enter.X+enter.W/2)) > 1e-9 || semi.X >= e.X {
		t.Errorf("Enter x = %v, cap center %v", e.X, enter.X+enter.W/2)
	}
}
