package score

import (
	"errors"
	"slices"
	"testing"

	"github.com/PiszczaN/FifthPath/internal/fifths"
)

// q is a common resolution: 480 ticks per quarter note.
const q = 480

// window holds the pitch-class counts of one window.
type window = [fifths.NumPitchClasses]int

func TestWindows(t *testing.T) {
	tests := []struct {
		name       string
		resolution Tick
		length     NoteValue
		notes      []Note
		want       []window
	}{
		{"no notes", q, Quarter, nil, nil},
		{
			"a quarter note", q, Quarter,
			[]Note{{Pitch: 60, Start: 0, End: q}},
			[]window{{fifths.C: 1}},
		},
		{
			"a half note sounds in two windows", q, Quarter,
			[]Note{{Pitch: 60, Start: 0, End: 2 * q}},
			[]window{{fifths.C: 1}, {fifths.C: 1}},
		},
		{
			"a note across a boundary", q, Quarter,
			[]Note{{Pitch: 67, Start: q / 2, End: 3 * q / 2}},
			[]window{{fifths.G: 1}, {fifths.G: 1}},
		},
		{
			"an empty window is kept", q, Quarter,
			[]Note{{Pitch: 64, Start: q, End: 2 * q}},
			[]window{{}, {fifths.E: 1}},
		},
		{
			"octaves add up", q, Quarter,
			[]Note{{Pitch: 48, Start: 0, End: q}, {Pitch: 60, Start: 0, End: q}},
			[]window{{fifths.C: 2}},
		},
		{
			"eighth windows", q, Eighth,
			[]Note{{Pitch: 60, Start: 0, End: q}},
			[]window{{fifths.C: 1}, {fifths.C: 1}},
		},
		{
			"one whole window", q, Whole,
			[]Note{
				{Pitch: 60, Start: 0, End: q},
				{Pitch: 62, Start: q, End: 2 * q},
				{Pitch: 64, Start: 2 * q, End: 4 * q},
			},
			[]window{{fifths.C: 1, fifths.D: 1, fifths.E: 1}},
		},
		{
			// An eighth note is 1.5 ticks: the windows split at tick 1.5.
			"odd resolution", 3, Eighth,
			[]Note{{Pitch: 60, Start: 1, End: 2}},
			[]window{{fifths.C: 1}, {fifths.C: 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := New(tt.resolution, tt.notes)
			if err != nil {
				t.Fatal(err)
			}
			got, err := s.Windows(tt.length)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("Windows() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWindowsRejectsAnInvalidLength(t *testing.T) {
	s, err := New(q, []Note{{Pitch: 60, Start: 0, End: q}})
	if err != nil {
		t.Fatal(err)
	}
	for _, length := range []NoteValue{0, -2} {
		if _, err := s.Windows(length); !errors.Is(err, ErrInvalidWindowLength) {
			t.Errorf("Windows(%d) error = %v, want %v", length, err, ErrInvalidWindowLength)
		}
	}
}

func TestWindowsLimit(t *testing.T) {
	tests := []struct {
		name string
		end  Tick
		want error
	}{
		{"as many as allowed", MaxWindows, nil},
		{"one too many", MaxWindows + 1, ErrTooManyWindows},
		{"a billion ticks", 1 << 30, ErrTooManyWindows},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// At resolution 2, an eighth-note window is one tick long.
			s, err := New(2, []Note{{Pitch: 60, Start: 0, End: tt.end}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.Windows(Eighth); !errors.Is(err, tt.want) {
				t.Errorf("Windows() error = %v, want %v", err, tt.want)
			}
		})
	}
}
