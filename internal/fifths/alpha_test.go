package fifths

import "testing"

// pointOf returns the characteristic point of a window with these counts.
func pointOf(t *testing.T, counts [NumPitchClasses]int) Vector {
	t.Helper()
	s, ok := NewSignature(counts)
	if !ok {
		t.Fatal("pointOf needs a window with notes")
	}
	return s.Point()
}

func TestAlpha(t *testing.T) {
	ebc := KeyPair{Major: Eb} // the paper's pair; its mode axis is at 120
	tests := []struct {
		name   string
		counts [NumPitchClasses]int
		want   float64
	}{
		// The paper, Fig. 5a and 5b.
		{"C minor chord", firstWindow, -30},
		{"C, Eb and G equally", [NumPitchClasses]int{C: 1, Eb: 1, G: 1}, -15},
		// Balanced chords add up to the origin, give or take rounding.
		{"diminished seventh", [NumPitchClasses]int{C: 1, Eb: 1, Gb: 1, A: 1}, 0},
		{"augmented triad", [NumPitchClasses]int{C: 1, E: 1, Ab: 1}, 0},
	}
	for _, tt := range tests {
		assertNear(t, tt.name, ebc.alpha(pointOf(t, tt.counts)), tt.want, tolerance)
	}
}

// Single notes for the pair Eb/c, whose mode axis points at F.
func TestQuadrantCounts(t *testing.T) {
	tr := Trajectory{
		F.Direction(),  // alpha 0: on the boundary
		Ab.Direction(), // alpha 90: on the boundary
		D.Direction(),  // alpha -90: on the boundary
		{},             // the origin
		Bb.Direction(), // alpha 30: major
		C.Direction(),  // alpha -30: minor
		G.Direction(),  // alpha -60: minor
	}
	major, minor := tr.quadrantCounts(KeyPair{Eb})
	if major != 1 || minor != 2 {
		t.Errorf("quadrantCounts() = %d, %d; want 1, 2", major, minor)
	}
}

// The paper's Table 1 with the pair Eb/c: 5 points on the major side,
// 9 on the minor side and 2 beyond -90 degrees, in neither quadrant.
func TestQuadrantCountsOfTable1(t *testing.T) {
	major, minor := NewTrajectory(table1).quadrantCounts(KeyPair{Eb})
	if major != 5 || minor != 9 {
		t.Errorf("quadrantCounts() = %d, %d; want 5, 9", major, minor)
	}
}

// The mode axis of C/a points at D, so its far end is at Ab. Points there
// get 180, the end of the range, however the rounding goes.
func TestAlphaOppositeTheModeAxis(t *testing.T) {
	ca := KeyPair{Major: C}
	tests := []struct {
		name   string
		counts [NumPitchClasses]int
	}{
		{"Ab", [NumPitchClasses]int{Ab: 1}},
		{"Db and Eb", [NumPitchClasses]int{Db: 1, Eb: 1}},
		{"Gb and Bb", [NumPitchClasses]int{Gb: 1, Bb: 1}},
	}
	for _, tt := range tests {
		assertNear(t, tt.name, ca.alpha(pointOf(t, tt.counts)), 180, tolerance)
	}
}
