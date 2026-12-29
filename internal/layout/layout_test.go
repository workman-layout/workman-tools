package layout

import (
	"testing"

	"github.com/workman-layout/workman-tools/internal/keymodel"
)

func mustBuiltin(t *testing.T, name string) *Layout {
	t.Helper()
	l, err := Builtin(name)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestBuiltinsLoad(t *testing.T) {
	for _, n := range BuiltinNames() {
		l := mustBuiltin(t, n)
		// 47 character keys, shifted and unshifted, plus space and newline.
		if len(l.Runes()) != 96 {
			t.Errorf("%s: %d distinct chars, want 96", n, len(l.Runes()))
		}
	}
}

func TestKeyFor(t *testing.T) {
	q := mustBuiltin(t, "qwerty")
	w := mustBuiltin(t, "workman")
	if id, _ := q.KeyFor('d'); id != "KeyD" {
		t.Errorf("qwerty d = %s", id)
	}
	if id, _ := w.KeyFor('d'); id != "KeyW" {
		t.Errorf("workman d = %s", id)
	}
	// Dvorak has every character, in different places.
	d := mustBuiltin(t, "dvorak")
	if id, ok := d.KeyFor('/'); !ok || id != "BracketLeft" {
		t.Errorf("dvorak / = %s, %v", id, ok)
	}
	if id, _ := d.KeyFor('-'); id != "Quote" {
		t.Errorf("dvorak - = %s", id)
	}
	for _, n := range BuiltinNames() {
		l := mustBuiltin(t, n)
		if id, _ := l.KeyFor(' '); id != "Space" {
			t.Errorf("%s space = %s", n, id)
		}
		if id, _ := l.KeyFor('\n'); id != "Enter" {
			t.Errorf("%s newline = %s", n, id)
		}
	}
}

func TestShiftedCharacters(t *testing.T) {
	for _, n := range BuiltinNames() {
		l := mustBuiltin(t, n)
		if id, _ := l.KeyFor('D'); id != mustKey(t, l, 'd') {
			t.Errorf("%s: D and d on different keys", n)
		}
		if id, _ := l.KeyFor('!'); id != "Digit1" {
			t.Errorf("%s: ! on %s", n, id)
		}
	}
	d := mustBuiltin(t, "dvorak")
	if id, _ := d.KeyFor('"'); id != "KeyQ" {
		t.Errorf(`dvorak " on %s, want KeyQ`, id)
	}
	if d.ShiftChar("KeyQ") != '"' {
		t.Errorf("dvorak shifted chars wrong")
	}
}

func mustKey(t *testing.T, l *Layout, r rune) string {
	t.Helper()
	id, ok := l.KeyFor(r)
	if !ok {
		t.Fatalf("no key for %q", r)
	}
	return id
}

func geomIDs() []string {
	var out []string
	for _, row := range keymodel.CharKeyIDs() {
		out = append(out, row...)
	}
	return out
}

func rows(a, b, c, d string) *[4][]rune {
	return &[4][]rune{[]rune(a), []rune(b), []rune(c), []rune(d)}
}

var (
	qwertyBase  = rows("`1234567890-=", `qwertyuiop[]\`, "asdfghjkl;'", "zxcvbnm,./")
	qwertyShift = rows("~!@#$%^&*()_+", `QWERTYUIOP{}|`, `ASDFGHJKL:"`, "ZXCVBNM<>?")
)

func TestNewShiftedRows(t *testing.T) {
	if _, err := New("q", qwertyBase, qwertyShift); err != nil {
		t.Fatal(err)
	}
	// Move shifted 1 to "?" and the shifted slash to "!": both are explicit.
	sh := rows("~?@#$%^&*()_+", `QWERTYUIOP{}|`, `ASDFGHJKL:"`, "ZXCVBNM<>!")
	c, err := New("c", qwertyBase, sh)
	if err != nil {
		t.Fatal(err)
	}
	if id, _ := c.KeyFor('?'); id != "Digit1" {
		t.Errorf("? on %s, want Digit1", id)
	}
	if id, _ := c.KeyFor('!'); id != "Slash" {
		t.Errorf("! on %s, want Slash", id)
	}
}

func TestNewErrors(t *testing.T) {
	cases := map[string]struct{ base, shift *[4][]rune }{
		"no shifted rows": {qwertyBase, nil},
		"short row":       {rows("`1234567890-=", `qwe`, "asdfghjkl;'", "zxcvbnm,./"), qwertyShift},
		"duplicate":       {rows("`1234567890-=", `qqertyuiop[]\`, "asdfghjkl;'", "zxcvbnm,./"), qwertyShift},
		"shifted short":   {qwertyBase, rows("~!", `QWERTYUIOP{}|`, `ASDFGHJKL:"`, "ZXCVBNM<>?")},
		"shifted dup":     {qwertyBase, rows("~!!#$%^&*()_+", `QWERTYUIOP{}|`, `ASDFGHJKL:"`, "ZXCVBNM<>?")},
		"space":           {rows("`1234567890-=", `qwertyuiop[]\`, "asdfghjkl;'", "zxcvbnm,. "), qwertyShift},
	}
	for name, c := range cases {
		if _, err := New(name, c.base, c.shift); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestUnknownBuiltin(t *testing.T) {
	if _, err := Builtin("nope"); err == nil {
		t.Error("expected error")
	}
}

func TestUppercaseLetters(t *testing.T) {
	base := rows("`1234567890-=", `QDRWBJFUP;[]\`, "ASHTGYNEOI'", "ZXMCVKL,./")
	shift := rows("~!@#$%^&*()_+", `QDRWBJFUP:{}|`, `ASHTGYNEOI"`, "ZXMCVKL<>?")
	l, err := New("up", base, shift)
	if err != nil {
		t.Fatal(err)
	}
	w := mustBuiltin(t, "workman")
	for _, id := range geomIDs() {
		if l.Char(id) != w.Char(id) {
			t.Errorf("%s = %q, want %q", id, l.Char(id), w.Char(id))
		}
	}
	if id, _ := l.KeyFor('d'); id != "KeyW" {
		t.Errorf("d = %s", id)
	}
	// An uppercase and lowercase of the same letter collide.
	bad := rows("`1234567890-=", `QqRWBJFUP;[]\`, "ASHTGYNEOI'", "ZXMCVKL,./")
	if _, err := New("bad", bad, shift); err == nil {
		t.Error("Q and q should collide")
	}
}

func TestNorman(t *testing.T) {
	l, err := Builtin("norman")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]rune{
		"KeyE": 'd', "KeyR": 'f', "KeyT": 'k', "KeyY": 'j', "KeyU": 'u', "KeyI": 'r', "KeyO": 'l', "KeyP": ';',
		"KeyD": 'e', "KeyF": 't', "KeyH": 'y', "KeyJ": 'n', "KeyK": 'i', "KeyL": 'o', "Semicolon": 'h',
		"KeyB": 'b', "KeyN": 'p',
	}
	for id, want := range cases {
		if got := l.Char(id); got != want {
			t.Errorf("%s = %q, want %q", id, got, want)
		}
	}
	if id, _ := l.KeyFor('H'); id != "Semicolon" {
		t.Errorf("H on %s", id)
	}
}

func TestWorkmanApplet(t *testing.T) {
	l, err := Builtin("workman-applet")
	if err != nil {
		t.Fatal(err)
	}
	want := map[rune]string{':': "Quote", '"': "Enter", '{': "KeyP", '}': "BracketLeft", '\'': "Quote", ';': "KeyP", '[': "BracketLeft", ']': "BracketRight", '\n': "Enter"}
	for c, id := range want {
		if got, _ := l.KeyFor(c); got != id {
			t.Errorf("%q on %q, want %q", c, got, id)
		}
	}
}
