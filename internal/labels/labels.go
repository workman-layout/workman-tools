// Package labels defines which labels appear on which keys when drawing.
// The key labels themselves live in package charmap.
package labels

import "github.com/workman-layout/workman-tools/internal/charmap"

// Label is the text on a key. Shift is empty for single-label keys.
type Label = charmap.Label

// Layout is a fully resolved layout, plus the symbols for the modifier keys.
type Layout struct {
	Name    string
	Symbols map[string]string
	Keys    map[string]Label
}

var symbols = map[string]string{
	"Backspace":    "⌫",
	"Tab":          "⇥",
	"CapsLock":     "⇪",
	"Enter":        "↵",
	"ShiftLeft":    "⇧",
	"ShiftRight":   "⇧",
	"ControlLeft":  "ctrl",
	"ControlRight": "ctrl",
	"AltLeft":      "opt",
	"AltRight":     "opt",
	"MetaLeft":     "cmd",
	"MetaRight":    "cmd",
}

var textSymbols = map[string]string{
	"Backspace":    "delete",
	"Tab":          "tab",
	"CapsLock":     "caps",
	"Enter":        "return",
	"ShiftLeft":    "shift",
	"ShiftRight":   "shift",
	"ControlLeft":  "ctrl",
	"ControlRight": "ctrl",
	"AltLeft":      "opt",
	"AltRight":     "opt",
	"MetaLeft":     "cmd",
	"MetaRight":    "cmd",
}

var longModifiers = map[string]string{
	"ControlLeft":  "control",
	"ControlRight": "control",
	"AltLeft":      "option",
	"AltRight":     "option",
	"MetaLeft":     "command",
	"MetaRight":    "command",
}

// UseLongModifiers spells out the ctrl/opt/cmd labels, for keyboards with
// enough room on the modifier keys.
func (l *Layout) UseLongModifiers() {
	for k, v := range longModifiers {
		l.Symbols[k] = v
	}
}

// UseTextSymbols replaces the modifier glyphs with lowercase words.
func (l *Layout) UseTextSymbols() {
	for k, v := range textSymbols {
		l.Symbols[k] = v
	}
}

// Get returns a built-in layout by name.
func Get(name string) (*Layout, error) {
	kl, err := charmap.Get(name)
	if err != nil {
		return nil, err
	}
	l := &Layout{Name: kl.Name, Symbols: map[string]string{}, Keys: kl.Keys}
	for k, v := range symbols {
		l.Symbols[k] = v
	}
	return l, nil
}
