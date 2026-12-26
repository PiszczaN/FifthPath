package midi

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// fromHex returns the bytes written in s, such as "60 91 3C 40".
func fromHex(tb testing.TB, s string) []byte {
	tb.Helper()
	data, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		tb.Fatal(err)
	}
	return data
}

func TestCursorEvent(t *testing.T) {
	// The rows are the events of one track. One cursor reads them all,
	// because it has to remember the last status. The event we want is
	// written as its delta, its status and its data.
	tests := []struct {
		name, data, want string
	}{
		{"program change", "00 C0 05", "0 C0 [05]"},
		{"channel pressure", "00 D0 5A", "0 D0 [5A]"},
		{"note-on", "60 91 3C 40", "96 91 [3C 40]"},
		{"status left out", "83 60 3C 00", "480 91 [3C 00]"},
		{"text", "00 FF 01 02 68 69", "0 FF [68 69]"},
		{"sysex", "00 F0 02 7E F7", "0 F0 [7E F7]"},
		{"sysex escape", "00 F7 01 F8", "0 F7 [F8]"},
		{"status left out again", "00 40 40", "0 91 [40 40]"},
		{"note-off", "00 8F 3C 40", "0 8F [3C 40]"},
		{"key pressure", "00 A0 3C 0A", "0 A0 [3C 0A]"},
		{"pedal", "00 B0 40 7F", "0 B0 [40 7F]"},
		{"pitch bend", "00 E0 00 40", "0 E0 [00 40]"},
		{"end of track", "00 FF 2F 00", "0 FF []"},
	}
	var c cursor
	for _, tt := range tests {
		c.rest = fromHex(t, tt.data)
		ev, err := c.event()
		got := fmt.Sprintf("%d %X [% X]", ev.delta, ev.status, ev.data)
		if got != tt.want || err != nil {
			t.Errorf("%s: event() = %s, %v, want %s, nil", tt.name, got, err, tt.want)
		}
	}
}

func TestCursorEventRejects(t *testing.T) {
	tests := []struct {
		name, data string
		want       error
	}{
		{"no status to repeat", "00 3C 40", errNoStatus},
		{"a status not allowed in files", "00 F8", errNoStatus},
		{"ends after the delta", "00", errEndOfData},
		{"ends inside the data", "00 90 3C", errEndOfData},
		{"a meta event without a type", "00 FF", errEndOfData},
		{"a sysex event longer than the track", "00 F0 02 7E", errEndOfData},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := cursor{rest: fromHex(t, tt.data)}
			if _, err := c.event(); !errors.Is(err, tt.want) {
				t.Errorf("event() error = %v, want %v", err, tt.want)
			}
		})
	}
}
