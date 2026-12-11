package score

import (
	"errors"
	"fmt"

	"github.com/PiszczaN/FifthPath/internal/fifths"
)

// NoteValue is a length in musical time, counted in eight notes: a
// quarter note is 2 of them and a whole note 8.
type NoteValue int

// The note values that the analysis offers as a window lengths.
const (
	Eighth         NoteValue = 1
	Quarter        NoteValue = 2
	Half           NoteValue = 4
	Whole          NoteValue = 8
	DoubleWhole    NoteValue = 16
	QuadrupleWhole NoteValue = 32
)

// ErrInvalidWindowLength is the error that Windows wraps when the window
// length is not positive.
var ErrInvalidWindowLength = errors.New("invalid window length")

// Windows cuts s into consecutive windows of the given length, starting at
// tick 0, and returns for each window how many notes of each pitch class
// sound in it: the paper's multiplicities. A note counts in every window in
// which it sounds, even for a moment. Windows without notes are kept, so
// window i always starts i window lengths after the start of the score;
// the last window is the one in which the last note ends.
func (s Score) Windows(length NoteValue) ([][fifths.NumPitchClasses]int, error) {
	if length <= 0 {
		return nil, fmt.Errorf("%w: %d eighth notes", ErrInvalidWindowLength, length)
	}
	// Positions here are counted in half ticks, so that an eighth note is
	// a whole number of them even when the resolution is odd.
	size := Tick(length) * s.resolution
	var end Tick
	for _, n := range s.notes {
		end = max(end, n.End)
	}
	windows := make([][fifths.NumPitchClasses]int, (2*end+size-1)/size)
	for _, n := range s.notes {
		first := 2 * n.Start / size
		last := (2*n.End - 1) / size
		pc := n.PitchClass()
		for i := first; i <= last; i++ {
			windows[i][pc]++
		}
	}
	return windows, nil
}
