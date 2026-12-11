package score

import (
	"errors"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name       string
		resolution Tick
		notes      []Note
		want       error
	}{
		{"no notes", 480, nil, nil},
		{"lowest pitch", 480, []Note{{Pitch: 0, Start: 0, End: 1}}, nil},
		{"highest pitch", 480, []Note{{Pitch: 127, Start: 0, End: 1}}, nil},
		{"zero resolution", 0, nil, ErrInvalidResolution},
		{"negative resolution", -480, nil, ErrInvalidResolution},
		{"pitch below 0", 480, []Note{{Pitch: -1, Start: 0, End: 480}}, ErrInvalidNote},
		{"pitch above 127", 480, []Note{{Pitch: 128, Start: 0, End: 480}}, ErrInvalidNote},
		{"start before 0", 480, []Note{{Pitch: 60, Start: -1, End: 480}}, ErrInvalidNote},
		{"no length", 480, []Note{{Pitch: 60, Start: 480, End: 480}}, ErrInvalidNote},
		{"end before start", 480, []Note{{Pitch: 60, Start: 480, End: 0}}, ErrInvalidNote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(tt.resolution, tt.notes); !errors.Is(err, tt.want) {
				t.Errorf("New() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestNewKeepsItsOwnNotes(t *testing.T) {
	notes := []Note{{Pitch: 60, Start: 0, End: 480}}
	s, err := New(480, notes)
	if err != nil {
		t.Fatal(err)
	}
	notes[0].Pitch = 280
	if got := s.notes[0].Pitch; got != 60 {
		t.Errorf("the score's note has pitch %d after the caller changed its slice, want 60", got)
	}
}
