// Package layout describes a keyboard layout: which character sits on each of
// the physical keys.
package layout

import (
	"fmt"

	"github.com/workman-layout/workman-tools/internal/keymodel"
)

// Layout maps the physical character keys to characters. Each key has an
// unshifted and a shifted character. Space and Enter are fixed on every layout.
type Layout struct {
	Name  string
	chars map[string]rune // physical key ID -> unshifted character
	shift map[string]rune // physical key ID -> shifted character
	keyOf map[rune]string // character (unshifted or shifted) -> physical key ID
}

// New builds a layout from four rows of unshifted characters and four rows of
// shifted characters: the number row (13 keys, ` to =), the top row (13, Q to
// \), the home row (11, A to '), and the bottom row (10, Z to /). A key whose
// shifted character equals its unshifted one has no distinct shifted
// character. Uppercase letters in the unshifted rows are stored as lowercase.
func New(name string, base, shifted *[4][]rune) (*Layout, error) {
	if base == nil || shifted == nil {
		return nil, fmt.Errorf("layout %q: unshifted and shifted rows are both required", name)
	}
	ids := keymodel.CharKeyIDs()
	l := &Layout{Name: name, chars: map[string]rune{}, shift: map[string]rune{}, keyOf: map[rune]string{}}
	check := func(rows *[4][]rune, what string) error {
		for r := range ids {
			if len(rows[r]) != len(ids[r]) {
				return fmt.Errorf("layout %q: %s row %d has %d keys, want %d", name, what, r+1, len(rows[r]), len(ids[r]))
			}
		}
		return nil
	}
	if err := check(base, "unshifted"); err != nil {
		return nil, err
	}
	if err := check(shifted, "shifted"); err != nil {
		return nil, err
	}
	add := func(ch rune, id string) error {
		if ch == ' ' || ch == '\n' {
			return fmt.Errorf("layout %q: space and enter cannot be remapped", name)
		}
		if prev, dup := l.keyOf[ch]; dup {
			return fmt.Errorf("layout %q: %q is on both %s and %s", name, ch, prev, id)
		}
		l.keyOf[ch] = id
		return nil
	}
	for r := range ids {
		for c, id := range ids[r] {
			ch := base[r][c]
			if ch >= 'A' && ch <= 'Z' {
				ch += 'a' - 'A' // letters may be written in uppercase
			}
			sh := shifted[r][c]
			if err := add(ch, id); err != nil {
				return nil, err
			}
			l.chars[id], l.shift[id] = ch, sh
			if sh != ch {
				if err := add(sh, id); err != nil {
					return nil, err
				}
			}
		}
	}
	l.chars[keymodel.SpaceID], l.shift[keymodel.SpaceID], l.keyOf[' '] = ' ', ' ', keymodel.SpaceID
	l.chars[keymodel.EnterID], l.shift[keymodel.EnterID], l.keyOf['\n'] = '\n', '\n', keymodel.EnterID
	return l, nil
}

// Char returns the unshifted character on the physical key.
func (l *Layout) Char(keyID string) rune { return l.chars[keyID] }

// ShiftChar returns the shifted character on the physical key.
func (l *Layout) ShiftChar(keyID string) rune { return l.shift[keyID] }

// KeyFor returns the physical key ID that types ch, shifted or not, if the
// layout has ch on a key. Space and Enter are typed by ' ' and '\n'. Shift is
// not reported.
func (l *Layout) KeyFor(ch rune) (string, bool) {
	id, ok := l.keyOf[ch]
	return id, ok
}

// Override makes the physical key keyID type ch, taking it from the key that
// had it. Enter is allowed. It reproduces keymaps that are wrong on purpose.
// Char and ShiftChar are not changed, so labels still show the nominal keymap.
func (l *Layout) Override(ch rune, keyID string) { l.keyOf[ch] = keyID }

// Runes returns the set of characters the layout can type, shifted and
// unshifted, including space and newline.
func (l *Layout) Runes() map[rune]bool {
	m := make(map[rune]bool, len(l.keyOf))
	for r := range l.keyOf {
		m[r] = true
	}
	return m
}
