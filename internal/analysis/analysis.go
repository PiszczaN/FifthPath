package analysis

import (
	"errors"
	"fmt"

	"github.com/PiszczaN/FifthPath/internal/fifths"
	"github.com/PiszczaN/FifthPath/internal/score"
)

// The errors that Analyze returns or wraps.
var (
	ErrInvalidKeyPair = errors.New("invalid key pair")
	ErrNoNotes        = errors.New("no notes to analyze")
)

// Options are the choices of an analysis. New fields can join later
// without breaking the code that fills the old ones.
type Options struct {
	// Window is the length of one window.
	Window score.NoteValue
	// KeyPair is the key pair to analyze against. When it is nil, Analyze
	// finds the key pair from the notes.
	KeyPair *fifths.KeyPair
}

// Result is what an analysis finds.
type Result struct {
	KeyPair      fifths.KeyPair      // given, or found from the notes
	Trajectory   fifths.Trajectory   // one point for each window with notes
	Center       fifths.Vector       // the mean of the points
	Coefficients fifths.Coefficients // w1, wn, wc and wm
	Mode         fifths.Mode         // the sign of their sum
}

// Analyze runs the trajectory-of-fifths method on s: it cuts s into
// windows, takes the key pair from opts or finds it, and decides the mode.
// A key pair outside the twelve gives ErrInvalidKeyPair and a score
// without notes ErrNoNotes; a bad window length and a score too long for
// it give the errors of score.Windows.
func Analyze(s score.Score, opts Options) (Result, error) {
	if opts.KeyPair != nil && !opts.KeyPair.Major.Valid() {
		return Result{}, fmt.Errorf("%w: major tonic %d", ErrInvalidKeyPair, opts.KeyPair.Major)
	}
	windows, err := s.Windows(opts.Window)
	if err != nil {
		return Result{}, err
	}
	k, ok := keyPair(windows, opts.KeyPair)
	if !ok {
		return Result{}, ErrNoNotes
	}
	tr := fifths.NewTrajectory(windows)
	center, ok := tr.Center()
	if !ok {
		return Result{}, ErrNoNotes // a key pair was given for no notes
	}
	c, _ := tr.Coefficients(k) // false only for a trajectory without points
	return Result{
		KeyPair:      k,
		Trajectory:   tr,
		Center:       center,
		Coefficients: c,
		Mode:         c.Mode(),
	}, nil
}

// keyPair returns the given key pair or, without one, the key pair of the
// main directed axis of all the windows together. A pitch class counts
// there as the sum of its multiplicities, so a note that sounds in three
// windows counts three times. Without notes there is no main axis; then
// keyPair reports false.
func keyPair(windows [][fifths.NumPitchClasses]int, given *fifths.KeyPair) (fifths.KeyPair, bool) {
	if given != nil {
		return *given, true
	}
	var totals [fifths.NumPitchClasses]int
	for _, counts := range windows {
		for pc, n := range counts {
			totals[pc] += n
		}
	}
	axis, ok := fifths.MainAxis(totals)
	return axis.KeyPair(), ok
}
