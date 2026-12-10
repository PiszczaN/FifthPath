package fifths

import "testing"

func TestMainAxis(t *testing.T) {
	tests := []struct {
		name   string
		counts [NumPitchClasses]int
		head   PitchClass
	}{
		// The paper, Fig. 2: the first chord of Table 1 gives the axis
		// from D to Ab.
		{"first chord of Table 1", firstWindow, Ab},
		// The seven white keys belong to C major and A minor: the axis
		// runs from B to F.
		{"white keys", [NumPitchClasses]int{C: 1, D: 1, E: 1, F: 1, G: 1, A: 1, B: 1}, F},
		// Every axis balances out at 0, so the first one wins.
		{"all twelve equally", [NumPitchClasses]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, C},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := MainAxis(tt.counts)
			if !ok {
				t.Fatal("MainAxis reported no notes")
			}
			if got.Head != tt.head {
				t.Errorf("head = %v, want %v", got.Head, tt.head)
			}
		})
	}
}

// totals returns the counts of all windows added up.
func totals(windows [][NumPitchClasses]int) [NumPitchClasses]int {
	var sum [NumPitchClasses]int
	for _, window := range windows {
		for p, n := range window {
			sum[p] += n
		}
	}
	return sum
}

// The paper, Fig. 4: the whole excerpt of Table 1 has the same axis as
// its first chord. Here the counts of all its windows are added up.
func TestMainAxisOfTable1(t *testing.T) {
	got, ok := MainAxis(totals(table1))
	if !ok || got.Head != Ab {
		t.Errorf("MainAxis() = %v, %v; want head Ab", got, ok)
	}
}

func TestMainAxisWithoutNotes(t *testing.T) {
	if _, ok := MainAxis([NumPitchClasses]int{}); ok {
		t.Error("MainAxis reported an axis for a window without notes")
	}
}
