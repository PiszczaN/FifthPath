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
func file(tb testing.TB, format smf.TimeFormat, tracks ...smf.Track) []byte {
	tb.Helper()
	s := smf.New()
	s.TimeFormat = format
	for _, track := range tracks {
		track.Close(0)
		if err := s.Add(track); err != nil {
			tb.Fatal(err)
		}
	}
	data, err := s.Bytes()
	if err != nil {
		tb.Fatal(err)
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

// FuzzRead feeds Read broken and hostile files. Read may refuse a file,
// but it must not panic, and the windows of a score it accepts must fit
// in memory or be refused with score.ErrTooManyWindows.
func FuzzRead(f *testing.F) {
	note := smf.Track{{Delta: 0, Message: on(0, 60)}, {Delta: q, Message: off(0, 60)}}
	// At resolution 1 this note lasts over two million quarter notes.
	long := smf.Track{{Delta: 0, Message: on(0, 60)}, {Delta: 1<<21 - 1, Message: off(0, 60)}}
	f.Add(file(f, smf.MetricTicks(q), note, note))
	f.Add(file(f, smf.MetricTicks(1), long))
	f.Add(file(f, smf.SMPTE25(40), note))
	f.Add([]byte("MThd"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if longNumber(data) {
			t.Skip("gomidi allocates any length a long number claims")
		}
		s, err := Read(bytes.NewReader(data))
		if err != nil {
			return
		}
		if _, err := s.Windows(score.Eighth); err != nil && !errors.Is(err, score.ErrTooManyWindows) {
			t.Errorf("Windows() error = %v", err)
		}
	})
}

// longNumber reports whether data holds three bytes in a row with the
// top bit set, the start of a variable-length number longer than three
// bytes. gomidi v2.3.24 reads such a number without the four-byte limit
// of the format and allocates the length it claims before it reads the
// data: a 32-byte file asks for almost 4 GB. Shorter numbers claim less
// than 2 MB.
func longNumber(data []byte) bool {
	run := 0
	for _, b := range data {
		if b&0x80 == 0 {
			run = 0
			continue
		}
		run++
		if run == 3 {
			return true
		}
	}
	return false
}

func TestLongNumber(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want bool
	}{
		{"two bytes", []byte{0x83, 0x60}, false},
		{"three bytes, the longest allowed", []byte{0xFF, 0xFF, 0x7F}, false},
		{"four bytes", []byte{0x00, 0xFF, 0xFF, 0xFF, 0x7F}, true},
		{"top bits apart", []byte{0x90, 0x3C, 0x80, 0x80, 0x00, 0xFF}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := longNumber(tt.data); got != tt.want {
				t.Errorf("longNumber(% X) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}
