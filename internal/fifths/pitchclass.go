package fifths

import (
	"fmt"
	"math"
)

// PitchClass is a note without its octave, in chromatic order: C is 0,
// D-flat is 1 and so on up to B, which is 11. A MIDI note number modulo 12
// is its pitch class.
type PitchClass int

// The twelve pitch classes. Black keys take their flat names.
const (
	C PitchClass = iota
	Db
	D
	Eb
	E
	F
	Gb
	G
	Ab
	A
	Bb
	B
)

// NumPitchClasses is the number of pitch classes.
const NumPitchClasses = 12

// The paper's circle of fifths has C at the top, and each fifth turns
// clockwise by 30 degrees.
const (
	topAngle  = 90.0
	stepAngle = 30.0
)

var names = [NumPitchClasses]string{
	"C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B",
}

// Valid reports whether p is one of the twelve pitch classes.
func (p PitchClass) Valid() bool {
	return p >= C && p <= B
}

// Position returns how many fifths p lies clockwise from C on the circle
// of fifths: G is 1, D is 2 and F is 11.
func (p PitchClass) Position() int {
	// A fifth is 7 semitones. Multiplying by 7 modulo 12 turns semitones
	// into fifths and fifths into semitones.
	return int(p) * 7 % NumPitchClasses
}

// atPosition returns the pitch class that lies pos fifths clockwise from C:
// the inverse of Position. Positions repeat every twelve fifths, so any
// integer works, negative ones too.
func atPosition(pos int) PitchClass {
	// In Go, -1 % 12 is -1: the remainder keeps the sign of the left
	// operand. Adding 12 before the second % brings any pos into 0..11.
	pos = (pos%NumPitchClasses + NumPitchClasses) % NumPitchClasses
	return PitchClass(pos * 7 % NumPitchClasses)
}

// Angle returns the angle of p on the circle of fifths in degrees, in the
// range (-180, 180]: C is at 90, G at 60, A at 0 and F at 120.
func (p PitchClass) Angle() float64 {
	return wrapDegrees(topAngle - stepAngle*float64(p.Position()))
}

// Direction returns the vector of length 1 that points from the center of
// the circle of fifths toward p.
func (p PitchClass) Direction() Vector {
	sin, cos := math.Sincos(radians(p.Angle()))
	return Vector{X: cos, Y: sin}
}

// String returns the name of p.
func (p PitchClass) String() string {
	if !p.Valid() {
		return fmt.Sprintf("PitchClass(%d)", int(p))
	}
	return names[p]
}
