package layout

import (
	"fmt"
	"strings"

	"github.com/workman-layout/workman-tools/internal/charmap"
	"github.com/workman-layout/workman-tools/internal/keymodel"
)

// Builtin returns a built-in layout by name (case-insensitive). The layouts are
// defined in package charmap, shared with keyimage.
func Builtin(name string) (*Layout, error) {
	kl, err := charmap.Get(name)
	if err != nil {
		return nil, fmt.Errorf("unknown layout %q (built-ins: %s; quirks: %s)", name, strings.Join(BuiltinNames(), ", "), strings.Join(charmap.ListQuirks(), ", "))
	}
	var base, shifted [4][]rune
	for r, ids := range keymodel.CharKeyIDs() {
		for _, id := range ids {
			lab, ok := kl.Keys[id]
			if !ok {
				return nil, fmt.Errorf("layout %q has no key %s", name, id)
			}
			b := []rune(lab.Base)
			sh := []rune(lab.Shift)
			if len(b) != 1 || len(sh) > 1 {
				return nil, fmt.Errorf("layout %q: key %s needs single-character labels", name, id)
			}
			if len(sh) == 0 { // letters: the shifted character is the uppercase
				sh = []rune(strings.ToUpper(lab.Base))
			}
			base[r] = append(base[r], b[0])
			shifted[r] = append(shifted[r], sh[0])
		}
	}
	l, err := New(strings.ToLower(name), &base, &shifted)
	if err != nil {
		return nil, err
	}
	for ch, id := range kl.Typed {
		l.Override(ch, id)
	}
	return l, nil
}

// BuiltinNames lists the built-in layout names, sorted.
func BuiltinNames() []string { return charmap.List() }
