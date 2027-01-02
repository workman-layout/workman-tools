package keymodel

import (
	"math"

	"github.com/workman-layout/workman-tools/internal/keygeom"
	"github.com/workman-layout/workman-tools/internal/keymodel/fingers"
	"github.com/workman-layout/workman-tools/internal/keymodel/settings"
)

// Row indexes, top to bottom.
const (
	RowNumber = iota // ` 1 2 3 4 5 6 7 8 9 0 - =
	RowTop           // Q W E ... P [ ] \
	RowHome          // A S D ... ;  '
	RowBottom        // Z X C ... . /
	RowCount
)

// Key is one physical key on the board. X and Y are in key units, measured at
// the hit point (the key center or its top-left corner, per the settings)
// relative to the left edge of the backquote key.
type Key struct {
	ID     string // physical key ID, for example "KeyQ" or "Semicolon"
	Idx    int    // position in Board.Keys, for dense per-key tables
	Row    int    // RowNumber .. RowBottom
	X, Y   float64
	Finger fingers.Finger
	Home   bool // true for the eight home keys
	Middle bool // true for the middle columns (T G B Y H N, plus 5 and 6)
}

// Hand returns the hand that types the key.
func (k Key) Hand() fingers.Hand { return k.Finger.Hand() }

// MiddleColumn reports whether the key is in one of the two middle columns
// (T G B on the left, Y H N on the right, plus 5 and 6 on the number row).
func (k Key) MiddleColumn() bool { return k.Middle }

// Column is the key's physical column from 1 to 10, left to right: 1 to 5 on
// the left hand (pinky, ring, middle, index, and the inner index column T G B)
// and 6 to 10 on the right (inner index Y H N, index, middle, ring, and pinky).
// Keys beyond the pinky keys belong to the pinky column.
func (k Key) Column() int {
	switch k.Finger {
	case fingers.LeftPinky:
		return 1
	case fingers.LeftRing:
		return 2
	case fingers.LeftMiddle:
		return 3
	case fingers.LeftIndex:
		if k.Middle {
			return 5
		}
		return 4
	case fingers.RightIndex:
		if k.Middle {
			return 6
		}
		return 7
	case fingers.RightMiddle:
		return 8
	case fingers.RightRing:
		return 9
	}
	return 10
}

// SpaceID and EnterID are the physical key IDs of Space and Enter.
const (
	SpaceID = "Space"
	EnterID = "Enter"
)

// Key IDs of the character keys by row, in layout order. These do not depend
// on where a board puts a key: with an ISO board the backslash is physically on
// the home row but a layout still lists it with the top row.
var charKeyIDs = [4][]string{
	{"Backquote", "Digit1", "Digit2", "Digit3", "Digit4", "Digit5", "Digit6", "Digit7", "Digit8", "Digit9", "Digit0", "Minus", "Equal"},
	{"KeyQ", "KeyW", "KeyE", "KeyR", "KeyT", "KeyY", "KeyU", "KeyI", "KeyO", "KeyP", "BracketLeft", "BracketRight", "Backslash"},
	{"KeyA", "KeyS", "KeyD", "KeyF", "KeyG", "KeyH", "KeyJ", "KeyK", "KeyL", "Semicolon", "Quote"},
	{"KeyZ", "KeyX", "KeyC", "KeyV", "KeyB", "KeyN", "KeyM", "Comma", "Period", "Slash"},
}

const (
	lp, lr, lm, li = fingers.LeftPinky, fingers.LeftRing, fingers.LeftMiddle, fingers.LeftIndex
	ri, rm, rr, rp = fingers.RightIndex, fingers.RightMiddle, fingers.RightRing, fingers.RightPinky
)

// fingerOf is the finger of each character key, in the order of charKeyIDs.
// B is on the left index, as in standard touch typing.
var fingerOf = [4][]fingers.Finger{
	{lp, lp, lr, lm, li, li, ri, ri, rm, rr, rp, rp, rp},
	{lp, lr, lm, li, li, ri, ri, rm, rr, rp, rp, rp, rp},
	{lp, lr, lm, li, li, ri, ri, rm, rr, rp, rp},
	{lp, lr, lm, li, li, ri, ri, rm, rr, rp},
}

