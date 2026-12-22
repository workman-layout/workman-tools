package fingers

import "testing"

func TestHand(t *testing.T) {
	for f := Finger(0); f < Count; f++ {
		want := Left
		if f >= RightIndex {
			want = Right
		}
		if got := f.Hand(); got != want {
			t.Errorf("%v.Hand() = %v, want %v", f, got, want)
		}
	}
}

func TestString(t *testing.T) {
	if got := LeftPinky.String(); got != "LeftPinky" {
		t.Errorf("got %q", got)
	}
	if got := RightPinky.String(); got != "RightPinky" {
		t.Errorf("got %q", got)
	}
	if Count != int(RightPinky)+1 {
		t.Errorf("Count = %d, want %d", Count, int(RightPinky)+1)
	}
}
