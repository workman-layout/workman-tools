// Package keyboard defines the physical shape and position of keys.
package keyboard

import (
	"fmt"
	"sort"
)

// Key is a single key, in key-unit coordinates (1 unit = one standard key).
type Key struct {
	ID         string
	X, Y, W, H float64
	Mod        bool
}

// Keyboard is a set of positioned keys.
type Keyboard struct {
	Name          string
	Keys          []Key
	Width, Height float64 // in units
}

// rows lists the key IDs of every keyboard, top to bottom.
var rows = [][]string{
	{"Backquote", "Digit1", "Digit2", "Digit3", "Digit4", "Digit5", "Digit6", "Digit7", "Digit8", "Digit9", "Digit0", "Minus", "Equal", "Backspace"},
	{"Tab", "KeyQ", "KeyW", "KeyE", "KeyR", "KeyT", "KeyY", "KeyU", "KeyI", "KeyO", "KeyP", "BracketLeft", "BracketRight", "Backslash"},
	{"CapsLock", "KeyA", "KeyS", "KeyD", "KeyF", "KeyG", "KeyH", "KeyJ", "KeyK", "KeyL", "Semicolon", "Quote", "Enter"},
	{"ShiftLeft", "KeyZ", "KeyX", "KeyC", "KeyV", "KeyB", "KeyN", "KeyM", "Comma", "Period", "Slash", "ShiftRight"},
	{"ControlLeft", "AltLeft", "MetaLeft", "Space", "MetaRight", "AltRight", "ControlRight"},
}

// mods are the non-character keys, drawn with the modifier style.
var mods = map[string]bool{
	"Backspace": true, "Tab": true, "CapsLock": true, "Enter": true,
	"ShiftLeft": true, "ShiftRight": true, "Space": true,
	"ControlLeft": true, "AltLeft": true, "MetaLeft": true,
	"MetaRight": true, "AltRight": true, "ControlRight": true,
}

// widths gives each keyboard's key widths in units; unlisted keys are 1 wide.
var widths = map[string]map[string]float64{
	// 60% ANSI, 15 units wide.
	"ansi": {
		"Backspace": 2, "Tab": 1.5, "Backslash": 1.5, "CapsLock": 1.75, "Enter": 2.25,
		"ShiftLeft": 2.25, "ShiftRight": 2.75, "Space": 6,
		"ControlLeft": 1.5, "AltLeft": 1.5, "MetaLeft": 1.5,
		"MetaRight": 1.5, "AltRight": 1.5, "ControlRight": 1.5,
	},
	// 5x14 ortholinear for programming: every character key on a uniform grid.
	"ortho": {"Enter": 2, "ShiftRight": 3, "Space": 8},
}

func build(name string) *Keyboard {
	kb := &Keyboard{Name: name}
	for r, row := range rows {
		x := 0.0
		for _, id := range row {
			w := 1.0
			if v, ok := widths[name][id]; ok {
				w = v
			}
			key := Key{ID: id, X: x, Y: float64(r), W: w, H: 1, Mod: mods[id]}
			kb.Keys = append(kb.Keys, key)
			x += w
			kb.Width = max(kb.Width, x)
			kb.Height = max(kb.Height, key.Y+key.H)
		}
	}
	return kb
}

// Get returns a built-in keyboard by name.
func Get(name string) (*Keyboard, error) {
	if _, ok := widths[name]; !ok {
		return nil, fmt.Errorf("keyboard %q not found (have: %v)", name, List())
	}
	return build(name), nil
}

// IsKey reports whether id names a key on the built-in keyboards.
func IsKey(id string) bool {
	for _, row := range rows {
		for _, k := range row {
			if k == id {
				return true
			}
		}
	}
	return false
}

// List returns the built-in keyboard names.
func List() []string {
	var out []string
	for n := range widths {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
