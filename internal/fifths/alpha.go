package fifths

// epsilon is how far a float64 result may miss an exact value through
// rounding. Sums of a few unit vectors miss by about 1e-14, so the margin
// is wide, and real differences in music data are far larger.
const epsilon = 1e-9

// alpha returns the angle from the mode axis of k to p in degrees, in the
// range (-180, 180] (eq. 4): positive on the major side, negative on the
// minor side. The paper gives a center at the origin the angle of the mode
// axis; any point there gets alpha 0 the same way. A point that should be
// the origin, such as the sum of a diminished seventh chord, misses it by
// rounding, so anything shorter than epsilon counts as the origin.
func (k KeyPair) alpha(p Vector) float64 {
	if p.Len() < epsilon {
		return 0
	}
	return wrapDegrees(p.Angle() - k.ModeAxis().Angle())
}

// quadrantCounts returns how many points of tr lie in the major quadrant
// of k (alpha between 0 and 90) and in the minor one (alpha between -90
// and 0). A point on a boundary or at the origin counts in neither; one
// within epsilon of a boundary counts as on it.
func (tr Trajectory) quadrantCounts(k KeyPair) (major, minor int) {
	for _, p := range tr {
		a := k.alpha(p)
		switch {
		case a > epsilon && a < 90-epsilon:
			major++
		case a < -epsilon && a > -90+epsilon:
			minor++
		}
	}
	return major, minor
}
