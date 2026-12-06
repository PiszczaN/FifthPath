package fifths

import "testing"

func TestAxisKeyPair(t *testing.T) {
	tests := []struct {
		head, major, minor PitchClass
		modeAxis           float64
	}{
		{Ab, Eb, C, 120}, // the paper: the pair Eb/c, phi_major/minor = 120
		{F, C, A, 30},
		{C, G, E, 0},
		{Eb, Bb, G, 90},
		{B, Gb, Eb, -150},
		{Db, Ab, F, 150},
	}

	for _, tt := range tests {
		k := Axis{Head: tt.head}.KeyPair()
		if k.Major != tt.major || k.Minor() != tt.minor {
			t.Errorf("head %v: pair %v/%v, want %v/%v",
				tt.head, k.Major, k.Minor(), tt.major, tt.minor)
		}
		// Multiples of 30 are exact in float64, so == is safe here.
		if got := k.ModeAxis().Angle(); got != tt.modeAxis {
			t.Errorf("head %v: mode axis %v, want %v", tt.head, got, tt.modeAxis)
		}
	}
}
