package layout

import "testing"

func TestAllParse(t *testing.T) {
	for _, n := range List() {
		if _, err := Get(n); err != nil {
			t.Error(err)
		}
	}
}

func TestSpotCheck(t *testing.T) {
	l, _ := Get("workman-p")
	if l.Keys["Equal"] != (Label{"=", "+"}) || l.Keys["Digit1"] != (Label{"!", "1"}) || l.Keys["Backquote"] != (Label{"`", "~"}) || l.Keys["KeyD"].Base != "H" || len(l.Keys) != 47 {
		t.Errorf("%v %d", l.Keys, len(l.Keys))
	}
}
