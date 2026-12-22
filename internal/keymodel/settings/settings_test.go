package settings

import (
	"testing"
)

func TestBuiltin(t *testing.T) {
	for _, name := range []string{"default", "Compat"} {
		s, err := Builtin(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if s.PitchMM <= 0 {
			t.Errorf("%s: pitch %v", name, s.PitchMM)
		}
	}
	if _, err := Builtin("bogus"); err == nil {
		t.Error("unknown settings should fail")
	}
}

func TestCompatIsTheOldApplet(t *testing.T) {
	c := Compat()
	if c.PitchMM != 18 || c.HitTarget != HitTopLeft || c.EnterOffset != 2 ||
		c.Keyboard != KeyboardApplet || c.CurlyQuotes != CurlySkip || c.EmDash != EmDashSkip {
		t.Errorf("compat = %+v", c)
	}
	d := Default()
	if d.PitchMM != 19.05 || d.HitTarget != HitCenter || d.EnterOffset != 2.625 || d.Keyboard != KeyboardANSI {
		t.Errorf("default = %+v", d)
	}
}

func TestFold(t *testing.T) {
	d, c := Default(), Compat()
	cases := []struct {
		s    Settings
		in   rune
		want string
	}{
		{d, '\u2018', "'"}, {d, '\u2019', "'"}, {d, '\u201c', `"`}, {d, '\u201d', `"`},
		{c, '\u2019', "\u2019"}, {c, '\u201c', "\u201c"},
		{d, '\u2014', "\u2014"}, {c, '\u2014', "\u2014"},
		{func() Settings { s := d; s.EmDash = EmDashHyphens; return s }(), '\u2014', "--"},
		{d, 'a', "a"}, {d, '\'', "'"},
	}
	for _, tc := range cases {
		if got := string(tc.s.Fold(tc.in)); got != tc.want {
			t.Errorf("%s Fold(%q) = %q, want %q", tc.s.Name, tc.in, got, tc.want)
		}
	}
}
