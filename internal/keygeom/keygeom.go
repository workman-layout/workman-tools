package keygeom

import (
	"fmt"
	"sort"
)

// Key is a single physical key, in key-unit coordinates (1 unit = one standard
// key). X and Y are the top-left corner, measured from the left edge of the
// backquote key and the top of the number row.
type Key struct {
	ID         string
	X, Y, W, H float64
	Mod        bool
	// Shape is the outline when the key is not a rectangle (the ISO Enter),
	// as absolute points in key units. X, Y, W, and H are its bounding box.
	Shape [][2]float64
}

// Keyboard is a set of positioned keys.
type Keyboard struct {
	Name          string
	Keys          []Key
	Width, Height float64 // in units
}

// Key returns the key with the given ID.
func (kb *Keyboard) Key(id string) (Key, bool) {
	for _, k := range kb.Keys {
		if k.ID == id {
			return k, true
		}
	}
	return Key{}, false
}

// ansiRows lists the key IDs of the ANSI and ortho keyboards, top to bottom.
var ansiRows = [][]string{
	{"Backquote", "Digit1", "Digit2", "Digit3", "Digit4", "Digit5", "Digit6", "Digit7", "Digit8", "Digit9", "Digit0", "Minus", "Equal", "Backspace"},
	{"Tab", "KeyQ", "KeyW", "KeyE", "KeyR", "KeyT", "KeyY", "KeyU", "KeyI", "KeyO", "KeyP", "BracketLeft", "BracketRight", "Backslash"},
	{"CapsLock", "KeyA", "KeyS", "KeyD", "KeyF", "KeyG", "KeyH", "KeyJ", "KeyK", "KeyL", "Semicolon", "Quote", "Enter"},
	{"ShiftLeft", "KeyZ", "KeyX", "KeyC", "KeyV", "KeyB", "KeyN", "KeyM", "Comma", "Period", "Slash", "ShiftRight"},
	{"ControlLeft", "AltLeft", "MetaLeft", "Space", "MetaRight", "AltRight", "ControlRight"},
}

// isoRows lists the ISO keyboard. The backslash (the key code of the "#~" key
// on UK boards) sits at the end of the home row, and there is an extra key
// between left Shift and Z (IntlBackslash). The tall, L-shaped Enter is not in
// a row: see isoEnter.
var isoRows = [][]string{
	ansiRows[0],
	{"Tab", "KeyQ", "KeyW", "KeyE", "KeyR", "KeyT", "KeyY", "KeyU", "KeyI", "KeyO", "KeyP", "BracketLeft", "BracketRight"},
	{"CapsLock", "KeyA", "KeyS", "KeyD", "KeyF", "KeyG", "KeyH", "KeyJ", "KeyK", "KeyL", "Semicolon", "Quote", "Backslash"},
	{"ShiftLeft", "IntlBackslash", "KeyZ", "KeyX", "KeyC", "KeyV", "KeyB", "KeyN", "KeyM", "Comma", "Period", "Slash", "ShiftRight"},
	ansiRows[4],
}

// appletRows lists the old applet's board. Its number row has an extra key
// after Equal, the backslash, before a 1-unit Backspace. The bottom row has a
// blank slot between Shift and Z, drawn as an unlabeled key (IntlBackslash)
// because the applet cannot type on it. Enter is a backward-L: see appletEnter.
var appletRows = [][]string{
	{"Backquote", "Digit1", "Digit2", "Digit3", "Digit4", "Digit5", "Digit6", "Digit7", "Digit8", "Digit9", "Digit0", "Minus", "Equal", "Backslash", "Backspace"},
	isoRows[1],
	{"CapsLock", "KeyA", "KeyS", "KeyD", "KeyF", "KeyG", "KeyH", "KeyJ", "KeyK", "KeyL", "Semicolon", "Quote"},
	isoRows[3],
	ansiRows[4],
}

// mods are the non-character keys, drawn with the modifier style.
var mods = map[string]bool{
	"Backspace": true, "Tab": true, "CapsLock": true, "Enter": true,
	"ShiftLeft": true, "ShiftRight": true, "Space": true,
	"ControlLeft": true, "AltLeft": true, "MetaLeft": true,
	"MetaRight": true, "AltRight": true, "ControlRight": true,
}

// boardDef describes a keyboard: its rows, its key widths (unlisted keys are 1
// wide), and any keys placed by hand.
type boardDef struct {
	rows   [][]string
	widths map[string]float64
	extra  func(kb *Keyboard) []Key
}

