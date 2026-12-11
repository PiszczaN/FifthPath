// Package score holds the notes of a piece in musical time: when each note
// starts and ends, counted in ticks. It knows no file formats; a reader of
// a format builds a Score with New.
//
// Pitches are MIDI note numbers, the usual way to number the keys of a
// piano: 60 is middle C, and each step up is one semitone.
package score
