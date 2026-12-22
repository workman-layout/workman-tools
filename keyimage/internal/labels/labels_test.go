package labels

import (
	"testing"

	"github.com/workman-layout/workman-tools/internal/charmap"
)

func TestAllParse(t *testing.T) {
	for _, n := range charmap.List() {
		if _, err := Get(n); err != nil {
			t.Error(err)
		}
	}
}

func TestSpotCheck(t *testing.T) {
	l, _ := Get("workman-p")
	if l.Keys["Equal"] != (Label{Base: "=", Shift: "+"}) || l.Keys["Digit1"] != (Label{Base: "!", Shift: "1"}) || l.Keys["Backquote"] != (Label{Base: "`", Shift: "~"}) || l.Keys["KeyD"].Base != "H" || len(l.Keys) != 47 {
		t.Errorf("%v %d", l.Keys, len(l.Keys))
	}
}