// isoEnter is the ISO Enter: 1.5 wide on the top row, 1.25 wide on the home
// row, 2 rows tall. It starts where the top row's last key ends.
func isoEnter(kb *Keyboard) []Key {
	tab, ok := kb.Key("BracketRight")
	if !ok {
		return nil
	}
	x := tab.X + tab.W // 13.5
	const w, wLow = 1.5, 1.25
	return []Key{{
		ID: "Enter", X: x, Y: 1, W: w, H: 2, Mod: true,
		Shape: [][2]float64{{x, 1}, {x + w, 1}, {x + w, 3}, {x + w - wLow, 3}, {x + w - wLow, 2}, {x, 2}},
	}}
}

// appletEnter is the applet image's Enter: a backward-L, narrower on the top
// row (starting where the bracket ends) than on the home row (starting where
// the apostrophe ends), with its right edge at the board's right edge.
func appletEnter(kb *Keyboard) []Key {
	br, ok1 := kb.Key("BracketRight")
	q, ok2 := kb.Key("Quote")
	if !ok1 || !ok2 {
		return nil
	}
	const right = 15
	top, low := br.X+br.W, q.X+q.W
	return []Key{{
		ID: "Enter", X: low, Y: 1, W: right - low, H: 2, Mod: true,
		Shape: [][2]float64{{top, 1}, {right, 1}, {right, 3}, {low, 3}, {low, 2}, {top, 2}},
	}}
}

var boards = map[string]boardDef{
	// 60% ANSI, 15 units wide.
	"ansi": {rows: ansiRows, widths: map[string]float64{
		"Backspace": 2, "Tab": 1.5, "Backslash": 1.5, "CapsLock": 1.75, "Enter": 2.25,
		"ShiftLeft": 2.25, "ShiftRight": 2.75, "Space": 6,
		"ControlLeft": 1.5, "AltLeft": 1.5, "MetaLeft": 1.5,
		"MetaRight": 1.5, "AltRight": 1.5, "ControlRight": 1.5,
	}},
	// 60% ISO, 15 units wide.
	"iso": {rows: isoRows, extra: isoEnter, widths: map[string]float64{
		"Backspace": 2, "Tab": 1.5, "CapsLock": 1.75,
		"ShiftLeft": 1.25, "ShiftRight": 2.75, "Space": 6,
		"ControlLeft": 1.5, "AltLeft": 1.5, "MetaLeft": 1.5,
		"MetaRight": 1.5, "AltRight": 1.5, "ControlRight": 1.5,
	}},
	// The old applet's board, 15 units wide, with its key widths in pixels over its 18 px key:
	// Tab 28, Caps Lock 34, left Shift 26, and a right Shift that fills the row.
	"applet": {rows: appletRows, extra: appletEnter, widths: map[string]float64{
		"Tab": 28.0 / 18, "CapsLock": 34.0 / 18, "ShiftLeft": 26.0 / 18, "ShiftRight": 46.0 / 18,
		"Space": 6, "ControlLeft": 1.5, "AltLeft": 1.5, "MetaLeft": 1.5,
		"MetaRight": 1.5, "AltRight": 1.5, "ControlRight": 1.5,
	}},
	// 5x14 ortholinear for programming: every character key on a uniform grid.
	"ortho": {rows: ansiRows, widths: map[string]float64{"Enter": 2, "ShiftRight": 3, "Space": 8}},
}

func build(name string) *Keyboard {
	def := boards[name]
	kb := &Keyboard{Name: name}
	for r, row := range def.rows {
		x := 0.0
		for _, id := range row {
			w := 1.0
			if v, ok := def.widths[id]; ok {
				w = v
			}
			kb.Keys = append(kb.Keys, Key{ID: id, X: x, Y: float64(r), W: w, H: 1, Mod: mods[id]})
			x += w
		}
	}
	if def.extra != nil {
		kb.Keys = append(kb.Keys, def.extra(kb)...)
	}
	for _, k := range kb.Keys {
		kb.Width = max(kb.Width, k.X+k.W)
		kb.Height = max(kb.Height, k.Y+k.H)
	}
	return kb
}

// Get returns a built-in keyboard by name: ansi, iso, applet, or ortho.
func Get(name string) (*Keyboard, error) {
	if _, ok := boards[name]; !ok {
		return nil, fmt.Errorf("keyboard %q not found (have: %v)", name, Names())
	}
	return build(name), nil
}

// IsKey reports whether id names a key on any of the built-in keyboards.
func IsKey(id string) bool {
	for _, def := range boards {
		for _, row := range def.rows {
			for _, k := range row {
				if k == id {
					return true
				}
			}
		}
		if def.extra != nil && id == "Enter" {
			return true
		}
	}
	return false
}

// Names returns the built-in keyboard names, sorted.
func Names() []string {
	var out []string
	for n := range boards {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
