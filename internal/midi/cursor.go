package midi

import (
	"encoding/binary"
	"errors"
)

// The errors of a cursor.
var (
	errEndOfData  = errors.New("the data ends too early")
	errLongNumber = errors.New("a number is longer than four bytes")
)

// maxNumberSize is the most bytes that a variable-length number may take.
const maxNumberSize = 4

// cursor reads the bytes of a file, or of a part of it, from the first to
// the last. It hands out pieces of the data it was given, so a length that
// the file only claims never costs any memory.
type cursor struct {
	rest    []byte // the bytes not read yet
	running byte   // the status of the last channel message
}

// take returns the next n bytes and moves past them.
func (c *cursor) take(n int) ([]byte, error) {
	if n > len(c.rest) {
		return nil, errEndOfData
	}
	taken := c.rest[:n]
	c.rest = c.rest[n:]
	return taken, nil
}

// number reads a variable-length number: seven bits in every byte, the
// highest first. The top bit of a byte says that another one follows.
func (c *cursor) number() (int, error) {
	n := 0
	for range maxNumberSize {
		b, err := c.take(1)
		if err != nil {
			return 0, err
		}
		n = n<<7 | int(b[0]&0x7F)
		if b[0]&0x80 == 0 {
			return n, nil
		}
	}
	return 0, errLongNumber
}

// chunk reads the next chunk: four letters that name its kind, the length
// of its data in four bytes, and the data.
func (c *cursor) chunk() (kind string, data []byte, err error) {
	header, err := c.take(8)
	if err != nil {
		return "", nil, err
	}
	length := binary.BigEndian.Uint32(header[4:])
	data, err = c.take(int(length))
	if err != nil {
		return "", nil, err
	}
	return string(header[:4]), data, nil
}
