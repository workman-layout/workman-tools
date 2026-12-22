// Package layout defines which labels appear on which keys.
package layout

import (
	"fmt"
	"sort"
)

// Label is the text on a key. Shift is empty for single-label keys.
type Label struct{ Base, Shift string }

// Layout is a fully resolved layout.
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

// definition describes a layout. If Extends names another layout, that layout
// is resolved first and Keys overrides individual keys on top of it.
type definition struct {
	Name    string
	Extends string
	Keys    map[string]Label
}

// Built-in layouts.
var layouts = map[string]definition{
	"qwerty": {
		Name: "QWERTY",
		Keys: map[string]Label{
			"Backquote": {"`", "~"},
			"Digit1":    {"1", "!"},
			"Digit2":    {"2", "@"},
			"Digit3":    {"3", "#"},
			"Digit4":    {"4", "$"},
			"Digit5":    {"5", "%"},
			"Digit6":    {"6", "^"},
			"Digit7":    {"7", "&"},
			"Digit8":    {"8", "*"},
			"Digit9":    {"9", "("},
			"Digit0":    {"0", ")"},
			"Minus":     {"-", "_"},
			"Equal":     {"=", "+"},

			"KeyQ":         {"Q", ""},
			"KeyW":         {"W", ""},
			"KeyE":         {"E", ""},
			"KeyR":         {"R", ""},
			"KeyT":         {"T", ""},
			"KeyY":         {"Y", ""},
			"KeyU":         {"U", ""},
			"KeyI":         {"I", ""},
			"KeyO":         {"O", ""},
			"KeyP":         {"P", ""},
			"BracketLeft":  {"[", "{"},
			"BracketRight": {"]", "}"},
			"Backslash":    {"\\", "|"},

			"KeyA":      {"A", ""},
			"KeyS":      {"S", ""},
			"KeyD":      {"D", ""},
			"KeyF":      {"F", ""},
			"KeyG":      {"G", ""},
			"KeyH":      {"H", ""},
			"KeyJ":      {"J", ""},
			"KeyK":      {"K", ""},
			"KeyL":      {"L", ""},
			"Semicolon": {";", ":"},
			"Quote":     {"'", "\""},

			"KeyZ":   {"Z", ""},
			"KeyX":   {"X", ""},
			"KeyC":   {"C", ""},
			"KeyV":   {"V", ""},
			"KeyB":   {"B", ""},
			"KeyN":   {"N", ""},
			"KeyM":   {"M", ""},
			"Comma":  {",", "<"},
			"Period": {".", ">"},
			"Slash":  {"/", "?"},
		},
	},
	"colemak": {
		Name:    "Colemak",
		Extends: "qwerty",
		Keys: map[string]Label{
			"KeyD":      {"S", ""},
			"KeyE":      {"F", ""},
			"KeyF":      {"T", ""},
			"KeyG":      {"D", ""},
			"KeyI":      {"U", ""},
			"KeyJ":      {"N", ""},
			"KeyK":      {"E", ""},
			"KeyL":      {"I", ""},
			"KeyN":      {"K", ""},
			"KeyO":      {"Y", ""},
			"KeyP":      {";", ":"},
			"KeyR":      {"P", ""},
			"KeyS":      {"R", ""},
			"KeyT":      {"G", ""},
			"KeyU":      {"L", ""},
			"KeyY":      {"J", ""},
			"Semicolon": {"O", ""},
		},
	},
	"workman": {
		Name:    "Workman",
		Extends: "qwerty",
		Keys: map[string]Label{
			"KeyB":      {"V", ""},
			"KeyC":      {"M", ""},
			"KeyD":      {"H", ""},
			"KeyE":      {"R", ""},
			"KeyF":      {"T", ""},
			"KeyH":      {"Y", ""},
			"KeyI":      {"U", ""},
			"KeyJ":      {"N", ""},
			"KeyK":      {"E", ""},
			"KeyL":      {"O", ""},
			"KeyM":      {"L", ""},
			"KeyN":      {"K", ""},
			"KeyO":      {"P", ""},
			"KeyP":      {";", ":"},
			"KeyR":      {"W", ""},
			"KeyT":      {"B", ""},
			"KeyU":      {"F", ""},
			"KeyV":      {"C", ""},
			"KeyW":      {"D", ""},
			"KeyY":      {"J", ""},
			"Semicolon": {"I", ""},
		},
	},
	"workman-p": {
		Name:    "Workman-P",
		Extends: "workman",
		Keys: map[string]Label{
			"Digit0": {")", "0"},
			"Digit1": {"!", "1"},
			"Digit2": {"@", "2"},
			"Digit3": {"#", "3"},
			"Digit4": {"$", "4"},
			"Digit5": {"%", "5"},
			"Digit6": {"^", "6"},
			"Digit7": {"&", "7"},
			"Digit8": {"*", "8"},
			"Digit9": {"(", "9"},
		},
	},
	"dvorak": {
		Name:    "Dvorak",
		Extends: "qwerty",
		Keys: map[string]Label{
			"BracketLeft":  {"/", "?"},
			"BracketRight": {"=", "+"},
			"Comma":        {"W", ""},
			"Equal":        {"]", "}"},
			"KeyB":         {"X", ""},
			"KeyC":         {"J", ""},
			"KeyD":         {"E", ""},
			"KeyE":         {".", ">"},
			"KeyF":         {"U", ""},
			"KeyG":         {"I", ""},
			"KeyH":         {"D", ""},
			"KeyI":         {"C", ""},
			"KeyJ":         {"H", ""},
			"KeyK":         {"T", ""},
			"KeyL":         {"N", ""},
			"KeyN":         {"B", ""},
			"KeyO":         {"R", ""},
			"KeyP":         {"L", ""},
			"KeyQ":         {"'", "\""},
			"KeyR":         {"P", ""},
			"KeyS":         {"O", ""},
			"KeyT":         {"Y", ""},
			"KeyU":         {"G", ""},
			"KeyV":         {"K", ""},
			"KeyW":         {",", "<"},
			"KeyX":         {"Q", ""},
			"KeyY":         {"F", ""},
			"KeyZ":         {";", ":"},
			"Minus":        {"[", "{"},
			"Period":       {"V", ""},
			"Quote":        {"-", "_"},
			"Semicolon":    {"S", ""},
			"Slash":        {"Z", ""},
		},
	},
}

// resolve flattens a definition and its Extends chain into keys.
func resolve(name string, seen map[string]bool) (string, map[string]Label, error) {
	def, ok := layouts[name]
	if !ok {
		return "", nil, fmt.Errorf("layout %q not found (have: %v)", name, List())
	}
	if seen[name] {
		return "", nil, fmt.Errorf("layout %q extends itself", name)
	}
	seen[name] = true
	keys := map[string]Label{}
	if def.Extends != "" {
		_, base, err := resolve(def.Extends, seen)
		if err != nil {
			return "", nil, err
		}
		for k, v := range base {
			keys[k] = v
		}
	}
	for k, v := range def.Keys {
		keys[k] = v
	}
	return def.Name, keys, nil
}

// Get returns a built-in layout by name.
func Get(name string) (*Layout, error) {
	n, keys, err := resolve(name, map[string]bool{})
	if err != nil {
		return nil, err
	}
	l := &Layout{Name: n, Symbols: map[string]string{}, Keys: keys}
	for k, v := range symbols {
		l.Symbols[k] = v
	}
	return l, nil
}

// List returns the built-in layout names.
func List() []string {
	var out []string
	for n := range layouts {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
