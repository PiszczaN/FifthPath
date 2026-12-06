package fifths

import (
	"math"
	"testing"
)

// Every pitch class sits where the paper puts it: C at the top (90 degrees),
// then one fifth every 30 degrees clockwise.
func TestPitchClassOnTheCircle(t *testing.T) {
	tests := []struct {
		pc       PitchClass
		name     string
		position int
		angle    float64
	}{
		{C, "C", 0, 90},
		{G, "G", 1, 60},
		{D, "D", 2, 30},
		{A, "A", 3, 0},
		{E, "E", 4, -30},
		{B, "B", 5, -60},
		{Gb, "Gb", 6, -90},
		{Db, "Db", 7, -120},
		{Ab, "Ab", 8, -150},
		{Eb, "Eb", 9, 180},
		{Bb, "Bb", 10, 150},
		{F, "F", 11, 120},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.pc.String(); got != tt.name {
				t.Errorf("String() = %q, want %q", got, tt.name)
			}
			if got := tt.pc.Position(); got != tt.position {
				t.Errorf("Position() = %d, want %d", got, tt.position)
			}
			if got := tt.pc.Angle(); got != tt.angle {
				t.Errorf("Angle() = %v, want %v", got, tt.angle)
			}
		})
	}
}

func TestPitchClassValid(t *testing.T) {
	tests := []struct {
		pc   PitchClass
		want bool
	}{
		{-1, false},
		{C, true},
		{B, true},
		{12, false},
	}

	for _, tt := range tests {
		if got := tt.pc.Valid(); got != tt.want {
			t.Errorf("PitchClass(%d).Valid() = %v, want %v", int(tt.pc), got, tt.want)
		}
	}
}

func TestPitchClassStringOutOfRange(t *testing.T) {
	if got, want := PitchClass(12).String(), "PitchClass(12)"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestPitchClassDirection(t *testing.T) {
	sin60 := math.Sqrt(3) / 2
	tests := []struct {
		pc   PitchClass
		want Vector
	}{
		{C, Vector{X: 0, Y: 1}},
		{G, Vector{X: 0.5, Y: sin60}},
		{A, Vector{X: 1, Y: 0}},
		{Gb, Vector{X: 0, Y: -1}},
		{Eb, Vector{X: -1, Y: 0}},
		{F, Vector{X: -0.5, Y: sin60}},
	}

	for _, tt := range tests {
		t.Run(tt.pc.String(), func(t *testing.T) {
			assertVector(t, tt.pc.Direction(), tt.want)
		})
	}
}

// Direction and Angle must agree: the direction of every pitch class
// points at its angle.
func TestPitchClassDirectionPointsAtItsAngle(t *testing.T) {
	for p := C; p <= B; p++ {
		assertNear(t, p.String(), p.Direction().Angle(), p.Angle(), tolerance)
	}
}

func TestAtPosition(t *testing.T) {
	for p := C; p <= B; p++ {
		if got := atPosition(p.Position()); got != p {
			t.Errorf("atPosition(%d) = %v, want %v", p.Position(), got, p)
		}
	}
	// Positions repeat every twelve fifths, in both directions.
	tests := []struct {
		pos  int
		want PitchClass
	}{
		{-1, F},
		{-12, C},
		{12, C},
		{25, G},
	}
	for _, tt := range tests {
		if got := atPosition(tt.pos); got != tt.want {
			t.Errorf("atPosition(%d) = %v, want %v", tt.pos, got, tt.want)
		}
	}
}
