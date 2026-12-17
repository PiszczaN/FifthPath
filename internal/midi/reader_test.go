package midi

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	gomidi "gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/smf"

	"github.com/PiszczaN/FifthPath/internal/fifths"
	"github.com/PiszczaN/FifthPath/internal/score"
)

// q is a common resolution: 480 ticks per quarter note.
const q = 480

// on starts key on channel; off ends it.
func on(channel, key uint8) smf.Message {
	return smf.Message(gomidi.NoteOn(channel, key, 100))
}

func off(channel, key uint8) smf.Message {
	return smf.Message(gomidi.NoteOff(channel, key))
}

func TestTrackNotes(t *testing.T) {
	tests := []struct {
		name  string
		track smf.Track
		want  []score.Note
	}{
		{
			"a note",
			smf.Track{{Delta: 0, Message: on(0, 60)}, {Delta: q, Message: off(0, 60)}},
			[]score.Note{{Pitch: 60, Start: 0, End: q}},
		},
		{
			"a note-on with velocity 0 ends a note",
			smf.Track{
				{Delta: 0, Message: on(0, 60)},
				{Delta: q, Message: smf.Message(gomidi.NoteOn(0, 60, 0))},
			},
			[]score.Note{{Pitch: 60, Start: 0, End: q}},
		},
		{
			"the drum channel is skipped",
			smf.Track{{Delta: 0, Message: on(9, 36)}, {Delta: q, Message: off(9, 36)}},
			nil,
		},
		{
			"a note that ends where it starts is skipped",
			smf.Track{{Delta: 0, Message: on(0, 60)}, {Delta: 0, Message: off(0, 60)}},
			nil,
		},
		{
			"an end without a start is skipped",
			smf.Track{{Delta: q, Message: off(0, 60)}},
			nil,
		},
		{
			"a key struck again sounds twice",
			smf.Track{
				{Delta: 0, Message: on(0, 60)},
				{Delta: q, Message: on(0, 60)},
				{Delta: q, Message: off(0, 60)},
				{Delta: q, Message: off(0, 60)},
			},
			[]score.Note{{Pitch: 60, Start: 0, End: 2 * q}, {Pitch: 60, Start: q, End: 3 * q}},
		},
		{
			"the same key on two channels",
			smf.Track{
				{Delta: 0, Message: on(0, 60)},
				{Delta: q, Message: on(1, 60)},
				{Delta: q, Message: off(1, 60)},
				{Delta: q, Message: off(0, 60)},
			},
			[]score.Note{{Pitch: 60, Start: q, End: 2 * q}, {Pitch: 60, Start: 0, End: 3 * q}},
		},
		{
			// A track read from a file ends with an end-of-track event.
			"a note still sounding ends with its track",
			smf.Track{{Delta: 0, Message: on(0, 60)}, {Delta: 2 * q, Message: smf.EOT}},
			[]score.Note{{Pitch: 60, Start: 0, End: 2 * q}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := trackNotes(tt.track); !slices.Equal(got, tt.want) {
				t.Errorf("trackNotes() = %v, want %v", got, tt.want)
			}
		})
	}
}

// file writes a standard MIDI file with the given time format and tracks.
func file(t *testing.T, format smf.TimeFormat, tracks ...smf.Track) []byte {
	t.Helper()
	s := smf.New()
	s.TimeFormat = format
	for _, track := range tracks {
		track.Close(0)
		if err := s.Add(track); err != nil {
			t.Fatal(err)
		}
	}
	data, err := s.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRead(t *testing.T) {
	// C sounds for two quarter notes, G joins in for the second one.
	data := file(t, smf.MetricTicks(q),
		smf.Track{{Delta: 0, Message: on(0, 60)}, {Delta: 2 * q, Message: off(0, 60)}},
		smf.Track{{Delta: q, Message: on(0, 67)}, {Delta: q, Message: off(0, 67)}},
	)
	s, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Windows(score.Quarter)
	if err != nil {
		t.Fatal(err)
	}
	want := [][fifths.NumPitchClasses]int{{fifths.C: 1}, {fifths.C: 1, fifths.G: 1}}
	if !slices.Equal(got, want) {
		t.Errorf("Windows() = %v, want %v", got, want)
	}
}

func TestReadRejects(t *testing.T) {
	note := smf.Track{{Delta: 0, Message: on(0, 60)}, {Delta: q, Message: off(0, 60)}}
	zero := file(t, smf.MetricTicks(q), note)
	zero[12], zero[13] = 0, 0 // the division in the header: resolution 0
	tests := []struct {
		name string
		data []byte
		want error
	}{
		{"SMPTE timing", file(t, smf.SMPTE25(40), note), ErrTimeCode},
		{"resolution 0", zero, score.ErrInvalidResolution},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Read(bytes.NewReader(tt.data)); !errors.Is(err, tt.want) {
				t.Errorf("Read() error = %v, want %v", err, tt.want)
			}
		})
	}
	t.Run("not a MIDI file", func(t *testing.T) {
		for _, text := range []string{"", "MThd", "not a MIDI file"} {
			if _, err := Read(strings.NewReader(text)); err == nil {
				t.Errorf("Read(%q) error = nil, want an error", text)
			}
		}
	})
}
