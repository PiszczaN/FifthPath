package score

import (
	"testing"

	"github.com/PiszczaN/FifthPath/internal/fifths"
)

func TestNotePitchClass(t *testing.T) {
	tests := []struct {
		pitch int
		want  fifths.PitchClass
	}{
		{60, fifths.C}, // middle C
		{61, fifths.Db},
		{69, fifths.A}, // the A that orchestras tune to
		{72, fifths.C}, // an octave above C
		{0, fifths.C},
		{127, fifths.G},
	}
	for _, tt := range tests {
		n := Note{Pitch: tt.pitch, Start: 0, End: 1}
		if got := n.PitchClass(); got != tt.want {
			t.Errorf("pitch %d: PitchClass() = %v, want %v", tt.pitch, got, tt.want)
		}
	}
}
