package grades

import (
	"fmt"
	"strings"
	"testing"

	"github.com/workman-layout/workman-tools/internal/keymodel"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
)

// image is the grade picture re-typed by eye, row by row (letters and ; , . /).
const image = `
4   2 2 3 4   5 3 2 2 4
1.5 1 1 1 3   3 1 1 1 1.5
4   4 3 2 5   3 2 3 4 4
`

func TestMatchesImage(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(image), "\n")
	ids := [][]string{
		{"KeyQ", "KeyW", "KeyE", "KeyR", "KeyT", "KeyY", "KeyU", "KeyI", "KeyO", "KeyP"},
		{"KeyA", "KeyS", "KeyD", "KeyF", "KeyG", "KeyH", "KeyJ", "KeyK", "KeyL", "Semicolon"},
		{"KeyZ", "KeyX", "KeyC", "KeyV", "KeyB", "KeyN", "KeyM", "Comma", "Period", "Slash"},
	}
	for r, line := range lines {
		fields := strings.Fields(line)
		if len(fields) != 10 {
			t.Fatalf("row %d: %d fields", r, len(fields))
		}
		for c, f := range fields {
			var want float64
			fmt.Sscanf(f, "%g", &want)
			if got := Of(ids[r][c]); got != want {
				t.Errorf("%s = %v, want %v", ids[r][c], got, want)
			}
		}
	}
}

func TestEveryKeyGraded(t *testing.T) {
	for _, k := range keymodel.New(settings.Default()).Keys {
		g := Of(k.ID)
		if !Graded(k.ID) {
			if g != 0 {
				t.Errorf("%s ungraded but Of = %v", k.ID, g)
			}
			continue
		}
		if g < 1 || g > 5 {
			t.Errorf("%s grade %v out of range", k.ID, g)
		}
	}
	if Of("Quote") != 2 || Of("BracketLeft") != 4 || Of("BracketRight") != 4 {
		t.Error("estimated grades changed")
	}
	for _, id := range []string{"Backquote", "Digit1", "Digit0", "Equal", "Backslash"} {
		if Graded(id) {
			t.Errorf("%s should be ungraded", id)
		}
	}
	if Of("nope") != 0 {
		t.Error("unknown key should be 0")
	}
}

func TestSanity(t *testing.T) {
	b := keymodel.New(settings.Default())
	for _, k := range b.Keys {
		// Home keys are the easiest; the page grades them 1 or 1.5.
		if k.Home && Of(k.ID) > 1.5 {
			t.Errorf("home key %s graded %v", k.ID, Of(k.ID))
		}
	}
	// The hardest keys are the diagonal-stretch keys Y and B.
	if Of("KeyY") != 5 || Of("KeyB") != 5 {
		t.Error("Y and B should be 5")
	}
	// The grid is left/right symmetric on the home row except for the pinky 1.5s.
	if Of("KeyA") != Of("Semicolon") {
		t.Error("pinky home keys should match")
	}
}