var middleIDs = map[string]bool{
	"KeyT": true, "KeyG": true, "KeyB": true, "KeyY": true, "KeyH": true, "KeyN": true,
	"Digit5": true, "Digit6": true,
}

var homeIDs = map[string]bool{
	"KeyA": true, "KeyS": true, "KeyD": true, "KeyF": true,
	"KeyJ": true, "KeyK": true, "KeyL": true, "Semicolon": true,
}

// CharKeyIDs lists the keys that hold a remappable character, in layout order:
// number row, top row, home row, bottom row. Enter is not included.
func CharKeyIDs() [4][]string {
	var out [4][]string
	for r := range charKeyIDs {
		out[r] = append(out[r], charKeyIDs[r]...)
	}
	return out
}

// Board is the set of analyzed keys: the character keys plus Enter.
type Board struct {
	Settings settings.Settings
	Keys     []Key
	byID     map[string]int
	homes    [fingers.Count]int // index into Keys of each finger's home key
	homeM    []float64          // by Key.Idx: meters from the key to its finger's home key
}

// New builds the staggered main block for the settings: number, top, home, and
// bottom rows, plus Enter on the home row. Key positions come from the shared
// board in package keygeom. Enter is a right-pinky key but not a home key.
func New(s settings.Settings) *Board {
	name := map[settings.Keyboard]string{
		settings.KeyboardANSI: "ansi", settings.KeyboardISO: "iso", settings.KeyboardApplet: "applet",
		settings.KeyboardOrtho: "ortho",
	}[s.Keyboard]
	phys, err := keygeom.Get(name)
	if err != nil {
		panic(err) // the names above are built in
	}
	b := &Board{Settings: s, byID: map[string]int{}}
	add := func(id string, row int, left, width float64, f fingers.Finger) {
		x := left
		if s.HitTarget == settings.HitCenter {
			x += width / 2
		}
		b.byID[id] = len(b.Keys)
		b.Keys = append(b.Keys, Key{
			ID: id, Idx: len(b.Keys), Row: row, X: x, Y: float64(row), Finger: f,
			Home: homeIDs[id], Middle: middleIDs[id],
		})
	}
	for r := range charKeyIDs {
		for i, id := range charKeyIDs[r] {
			k, ok := phys.Key(id)
			if !ok {
				panic("keymodel: keygeom keyboard " + name + " has no key " + id)
			}
			add(id, int(k.Y), k.X, k.W, fingerOf[r][i])
		}
	}
	// Enter sits EnterOffset units after the semicolon's hit point. Its cap
	// is not needed: the offset is measured between hit points.
	semi, _ := b.Key("Semicolon")
	b.byID[EnterID] = len(b.Keys)
	b.Keys = append(b.Keys, Key{ID: EnterID, Idx: len(b.Keys), Row: RowHome, X: semi.X + s.EnterOffset, Y: float64(RowHome), Finger: rp})
	for i, k := range b.Keys {
		if k.Home {
			b.homes[k.Finger] = i
		}
	}
	b.homeM = make([]float64, len(b.Keys))
	for i, k := range b.Keys {
		b.homeM[i] = b.Meters(Distance(b.Keys[b.homes[k.Finger]], k))
	}
	return b
}

// Key returns the key with the given ID.
func (b *Board) Key(id string) (Key, bool) {
	i, ok := b.byID[id]
	if !ok {
		return Key{}, false
	}
	return b.Keys[i], true
}

// Home returns the home key of the finger.
func (b *Board) Home(f fingers.Finger) Key { return b.Keys[b.homes[f]] }

// Distance returns the Euclidean distance between two keys in key units.
func Distance(a, b Key) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// Meters converts a distance in key units to meters.
func (b *Board) Meters(units float64) float64 { return units * b.Settings.PitchMM / 1000 }

// HomeMeters returns the distance from the key's finger's home key to the key,
// in meters.
func (b *Board) HomeMeters(k Key) float64 { return b.homeM[k.Idx] }
