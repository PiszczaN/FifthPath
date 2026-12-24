package midi

import (
	"errors"
	"fmt"
	"testing"
)

func TestCursorNumber(t *testing.T) {
	tests := []struct {
		data []byte
		want int
		err  error
	}{
		{[]byte{0x00}, 0, nil},
		{[]byte{0x7F}, 127, nil}, // the largest number in one byte
		{[]byte{0x81, 0x00}, 128, nil},
		{[]byte{0x83, 0x60}, 480, nil},
		{[]byte{0xFF, 0xFF, 0xFF, 0x7F}, 1<<28 - 1, nil}, // the largest in four
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF, 0x7F}, 0, errLongNumber},
		{[]byte{0x83}, 0, errEndOfData},
		{nil, 0, errEndOfData},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("% X", tt.data), func(t *testing.T) {
			c := cursor{rest: tt.data}
			got, err := c.number()
			if got != tt.want || !errors.Is(err, tt.err) {
				t.Errorf("number() = %d, %v, want %d, %v", got, err, tt.want, tt.err)
			}
		})
	}
}

func TestCursorChunk(t *testing.T) {
	// Two chunks in a row: the second one starts where the first ends.
	c := cursor{rest: []byte("MThd\x00\x00\x00\x02abMTrk\x00\x00\x00\x01c")}
	for _, want := range []string{"MThd ab", "MTrk c"} {
		kind, data, err := c.chunk()
		if got := kind + " " + string(data); got != want || err != nil {
			t.Errorf("chunk() = %q, %v, want %q, nil", kind, got, want)
		}
	}
}

func TestCursorChunkCutShort(t *testing.T) {
	for _, file := range []string{
		"MTrk\x00\x00",            // ends inside the length
		"MTrk\xFF\xFF\xFF\xFFabc", // claims 4GB, holds three bytes
	} {
		c := cursor{rest: []byte(file)}
		if _, _, err := c.chunk(); !errors.Is(err, errEndOfData) {
			t.Errorf("chunk() of %q, error = %v, want %v", file, err, errEndOfData)
		}
	}
}
