package fifths

import "fmt"

// Mode is a tonal mode as the paper's indicator T gives it (eq. 7). The
// zero value is Undecided.
type Mode int

// The three values of T.
const (
	Minor     Mode = -1
	Undecided Mode = 0
	Major     Mode = 1
)

// String returns the name of m.
func (m Mode) String() string {
	switch m {
	case Minor:
		return "minor"
	case Undecided:
		return "undecided"
	case Major:
		return "major"
	}
	return fmt.Sprintf("Mode(%d)", int(m))
}

// Sum returns the sum of the four coefficients.
func (c Coefficients) Sum() float64 {
	return c.First + c.Last + c.Center + c.Quadrants
}

// Mode returns the mode that c points to: the sign of its sum (eq. 7).
// Points on the mode axis give coefficients that should add up to 0 but
// miss it by rounding, so a sum within epsilon of 0 is undecided.
func (c Coefficients) Mode() Mode {
	sum := c.Sum()
	switch {
	case sum > epsilon:
		return Major
	case sum < -epsilon:
		return Minor
	}
	return Undecided
}
