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
