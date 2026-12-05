package fifths

import (
	"math"
	"testing"
)

// The first window of the paper's Table 1 holds C three times, E-flat once
// and G twice.
var firstWindow = [NumPitchClasses]int{C: 3, Eb: 1, G: 2}

func TestNewSignature(t *testing.T) {
	got, ok := NewSignature(firstWindow)
	if !ok {
		t.Fatal("NewSignature reported a window without notes")
	}

	// Dividing small whole numbers gives the same float64 every time, so ==
	// is safe here.
	want := Signature{C: 1, Eb: 1.0 / 3, G: 2.0 / 3}
	if want != got {
		t.Errorf("NewSignature = %v, want %v", got, want)
	}
}

func TestNewSignatureDependsOnProportionOnly(t *testing.T) {
	once, _ := NewSignature(firstWindow)
	twice, _ := NewSignature([NumPitchClasses]int{C: 6, Eb: 2, G: 4})

	if once != twice {
		t.Errorf("doubling every count changed the signature: %v, then %v", once, twice)
	}
}

func TestNewSignatureOfAnEmptyWindow(t *testing.T) {
	if _, ok := NewSignature([NumPitchClasses]int{}); ok {
		t.Errorf("NewSignature reported ok for a window without notes")
	}
}

func TestSignaturePoints(t *testing.T) {
	tests := []struct {
		name   string
		counts [NumPitchClasses]int
		want   Vector
	}{
		// The paper: this point lies at C (straight up), 1.58 from the center
		{"first window of Table 1", firstWindow, Vector{X: 0, Y: 1 + math.Sqrt(3)/3}},
		{"G alone", [NumPitchClasses]int{G: 1}, Vector{X: 0.5, Y: math.Sqrt(3) / 2}},
		// Twelve equal vectors around the circle cancel out.
		{"all twelve equally", [NumPitchClasses]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, Vector{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, ok := NewSignature(tt.counts)
			if !ok {
				t.Fatal("NewSignature reported a window without notes")
			}
			assertVector(t, s.Point(), tt.want)
		})
	}
}
