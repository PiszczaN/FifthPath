package fifths

import "slices"

// Signature is the signature of fifths of one window: for each pitch class,
// the length of its vector, from 0 to 1. Index it with a pitch class: s[G].
type Signature [NumPitchClasses]float64

// NewSignature returns the signature of a window in which pitch class p
// sounds counts[p] times (the paper calls this its multiplicity). Each
// vector is as long as its count divided by the largest count, so the most
// frequent pitch class gets length 1. Counts must not be negative.
//
// A window without notes has no signature; then NewSignature reports false.
func NewSignature(counts [NumPitchClasses]int) (Signature, bool) {
	most := slices.Max(counts[:])
	if most == 0 {
		return Signature{}, false
	}
	var s Signature
	for p, n := range counts {
		s[p] = float64(n) / float64(most)
	}
	return s, true
}

// Point returns the characteristic point of s: the sum of the vectors of
// all twelve pitch classes.
func (s Signature) Point() Vector {
	var sum Vector // starts as the zero value: X and Y are 0
	for p, length := range s {
		sum = sum.Add(PitchClass(p).Direction().Scale(length))
	}
	return sum
}
