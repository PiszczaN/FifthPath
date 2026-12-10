package fifths

import (
	"fmt"
	"testing"
)

// transpose returns windows moved up by the given number of semitones:
// each count goes to the pitch class that many semitones higher.
func transpose(windows [][NumPitchClasses]int, semitones int) [][NumPitchClasses]int {
	moved := make([][NumPitchClasses]int, len(windows))
	for i, window := range windows {
		for p, n := range window {
			moved[i][(p+semitones)%NumPitchClasses] = n
		}
	}
	return moved
}

// Transposing a piece turns its points and its main axis by the same angle
// around the center of the circle, so every alpha stays the same, and with
// it the coefficients and the mode. Table 1 is checked in all twelve keys,
// with the key pair found from its notes each time.
func TestTranspositionInvariance(t *testing.T) {
	want, _ := NewTrajectory(table1).Coefficients(KeyPair{Major: Eb})
	for semitones := range NumPitchClasses {
		t.Run(fmt.Sprintf("up %d", semitones), func(t *testing.T) {
			windows := transpose(table1, semitones)
			axis, ok := MainAxis(totals(windows))
			if !ok {
				t.Fatal("MainAxis found no axis")
			}
			k := axis.KeyPair()
			wantMajor := (Eb + PitchClass(semitones)) % NumPitchClasses
			if k.Major != wantMajor {
				t.Fatalf("key pair %v/%v, want major %v", k.Major, k.Minor(), wantMajor)
			}
			got, _ := NewTrajectory(windows).Coefficients(k)
			assertNear(t, "First", got.First, want.First, tolerance)
			assertNear(t, "Last", got.Last, want.Last, tolerance)
			assertNear(t, "Center", got.Center, want.Center, tolerance)
			assertNear(t, "Quadrants", got.Quadrants, want.Quadrants, tolerance)
			if got.Mode() != Minor {
				t.Errorf("Mode() = %v, want minor", got.Mode())
			}
		})
	}
}
