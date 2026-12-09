package fifths

// Coefficients are the paper's four major/minor mode coefficients of a
// trajectory for a key pair. Each lies between -1 (minor) and 1 (major).
type Coefficients struct {
	First     float64 // w1: the angle of the first point
	Last      float64 // wn: the angle of the last point
	Center    float64 // wc: the angle of the center
	Quadrants float64 // wm: how the points split between the quadrants
}

// Coefficients returns the mode coefficients of tr for the key pair k.
// A trajectory without points has none; then Coefficients reports false.
func (tr Trajectory) Coefficients(k KeyPair) (Coefficients, bool) {
	center, ok := tr.Center()
	if !ok {
		return Coefficients{}, false
	}
	major, minor := tr.quadrantCounts(k)
	return Coefficients{
		First:     angleCoefficient(k.alpha(tr[0])),
		Last:      angleCoefficient(k.alpha(tr[len(tr)-1])),
		Center:    angleCoefficient(k.alpha(center)),
		Quadrants: quadrantCoefficient(major, minor),
	}, true
}

// angleCoefficient maps an angle alpha in degrees to a coefficient
// (eq. 5): alpha / 30, limited to [-1, 1].
func angleCoefficient(alpha float64) float64 {
	return clamp(alpha / 30)
}

// quadrantCoefficient maps m, the share of the major quadrant among the
// points in either quadrant (eq. 3), to a coefficient (eq. 6):
// (10m - 5) / 3, limited to [-1, 1]. The paper leaves m undefined
// without points in either quadrant; we take 0.5, which gives 0.
func quadrantCoefficient(major, minor int) float64 {
	if major+minor == 0 {
		return 0
	}
	m := float64(major) / float64(major+minor)
	return clamp((10*m - 5) / 3)
}

// clamp limits x to [-1, 1]. Equations 5 and 6 are both a straight line
// cut off this way.
func clamp(x float64) float64 {
	return max(-1, min(x, 1))
}
