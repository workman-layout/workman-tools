// Package settings holds the tester settings: the physical and text-handling
// choices that change what keytester measures. Two sets are built in:
// Default, keytester's own model, and Compat, which reproduces the old
// Keyboard Compare Applet.
package settings

import (
	"fmt"
	"strings"
)

// HitTarget is the point of a key cap that distances are measured between.
type HitTarget int

const (
	HitCenter  HitTarget = iota // the center of the cap
	HitTopLeft                  // the top-left corner of the cap, as the old applet did
)

// Keyboard is the physical board.
type Keyboard int

const (
	KeyboardANSI   Keyboard = iota // standard ANSI: backslash at the end of the top row
	KeyboardISO                    // standard ISO: backslash at the end of the home row
	KeyboardOrtho                  // 5x14 ortholinear grid: every key 1 unit, Enter 2 wide right after the quote key
	KeyboardApplet                 // the old applet's own board, not ISO: a backward-L Enter, and the backslash on an extra key at the end of the number row. Modeled as ANSI caps on its pixel stagger
)

// CurlyQuotes is how typographic quotes (U+2018, U+2019, U+201C, U+201D) are typed.
type CurlyQuotes int

const (
	CurlyStraight CurlyQuotes = iota // typed as the straight quotes ' and "
	CurlySkip                        // not on any key: skipped
)

// EmDash is how an em dash (U+2014) is typed.
type EmDash int

const (
	EmDashSkip    EmDash = iota // not on any key: skipped
	EmDashHyphens               // typed as two hyphens, "--"
)

// PairRates is the denominator of the pair-based rates (same finger, same
// hand, rolls, scissors, and lateral stretches).
type PairRates int

const (
	RatePerPair      PairRates = iota // adjacent keystroke pairs
	RatePerKeystroke                  // analyzed keystrokes, as the old applet did. A pair is lost at each word break, so rates come out lower
)

// Settings is one complete configuration of the tester.
type Settings struct {
	Name string

	// PitchMM is the distance between adjacent key origins, in millimeters.
	PitchMM float64
	// HitTarget is the point of each key that distances are measured between.
	HitTarget HitTarget
	// EnterOffset is the distance in key units from the semicolon's hit point
	// to Enter's hit point, along the home row.
	EnterOffset float64
	// Keyboard is the physical board. Key positions come from package keygeom.
	Keyboard Keyboard
	// CurlyQuotes is how typographic quotes are typed.
	CurlyQuotes CurlyQuotes
	// EmDash is how an em dash is typed.
	EmDash EmDash
	// PairRates is the denominator of the same-finger, same-hand, roll,
	// scissor, and lateral stretch rates.
	PairRates PairRates
	// RepeatsSameHand counts a repeated key (such as the tt in "attach") as a
	// same-hand pair. The old applet did not. Repeats are never same-finger,
	// rolls, scissors, or lateral stretches.
	RepeatsSameHand bool
	// PairsSpanSkipped lets a pair span a skipped character (one not on any
	// key, such as an em dash), so the letters on either side count as
	// adjacent. The old applet did. Otherwise a skipped character ends the run
	// like a space does.
	PairsSpanSkipped bool
	// Unwrap undoes hard line wrapping in the text before it is typed (see
	// package corpus). Otherwise every line break is an Enter keystroke, as in
	// the old applet.
	Unwrap bool
	// SFUIncludesSpaces divides the same-finger rate (and keystrokes per SFU)
	// by all keystrokes, spaces included, as Cyanophage's analyzer does.
	// Otherwise it divides like the other pair rates.
	SFUIncludesSpaces bool
}

// Default is keytester's own model: 3/4 inch pitch, distances between key
// centers on the ANSI board, Enter 2.625 units from the semicolon, B on
// the left index finger, ANSI, curly quotes typed as straight quotes, em
// dashes skipped, pair rates divided by pairs, and line wrapping undone.
func Default() Settings {
	return Settings{
		Name:        "default",
		PitchMM:     19.05,
		HitTarget:   HitCenter,
		EnterOffset: 2.625,
		Keyboard:    KeyboardANSI,
		CurlyQuotes: CurlyStraight,
		EmDash:      EmDashSkip,
		PairRates:   RatePerPair,

		RepeatsSameHand: true,
		Unwrap:          true,
	}
}

// Compat reproduces the old applet's model, to compare with the old Workman
// page's image: 18 mm pitch, distances between
// top-left corners on its own board (pixel stagger, backslash on the number
// row), Enter 2 units from the semicolon, and every non-ASCII character (curly quotes,
// em dashes) skipped. Pair rates divide by keystrokes, not pairs, and line breaks are kept as Enter.
func Compat() Settings {
	return Settings{
		Name:        "compat",
		PitchMM:     18,
		HitTarget:   HitTopLeft,
		EnterOffset: 2,
		Keyboard:    KeyboardApplet,
		CurlyQuotes: CurlySkip,
		EmDash:      EmDashSkip,
		PairRates:   RatePerKeystroke,

		PairsSpanSkipped: true,
	}
}

// WithSFUSpaces returns s with the same-finger rate counting spaces in its
// denominator (Cyanophage's convention).
func (s Settings) WithSFUSpaces() Settings {
	s.SFUIncludesSpaces = true
	return s
}

// WithKeyboard returns s on the named board (ansi, iso, applet, or ortho). On
// ortho, Enter is a 2-wide key right after the quote key, so EnterOffset is
// set to match the hit target. The other boards keep s's EnterOffset.
func (s Settings) WithKeyboard(name string) (Settings, error) {
	switch strings.ToLower(name) {
	case "ansi":
		s.Keyboard = KeyboardANSI
	case "iso":
		s.Keyboard = KeyboardISO
	case "applet":
		s.Keyboard = KeyboardApplet
	case "ortho":
		s.Keyboard = KeyboardOrtho
		s.EnterOffset = 2
		if s.HitTarget == HitCenter {
			s.EnterOffset = 2.5
		}
	default:
		return s, fmt.Errorf("unknown keyboard %q (want ansi, iso, applet, or ortho)", name)
	}
	return s, nil
}

var builtins = map[string]func() Settings{
	"default": Default,
	"compat":  Compat,
}

// Builtin returns a built-in settings set by name (case-insensitive).
func Builtin(name string) (Settings, error) {
	f, ok := builtins[strings.ToLower(name)]
	if !ok {
		return Settings{}, fmt.Errorf("unknown settings %q (built-ins: default, compat)", name)
	}
	return f(), nil
}

// Fold returns the characters typed for r: typographic quotes and em dashes
// are rewritten as the settings say. Every other rune is returned as is. A
// rune that is not on any key is later skipped by the simulation.
func (s Settings) Fold(r rune) []rune {
	a, b, n := s.FoldPair(r)
	if n == 2 {
		return []rune{a, b}
	}
	return []rune{a}
}

// FoldPair is Fold without allocating. It returns the folded characters a and
// b, and how many there are (1 or 2). When n is 1, b is zero.
func (s Settings) FoldPair(r rune) (a, b rune, n int) {
	switch r {
	case '\u2018', '\u2019':
		if s.CurlyQuotes == CurlyStraight {
			return '\'', 0, 1
		}
	case '\u201c', '\u201d':
		if s.CurlyQuotes == CurlyStraight {
			return '"', 0, 1
		}
	case '\u2014':
		if s.EmDash == EmDashHyphens {
			return '-', '-', 2
		}
	}
	return r, 0, 1
}
