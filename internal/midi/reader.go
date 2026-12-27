package midi

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/PiszczaN/FifthPath/internal/score"
)

// ErrInvalidFile is the error that Read wraps when the data is not a whole
// MIDI file.
var ErrInvalidFile = errors.New("invalid MIDI file")

// ErrTimeCode is the error that Read returns for a file timed in SMPTE
// frames: its ticks are fractions of a second, not of a quarter note.
var ErrTimeCode = errors.New("time code timing is not supported")

// ErrTooLarge is the error that Read returns for a file over 16 MB.
var ErrTooLarge = errors.New("files over 16 MB are not supported")

// maxFileSize is 16 MB, far above any real piece. It keeps a wrong file,
// such as a film, out of memory.
const maxFileSize = 16 << 20

var errNoHeader = errors.New("it does not start with a MIDI header")

// The header of a file holds three 16-bit numbers: the format, which is 0,
// 1 or 2, the number of tracks and the division. With the top bit of the
// division clear, the other 15 bits are ticks per quarter note; with it
// set, the file is timed in SMPTE frames.
const (
	headerSize   = 6
	maxFormat    = 2
	timeCodeFlag = 0x8000
)

// drumChannel is MIDI channel 10, counted from 0. In General MIDI its keys
// choose drums, not pitches.
const drumChannel = 9

// Read reads a standard MIDI file from r and returns its notes as a score
// with the resolution of the file. All tracks start at tick 0. Notes on the
// drum channel are skipped, and so are notes that end where they start.
func Read(r io.Reader) (score.Score, error) {
	// One byte over the limit is enough to know that the file is too large.
	data, err := io.ReadAll(io.LimitReader(r, maxFileSize+1))
	if err != nil {
		return score.Score{}, err
	}
	if len(data) > maxFileSize {
		return score.Score{}, ErrTooLarge
	}
	division, tracks, err := split(data)
	if err != nil {
		return score.Score{}, fmt.Errorf("%w: %w", ErrInvalidFile, err)
	}
	if division&timeCodeFlag != 0 {
		return score.Score{}, ErrTimeCode
	}
	var notes []score.Note
	for i, track := range tracks {
		found, err := trackNotes(track)
		if err != nil {
			return score.Score{}, fmt.Errorf("%w: track %d: %w", ErrInvalidFile, i+1, err)
		}
		notes = append(notes, found...)
	}
	s, err := score.New(score.Tick(division), notes)
	if err != nil {
		return score.Score{}, fmt.Errorf("%w: %w", ErrInvalidFile, err)
	}
	return s, nil
}

// split returns the division of a file and the data of its tracks. Chunks
// of other kinds may stand between the tracks and are skipped.
func split(file []byte) (division uint16, tracks [][]byte, err error) {
	c := cursor{rest: file}
	kind, header, err := c.chunk()
	if err != nil || kind != "MThd" || len(header) < headerSize {
		return 0, nil, errNoHeader
	}
	format := binary.BigEndian.Uint16(header)
	count := binary.BigEndian.Uint16(header[2:])
	division = binary.BigEndian.Uint16(header[4:])
	if format > maxFormat {
		return 0, nil, fmt.Errorf("unknown format %d", format)
	}
	for len(tracks) < int(count) {
		kind, data, err := c.chunk()
		if err != nil {
			return 0, nil, fmt.Errorf("track %d: %w", len(tracks)+1, err)
		}
		if kind == "MTrk" {
			tracks = append(tracks, data)
		}
	}
	return division, tracks, nil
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
func trackNotes(track []byte) ([]score.Note, error) {
	var notes []score.Note
	var open []sounding
	var now score.Tick
	c := cursor{rest: track}
	for len(c.rest) > 0 {
		ev, err := c.event()
		if err != nil {
			return nil, err
		}
		now += ev.delta
		channel := ev.status & 0x0F
		switch {
		case ev.startsNote() && channel != drumChannel:
			open = append(open, sounding{channel: channel, key: ev.data[0], start: now})
		case ev.endsNote():
			i := slices.IndexFunc(open, func(s sounding) bool {
				return s.channel == channel && s.key == ev.data[0]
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
	return notes, nil
}

// appendNote ends s at end and appends it to notes, unless the note ends
// where it starts and so never sounds.
func appendNote(notes []score.Note, s sounding, end score.Tick) []score.Note {
	if end == s.start {
		return notes
	}
	return append(notes, score.Note{Pitch: int(s.key), Start: s.start, End: end})
}
