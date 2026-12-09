package fifths

import (
	"fmt"
	"testing"
)

func TestAngleCoefficient(t *testing.T) {
	tests := []struct {
		alpha, want float64
	}{
		{-90, -1},
		{-30, -1},
		{-15, -0.5},
		{0, 0},
		{15, 0.5},
		{30, 1},
		{180, 1},
	}
	for _, tt := range tests {
		if got := angleCoefficient(tt.alpha); got != tt.want {
			t.Errorf("angleCoefficient(%v) = %v, want %v", tt.alpha, got, tt.want)
		}
	}
}

func TestQuadrantCoefficient(t *testing.T) {
	tests := []struct {
		major, minor int
		want         float64
	}{
		{0, 0, 0},          // no points in either quadrant: m is 0.5
		{1, 1, 0},          // m = 0.5
		{2, 3, -1.0 / 3},   // m = 0.4
		{1, 4, -1},         // m = 0.2, where the line ends
		{0, 3, -1},         // m = 0
		{4, 1, 1},          // m = 0.8
		{5, 9, -10.0 / 21}, // Table 1 with the pair Eb/c
	}
	for _, tt := range tests {
		name := fmt.Sprintf("quadrantCoefficient(%d, %d)", tt.major, tt.minor)
		assertNear(t, name, quadrantCoefficient(tt.major, tt.minor), tt.want, tolerance)
	}
}

// The paper's Table 1 with the pair Eb/c. The first chord has alpha -30,
// the last point about -82; the paper prints the center's angle as 96.7
// degrees, so its coefficient is checked to that precision.
func TestCoefficientsOfTable1(t *testing.T) {
	got, ok := NewTrajectory(table1).Coefficients(KeyPair{Major: Eb})
	if !ok {
		t.Fatal("Coefficients reported a trajectory without points")
	}
	assertNear(t, "First", got.First, -1, tolerance)
	assertNear(t, "Last", got.Last, -1, tolerance)
	assertNear(t, "Center", got.Center, (96.7-120)/30, 0.05/30)
	assertNear(t, "Quadrants", got.Quadrants, -10.0/21, tolerance)
}

func TestCoefficientsOfAnEmptyTrajectory(t *testing.T) {
	if _, ok := NewTrajectory(nil).Coefficients(KeyPair{C}); ok {
		t.Error("Coefficients reported ok for a trajectory without points")
	}
}
