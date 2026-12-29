package main

import (
	"bytes"
	"testing"
)

func TestRunErrors(t *testing.T) {
	for _, args := range [][]string{
		{"-layout", "nope"},
		{"-bogus"},
	} {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != 2 {
			t.Errorf("%v: exit %d, want 2 (%s)", args, code, errb.String())
		}
	}
}
