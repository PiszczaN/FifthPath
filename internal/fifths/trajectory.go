package fifths

// Trajectory is the trajectory of fifths: the characteristic points of
// successive windows, in order.
type Trajectory []Vector

// NewTrajectory returns the trajectory of successive windows, each given
// by its counts of the twelve pitch classes. A window without notes has no
// signature, so it adds no point.
func NewTrajectory(windows [][NumPitchClasses]int) Trajectory {
	var tr Trajectory
	for _, counts := range windows {
		if s, ok := NewSignature(counts); ok {
			tr = append(tr, s.Point())
		}
	}
	return tr
}

// Center returns the center of tr: the mean of its points (eq. 1 of the
// paper). A trajectory without points has no center; then Center reports
// false.
func (tr Trajectory) Center() (Vector, bool) {
	if len(tr) == 0 {
		return Vector{}, false
	}
	var sum Vector
	for _, p := range tr {
		sum = sum.Add(p)
	}
	return sum.Scale(1 / float64(len(tr))), true
}
