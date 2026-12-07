package fifths

import (
	"math"
	"testing"
)

// tolerance is how far apart two numbers may be and still count as equal.
// Sines and cosines in float64 are off by about 1e-16, so 1e-9 is plenty.
const tolerance = 1e-9

// assertVector reports an error when got and want differ by more than
// tolerance in X or in Y
func assertVector(t *testing.T, got, want Vector) {
	t.Helper()
	if math.Abs(got.X-want.X) > tolerance || math.Abs(got.Y-want.Y) > tolerance {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// assertNear reports an error when got differs from want by more than tol.
func assertNear(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v (within %v)", name, got, want, tol)
	}
}

func TestWrapDegrees(t *testing.T) {
	tests := []struct {
		in, want float64
	}{
		{0, 0},
		{90, 90},
		{180, 180},
		{-180, 180},
		{190, -170},
		{-190, 170},
		{360, 0},
		{-270, 90},
		{540, 180},
	}
	for _, tt := range tests {
		if got := wrapDegrees(tt.in); got != tt.want {
			t.Errorf("wrapDegrees(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestVectorAddAndScale(t *testing.T) {
	v := Vector{X: 1, Y: 2}

	got := v.Add(Vector{X: 3, Y: -1})
	want := Vector{X: 4, Y: 1}
	if got != want {
		t.Errorf("Add = %+v, want %+v", got, want)
	}

	got = v.Scale(0.5)
	want = Vector{X: 0.5, Y: 1}
	if got != want {
		t.Errorf("Scale = %+v, want %+v", got, want)
	}
}

func TestVectorAngle(t *testing.T) {
	tests := []struct {
		v    Vector
		want float64
	}{
		{Vector{X: 1, Y: 0}, 0},
		{Vector{X: 1, Y: 1}, 45},
		{Vector{X: 0, Y: 1}, 90},
		{Vector{X: -1, Y: 0}, 180},
		{Vector{X: 0, Y: -2}, -90},
		{Vector{}, 0},
	}

	for _, tt := range tests {
		if got := tt.v.Angle(); math.Abs(got-tt.want) > tolerance {
			t.Errorf("%+v.Angle() = %v, want %v", tt.v, got, tt.want)
		}
	}
}

func TestVectorLen(t *testing.T) {
	if got := (Vector{3, -4}).Len(); got != 5 {
		t.Errorf("Len() = %v, want 5", got)
	}
}
