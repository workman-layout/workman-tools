// Package fingers defines the eight typing fingers and the hand each belongs to.
package fingers

//go:generate go run golang.org/x/tools/cmd/stringer@v0.54.0 -type=Finger

// Finger identifies one of the eight typing fingers. Thumbs are not modeled.
type Finger int

const (
	LeftPinky Finger = iota
	LeftRing
	LeftMiddle
	LeftIndex
	RightIndex
	RightMiddle
	RightRing
	RightPinky
)

// Count is the number of fingers. It must equal RightPinky + 1.
const Count = 8

// Hand identifies the left or right hand.
type Hand int

const (
	Left Hand = iota
	Right
)

// Hand returns the hand that the finger belongs to.
func (f Finger) Hand() Hand {
	switch f {
	case LeftPinky, LeftRing, LeftMiddle, LeftIndex:
		return Left
	}
	return Right
}

// String returns "left" or "right".
func (h Hand) String() string {
	if h == Left {
		return "left"
	}
	return "right"
}
