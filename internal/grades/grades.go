// Package grades holds the per-key strain grades: 1 is the easiest key to
// press and 5 the most strenuous. The actual limits among graded keys are 1
// (S D F J K L) and 5 (B, Y). The letter keys and ; , . / are transcribed
// from the standard (staggered) keyboard grade illustration. The illustration
// does not cover the other keys, so ' [ ] are estimates (see Extra). Every other key is ungraded.
package grades

// Rows lists the grades of the 30 illustrated keys by physical position, top
// letter row first, left to right. Each row has ten keys: five for the left
// hand, then five for the right.
var Rows = [3][10]float64{
	{4, 2, 2, 3, 4, 5, 3, 2, 2, 4},     // Q W E R T | Y U I O P
	{1.5, 1, 1, 1, 3, 3, 1, 1, 1, 1.5}, // A S D F G | H J K L ;
	{4, 4, 3, 2, 5, 3, 2, 3, 4, 4},     // Z X C V B | N M , . /
}

// Extra holds estimated grades for the keys the illustration does not cover:
// the apostrophe and the square brackets. The remaining keys are ungraded (see
// Of).
var Extra = map[string]float64{
	"Quote": 2, "BracketLeft": 4, "BracketRight": 4,
}

// letterIDs lists the physical key IDs of Rows, in the same order.
var letterIDs = [3][10]string{
	{"KeyQ", "KeyW", "KeyE", "KeyR", "KeyT", "KeyY", "KeyU", "KeyI", "KeyO", "KeyP"},
	{"KeyA", "KeyS", "KeyD", "KeyF", "KeyG", "KeyH", "KeyJ", "KeyK", "KeyL", "Semicolon"},
	{"KeyZ", "KeyX", "KeyC", "KeyV", "KeyB", "KeyN", "KeyM", "Comma", "Period", "Slash"},
}

// byID holds the grade of every graded key. Keys not listed (the number row,
// and Backslash) are ungraded: they are left out of strain because
// reaching the number row takes the hands off the home position, and
// backslash is too far out to grade.
var byID = func() map[string]float64 {
	m := map[string]float64{}
	for r, ids := range letterIDs {
		for c, id := range ids {
			m[id] = Rows[r][c]
		}
	}
	for id, g := range Extra {
		m[id] = g
	}
	return m
}()

// Of returns the grade of the physical key with the given ID, or 0 if the key
// is ungraded (number row, Backslash) or unknown.
func Of(id string) float64 { return byID[id] }

// Graded reports whether the key counts toward strain.
func Graded(id string) bool { _, ok := byID[id]; return ok }
