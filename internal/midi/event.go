package midi

import (
	"errors"

	"github.com/PiszczaN/FifthPath/internal/score"
)

// The status byte says what an event is. In a channel message the upper
// four bits are its kind and the lower four its channel.
const (
	noteOff         = 0x80
	noteOn          = 0x90
	keyPressure     = 0xA0
	controlChange   = 0xB0
	programChange   = 0xC0
	channelPressure = 0xD0
	pitchBend       = 0xE0
	sysEx           = 0xF0
	sysExEscape     = 0xF7
	meta            = 0xFF
)

var errNoStatus = errors.New("an event has no valid status")

// event is one event of a track.
type event struct {
	delta  score.Tick // ticks since the event before it
	status byte
	data   []byte // of a note: its key, then its velocity
}

// startsNote reports whether e starts a note. A note-on with velocity 0
// ends one instead.
func (e event) startsNote() bool {
	return e.status&0xF0 == noteOn && e.data[1] > 0
}

// endsNote reports whether e ends a note.
func (e event) endsNote() bool {
	kind := e.status & 0xF0
	return kind == noteOff || kind == noteOn && e.data[1] == 0
}

// event reads the next event of a track.
func (c *cursor) event() (event, error) {
	delta, err := c.number()
	if err != nil {
		return event{}, err
	}
	status, err := c.status()
	if err != nil {
		return event{}, err
	}
	size, err := c.dataSize(status)
	if err != nil {
		return event{}, err
	}
	data, err := c.take(size)
	if err != nil {
		return event{}, err
	}
	return event{delta: score.Tick(delta), status: status, data: data}, nil
}

// status reads the status of the next event. A channel message may leave it
// out when it is the same as the last one: a data byte, with its top bit
// clear, then comes in its place. The specification drops the last status
// at a sysex or meta event, but some files still use it, so status keeps it.
func (c *cursor) status() (byte, error) {
	if len(c.rest) > 0 && c.rest[0]&0x80 == 0 {
		return c.running, nil
	}
	b, err := c.take(1)
	if err != nil {
		return 0, err
	}
	if b[0] < sysEx {
		c.running = b[0]
	}
	return b[0], nil
}

// dataSize returns how many data bytes an event with the given status has.
// For a channel message the number is fixed; a sysex or meta event states
// it, so dataSize reads it.
func (c *cursor) dataSize(status byte) (int, error) {
	switch status {
	case sysEx, sysExEscape:
		return c.number()
	case meta:
		if _, err := c.take(1); err != nil { // its type, which we do not need
			return 0, err
		}
		return c.number()
	}
	switch status & 0xF0 {
	case noteOff, noteOn, keyPressure, controlChange, pitchBend:
		return 2, nil
	case programChange, channelPressure:
		return 1, nil
	}
	return 0, errNoStatus
}
