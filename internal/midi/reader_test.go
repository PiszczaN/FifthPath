package midi

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/PiszczaN/FifthPath/internal/fifths"
	"github.com/PiszczaN/FifthPath/internal/score"
)

// q is a quarter note in the test files: 96 ticks, which is 60 in hex.
const q = 96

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

// The MIDI  specification prints the same music as two files: in format 0,
// with everything in one track, and in format 1, with the tempo and each
// of the three channels in a track of its own.
const (
	exampleFormat0 = "4D546864 00000006 0000 0001 0060" +
		"4D54726B 0000003B" +
		"00 FF580404021808  00 FF510307A120" + // time signature and tempo
		"00 C005  00 C12E  00 C246" + // instruments
		"00 923060  00 3C60" + // two Cs start
		"60 914340" + // a G joins them after a quarter note
		"60 904C20" + // and an E after one more
		"8140 823040  00 3C40  00 814340  00 804C40" + // all four end
		"00 FF2F00"
	exampleFormat1 = "4D546864 00000006 0001 0004 0060" +
		"4D54726B 00000014  00 FF580404021808  00 FF510307A120  8300 FF2F00" + // the tempo
		"4D54726B 00000010  00 C005  8140 904C20  8140 4C00  00 FF2F00" + // the E
		"4D54726B 0000000F  00 C12E  60 914340  8220 4300  00 FF2F00" + // the G
		"4D54726B 00000015  00 C246  00 923060  00 3C60  8300 3000  00 3C00  00 FF2F00" // the Cs
)

func TestRead(t *testing.T) {
	want := [][fifths.NumPitchClasses]int{
		{fifths.C: 2},
		{fifths.C: 2, fifths.G: 1},
		{fifths.C: 2, fifths.G: 1, fifths.E: 1},
		{fifths.C: 2, fifths.G: 1, fifths.E: 1},
	}
	tests := []struct {
		name, data string
	}{
		{"format 0", exampleFormat0},
		{"format 1", exampleFormat1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Read(bytes.NewReader(fromHex(t, tt.data)))
			if err != nil {
				t.Fatal(err)
			}
			got, err := s.Windows(score.Quarter)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, want) {
				t.Errorf("Windows() = %v, want %v", got, want)
			}
		})
	}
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
		{"a resolution of 0", "4D546864 00000006 0000 0000 0000", score.ErrInvalidResolution},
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

func TestReadTimeCode(t *testing.T) {
	// E7 28 as the division: 25 frames a second, 40 ticks in each.
	data := fromHex(t, "4D546864 00000006 0000 0000 E728")
	if _, err := Read(bytes.NewReader(data)); !errors.Is(err, ErrTimeCode) {
		t.Errorf("Read() error = %v, want %v", err, ErrTimeCode)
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
	seeds := []string{
		exampleFormat0,
		exampleFormat1,
		// At resolution 1 this note lasts over two million quarter notes.
		"4D546864 00000006 0000 0001 0001  4D54726B 0000000A  00 903C40  FFFF7F 803C40",
		"4D546864 00000006 0000 0000 E728", // SMPTE timing
	}
	for _, seed := range seeds {
		f.Add(fromHex(f, seed))
	}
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
