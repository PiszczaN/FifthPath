package midi

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"

	"gitlab.com/gomidi/midi/v2/smf"

	"github.com/PiszczaN/FifthPath/internal/score"
)

// ErrTimeCode is the error that Read returns for a file timed in SMPTE
// frames: its ticks are fractions of a second, not of a quarter note.
var ErrTimeCode = errors.New("time code timing is not supported")

// A standard MIDI file starts with a 14-byte header. Its last two bytes,
// the division, give the time format: with the top bit clear, the other
// 15 bits are ticks per quarter note; with it set, the file is timed in
// SMPTE frames.
const (
	headerSize   = 14
	timeCodeFlag = 0x8000
)

// drumChannel is MIDI channel 10, counted from 0. In General MIDI its keys
// choose drums, not pitches.
const drumChannel = 9

// Read reads a standard MIDI file from r and returns its notes as a score
// with the resolution of the file. All tracks start at tick 0. Notes on the
// drum channel are skipped, and so are notes that end where they start.
func Read(r io.Reader) (score.Score, error) {
	// The time format is checked before gomidi reads the file: gomidi
	// v2.3.24 panics on SMPTE timing, and MetricTicks.Resolution turns a
	// resolution of 0 into 960.
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(r, header); err != nil {
		return score.Score{}, fmt.Errorf("read MIDI header: %w", err)
	}
	division := binary.BigEndian.Uint16(header[headerSize-2:])
	if division&timeCodeFlag != 0 {
		return score.Score{}, ErrTimeCode
	}
	file, err := smf.ReadFrom(io.MultiReader(bytes.NewReader(header), r))
	if err != nil {
		return score.Score{}, fmt.Errorf("read MIDI file: %w", err)
	}
	var notes []score.Note
	for _, track := range file.Tracks {
		notes = append(notes, trackNotes(track)...)
	}
	return score.New(score.Tick(division), notes)
}

// sounding is a note that has started and not yet ended.
type sounding struct {
	channel, key uint8
	start        score.Tick
}

// trackNotes pairs the starts and ends of the notes in one track. A key
// struck again while it still sounds gives two notes, and its first
// release ends the earlier one. Notes that still sound at the end of the
// track end there.
func trackNotes(track smf.Track) []score.Note {
	var notes []score.Note
	var open []sounding
	var now score.Tick
	for _, ev := range track {
		now += score.Tick(ev.Delta)
		var channel, key, velocity uint8
		switch {
		case ev.Message.GetNoteStart(&channel, &key, &velocity):
			if channel != drumChannel {
				open = append(open, sounding{channel: channel, key: key, start: now})
			}
		case ev.Message.GetNoteEnd(&channel, &key):
			i := slices.IndexFunc(open, func(s sounding) bool {
				return s.channel == channel && s.key == key
			})
			if i >= 0 {
				notes = appendNote(notes, open[i], now)
				open = slices.Delete(open, i, i+1)
			}
		}
	}
	for _, s := range open {
		notes = appendNote(notes, s, now)
	}
	return notes
}

// appendNote ends s at end and appends it to notes, unless the note ends
// where it starts and so never sounds.
func appendNote(notes []score.Note, s sounding, end score.Tick) []score.Note {
	if end == s.start {
		return notes
	}
	return append(notes, score.Note{Pitch: int(s.key), Start: s.start, End: end})
}
