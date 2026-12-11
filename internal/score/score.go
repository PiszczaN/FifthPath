package score

import (
	"errors"
	"fmt"
	"slices"
)

// The errors that New wraps. Check for them with errors.Is.
var (
	ErrInvalidResolution = errors.New("invalid resolution")
	ErrInvalidNote       = errors.New("invalid note")
)

// Score is the notes of a piece together with the resolution of its ticks.
// Only New makes a usable score: it checks both, and the fields cannot be
// set from outside the package.
type Score struct {
	resolution Tick // ticks per quarter note
	notes      []Note
}

// New returns a score of the given notes in which a quarter note lasts
// resolution ticks. The notes may come in any order and may overlap. New
// keeps its own copy of them, so later changes to the slice do not reach
// the score.
func New(resolution Tick, notes []Note) (Score, error) {
	if resolution <= 0 {
		return Score{}, fmt.Errorf("%w: %d ticks per quarter note", ErrInvalidResolution, resolution)
	}
	for _, n := range notes {
		if err := n.validate(); err != nil {
			return Score{}, err
		}
	}
	return Score{resolution: resolution, notes: slices.Clone(notes)}, nil
}
