package midi

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	gomidi "gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/smf"

	"github.com/PiszczaN/FifthPath/internal/fifths"
	"github.com/PiszczaN/FifthPath/internal/score"
)

// q is a quarter note in the test files: 96 ticks, which is 60 in hex.
const q = 96

// on starts key on channel; off ends it.
func on(channel, key uint8) smf.Message {
	return smf.Message(gomidi.NoteOn(channel, key, 100))
}

func off(channel, key uint8) smf.Message {
	return smf.Message(gomidi.NoteOff(channel, key))
}

func TestTrackNotes(t *testing.T) {
	// The events of a track are written as delta, status, key and velocity.
	// FF 2F 00 is the end of a track.
	tests := []struct {
		name, track string
		want        []score.Note
	}{
		{
			"a note",
			"00 90 3C 40  60 80 3C 40",
			[]score.Note{{Pitch: 60, Start: 0, End: q}},
		},
		{
			"a note-on with velocity 0 ends a note",
			"00 90 3C 01  60 90 3C 00  60 FF 2F 00",
			[]score.Note{{Pitch: 60, Start: 0, End: q}},
		},
		{
			"the drum channel is skipped",
			"00 99 24 40  60 89 24 40",
			nil,
		},
		{
			"a note that ends where it starts is skipped",
			"00 90 3C 40  00 80 3C 40",
			nil,
		},
		{
			"an end without a start is skipped",
			"60 80 3C 40",
			nil,
		},
		{
			"a key struck again sounds twice",
			"00 90 3C 40  60 90 3C 40  60 80 3C 40  60 80 3C 40",
			[]score.Note{{Pitch: 60, Start: 0, End: 2 * q}, {Pitch: 60, Start: q, End: 3 * q}},
		},
		{
			"a short note inside a long one",
			"00 90 3C 40  60 90 43 40  60 80 43 40  60 80 3C 40",
			[]score.Note{{Pitch: 67, Start: q, End: 2 * q}, {Pitch: 60, Start: 0, End: 3 * q}},
		},
		{
			"the same key on two channels",
			"00 90 3C 40  60 91 3C 40  60 81 3C 40  60 80 3C 40",
			[]score.Note{{Pitch: 60, Start: q, End: 2 * q}, {Pitch: 60, Start: 0, End: 3 * q}},
		},
		{
			"a note still sounding ends with its track",
			"00 90 3C 40  81 40 FF 2F 00",
			[]score.Note{{Pitch: 60, Start: 0, End: 2 * q}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := trackNotes(fromHex(t, tt.track))
			if !slices.Equal(got, tt.want) || err != nil {
				t.Errorf("trackNotes() = %v, %v, want %v, nil", got, err, tt.want)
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

func TestReadInvalidFile(t *testing.T) {
	// The header of a format 0 file: one track, 96 ticks per quarter note.
	const header = "4D546864 00000006 0000 0001 0060"
	tests := []struct {
		name, data string
		want       error
	}{
		{"no data", "", errNoHeader},
		{"an AIFF sound", "464F524D 00000006 41494646 0000", errNoHeader},
		{"a header too short", "4D546864 00000004 0000 0001", errNoHeader},
		{"an unknown format", "4D546864 00000006 0003 0000 0060", ErrInvalidFile},
		{"a track missing", header, errEndOfData},
		{"a track cut short", header + "4D54726B 00000008 00903C40", errEndOfData},
		{"an event cut short", header + "4D54726B 00000003 00903C", errEndOfData},
		{"a key above 127", header + "4D54726B 00000008 0090C840 6080C840", score.ErrInvalidNote},
		{"a text of 4 GB", header + "4D54726B 00000008 00FF01 8FFFFFFF7F", errLongNumber},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Read(bytes.NewReader(fromHex(t, tt.data)))
			if !errors.Is(err, ErrInvalidFile) || !errors.Is(err, tt.want) {
				t.Errorf("Read() error = %v, want %v: %v", err, ErrInvalidFile, tt.want)
			}
		})
	}
}

func TestReadTooLarge(t *testing.T) {
	// A file of exactly 16 MB is read, but this one holds no MIDI.
	for size, want := range map[int]error{maxFileSize: errNoHeader, maxFileSize + 1: ErrTooLarge} {
		if _, err := Read(bytes.NewReader(make([]byte, size))); !errors.Is(err, want) {
			t.Errorf("Read() of %d bytes, error = %v, want %v", size, err, want)
		}
	}
}

func TestSplit(t *testing.T) {
	data := fromHex(t, "4D546864 00000008 0002 0002 0060 FFFF"+ // two bytes more than we know
		"4D54726B 00000001 0A"+ // the first track
		"58595A57 00000001 0B"+ // a chunk of an unknown kind
		"4D54726B 00000001 0C"+ // the second track
		"0D") // data after the last track
	division, tracks, err := split(data)
	if got := fmt.Sprintf("%d %X", division, tracks); got != "96 [0A 0C]" || err != nil {
		t.Errorf("split() = %s, %v, want 96 [0A 0C], nil", got, err)
	}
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
		s, err := Read(bytes.NewReader(data))
		if err != nil {
			return
		}
		if _, err := s.Windows(score.Eighth); err != nil && !errors.Is(err, score.ErrTooManyWindows) {
			t.Errorf("Windows() error = %v", err)
		}
	})
}
