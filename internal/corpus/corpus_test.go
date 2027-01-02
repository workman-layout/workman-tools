package corpus

import "testing"

func TestUnwrap(t *testing.T) {
	in := "one two\r\nthree  \nfour\n\nnext para\nends\n"
	want := "one two three four\n\nnext para ends\n"
	if got := Unwrap(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
