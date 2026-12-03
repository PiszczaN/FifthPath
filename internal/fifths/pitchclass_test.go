package fifths

import "testing"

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
