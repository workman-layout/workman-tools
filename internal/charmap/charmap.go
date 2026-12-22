package charmap

import (
	"fmt"
	"sort"
	"strings"
)

// Label is the text on a key: the character typed unshifted and shifted. Shift
// is empty when the shifted character is just the uppercase of Base (letters).
// Letters are written in uppercase in Base.
type Label struct{ Base, Shift string }

// Layout is a fully resolved layout.
type Layout struct {
	Name string
	Keys map[string]Label
	// Typed moves characters onto keys other than the one that shows them: it
	// maps a character to the ID of the key that really types it (Enter is
	// allowed). It reproduces keymaps that are wrong on purpose, such as the
	// old applet's Workman. Nil for ordinary layouts.
	Typed map[rune]string
}

// definition describes a layout. If Extends names another layout, that layout
// is resolved first and Keys overrides individual keys on top of it.
type definition struct {
	Name    string
	Extends string
	Keys    map[string]Label
	// Typed overrides which key types a character (see Layout.Typed). It is
	// merged over the parent's overrides.
	Typed map[rune]string
	// Quirk marks a layout that reproduces a known bug. Quirk layouts are
	// reachable by name but left out of List.
	Quirk bool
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
	"norman": {
		Name:    "Norman",
		Extends: "qwerty",
		Keys: map[string]Label{
			"KeyD":      {"E", ""},
			"KeyE":      {"D", ""},
			"KeyF":      {"T", ""},
			"KeyH":      {"Y", ""},
			"KeyI":      {"R", ""},
			"KeyJ":      {"N", ""},
			"KeyK":      {"I", ""},
			"KeyL":      {"O", ""},
			"KeyN":      {"P", ""},
			"KeyO":      {"L", ""},
			"KeyP":      {";", ":"},
			"KeyR":      {"F", ""},
			"KeyT":      {"K", ""},
			"KeyY":      {"J", ""},
			"Semicolon": {"H", ""},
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
	// workman-applet is Workman as the old applet's keymap strings typed it:
	// the shifted home row was one character long, which left ":" on the
	// apostrophe key and put '"' on Enter, and the shifted top row was one
	// short, which moved "{" and "}" one key left.
	"workman-applet": {
		Name:    "Workman (old applet)",
		Extends: "workman",
		Quirk:   true,
		Typed: map[rune]string{
			':': "Quote",
			'"': "Enter",
			'{': "KeyP",
			'}': "BracketLeft",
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

// resolve flattens a definition and its Extends chain into keys and typed
// overrides.
func resolve(name string, seen map[string]bool) (string, map[string]Label, map[rune]string, error) {
	def, ok := layouts[name]
	if !ok {
		return "", nil, nil, fmt.Errorf("layout %q not found (have: %v)", name, List())
	}
	if seen[name] {
		return "", nil, nil, fmt.Errorf("layout %q extends itself", name)
	}
	seen[name] = true
	keys := map[string]Label{}
	var typed map[rune]string
	if def.Extends != "" {
		_, base, bt, err := resolve(def.Extends, seen)
		if err != nil {
			return "", nil, nil, err
		}
		for k, v := range base {
			keys[k] = v
		}
		typed = bt
	}
	for k, v := range def.Keys {
		keys[k] = v
	}
	for c, id := range def.Typed {
		if typed == nil {
			typed = map[rune]string{}
		}
		typed[c] = id
	}
	return def.Name, keys, typed, nil
}

// Get returns a built-in layout by name (case-insensitive).
func Get(name string) (*Layout, error) {
	n, keys, typed, err := resolve(strings.ToLower(name), map[string]bool{})
	if err != nil {
		return nil, err
	}
	return &Layout{Name: n, Keys: keys, Typed: typed}, nil
}

// List returns the built-in layout names, without the quirk layouts.
func List() []string { return names(false) }

// ListQuirks returns the names of the layouts that reproduce known bugs. Get
// accepts them like any other layout.
func ListQuirks() []string { return names(true) }

func names(quirk bool) []string {
	var out []string
	for n, d := range layouts {
		if d.Quirk == quirk {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}
