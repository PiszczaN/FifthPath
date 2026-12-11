package score

import (
	"fmt"

	"github.com/PiszczaN/FifthPath/internal/fifths"
)

// Tick is a point or a length in musical time. A score divides every
// quarter note into the same number of ticks, its resolution.
type Tick int64

// maxPitch is the highest MIDI note number.
const maxPitch = 127

// Note is one note of a score. It sounds from Start up to End, but not at
// End itself: a note from tick 0 to tick 480 is over when a note that
// starts at tick 480 begins.
type Note struct {
	Pitch int // MIDI note number, from 0 to 127
	Start Tick
	End   Tick
}

// PitchClass returns the pitch class of n: its pitch without the octave.
func (n Note) PitchClass() fifths.PitchClass {
	return fifths.PitchClass(n.Pitch % fifths.NumPitchClasses)
}

// validate returns an error that says why n cannot be part of a score, or
// nil if it can.
func (n Note) validate() error {
	switch {
	case n.Pitch < 0 || n.Pitch > maxPitch:
		return fmt.Errorf("%w: pitch %d is outside 0-%d", ErrInvalidNote, n.Pitch, maxPitch)
	case n.Start < 0:
		return fmt.Errorf("%w: it starts at tick %d, before the score", ErrInvalidNote, n.Start)
	case n.End <= n.Start:
		return fmt.Errorf("%w: it starts at tick %d and ends at %d", ErrInvalidNote, n.Start, n.End)
	}
	return nil
}
