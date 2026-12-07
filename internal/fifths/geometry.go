package fifths

import "math"

// wrapDegrees maps an angle in degrees to the range (-180, 180], so that
// angles that point the same way compare equal.
func wrapDegrees(deg float64) float64 {
	deg = math.Mod(deg, 360) // keeps the sign: now in (-360, 360)
	switch {
	case deg <= -180:
		return deg + 360
	case deg > 180:
		return deg - 360
	default:
		return deg
	}
}

// radians converts an angle from degrees to radians, the unit that the
// math package works in.
func radians(deg float64) float64 {
	return deg * math.Pi / 180
}

// degrees converts an angle from radians to degrees.
func degrees(rad float64) float64 {
	return rad * 180 / math.Pi
}

// Vector is an arrow on the plane of the circle of fifths, which has its
// center at the origin. A point is the vector that leads to it.
type Vector struct {
	X, Y float64
}

// Add returns the sum of v and w: w drawn from the end of v.
func (v Vector) Add(w Vector) Vector {
	return Vector{X: v.X + w.X, Y: v.Y + w.Y}
}

// Scale returns v stretched k times.
func (v Vector) Scale(k float64) Vector {
	return Vector{X: v.X * k, Y: v.Y * k}
}

// Angle returns the direction of v in degrees, in the range (-180, 180].
// For the center of a trajectory, the paper calls it phi_c (eq. 2). The
// zero vector points nowhere; its angle is 0.
func (v Vector) Angle() float64 {
	return wrapDegrees(degrees(math.Atan2(v.Y, v.X)))
}

// Len returns the length of v.
func (v Vector) Len() float64 {
	return math.Hypot(v.X, v.Y)
}
