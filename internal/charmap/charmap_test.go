package charmap

import "testing"

func TestAllResolve(t *testing.T) {
	for _, n := range List() {
		l, err := Get(n)
		if err != nil {
			t.Error(err)
			continue
		}
		if len(l.Keys) != 47 {
			t.Errorf("%s: %d keys, want 47", n, len(l.Keys))
		}
	}
}

func TestCaseInsensitiveAndUnknown(t *testing.T) {
	if _, err := Get("Workman"); err != nil {
		t.Error(err)
	}
	if _, err := Get("bogus"); err == nil {
		t.Error("unknown layout should fail")
	}
}

func TestNorman(t *testing.T) {
	l, _ := Get("norman")
	want := map[string]string{"KeyE": "D", "KeyR": "F", "KeyT": "K", "KeyY": "J", "KeyU": "U", "KeyI": "R", "KeyO": "L",
		"KeyD": "E", "KeyF": "T", "KeyH": "Y", "KeyJ": "N", "KeyK": "I", "KeyL": "O", "Semicolon": "H", "KeyN": "P"}
	for id, w := range want {
		if l.Keys[id].Base != w {
			t.Errorf("%s = %q, want %q", id, l.Keys[id].Base, w)
		}
	}
	if l.Keys["KeyP"] != (Label{";", ":"}) {
		t.Errorf("KeyP = %v", l.Keys["KeyP"])
	}
}
