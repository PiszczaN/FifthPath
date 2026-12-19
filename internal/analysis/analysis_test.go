package analysis_test

import (
	"errors"
	"math"
	"testing"

	"github.com/PiszczaN/FifthPath/internal/analysis"
	"github.com/PiszczaN/FifthPath/internal/fifths"
	"github.com/PiszczaN/FifthPath/internal/score"
)

// q is the resolution of the test scores: 480 ticks per quarter note.
const q = 480

// table1 holds the windows of the paper's Table 1: the first four bars of
// Chopin's Prelude in C minor, Op. 28 No. 20, cut into quarter notes. Each
// row counts the pitch classes C, Db, D, Eb, ... B of one window. The
// tests of the package fifths use the same rows.
// Source: the paper cited in the package fifths, published under CC BY 4.0.
var table1 = [][fifths.NumPitchClasses]int{
	{3, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 0},
	{1, 0, 0, 1, 0, 2, 0, 0, 0, 0, 2, 0},
	{0, 0, 1, 1, 0, 1, 0, 4, 0, 0, 0, 1},
	{3, 0, 0, 2, 0, 0, 0, 2, 0, 0, 0, 0},
	{1, 0, 0, 2, 0, 0, 0, 0, 3, 0, 0, 0},
	{0, 3, 0, 0, 0, 2, 0, 0, 1, 0, 0, 0},
	{1, 2, 0, 4, 0, 0, 0, 1, 0, 0, 1, 0},
	{2, 0, 0, 1, 0, 0, 0, 0, 3, 0, 0, 0},
	{0, 0, 2, 0, 0, 1, 0, 2, 0, 0, 0, 1},
	{3, 0, 0, 0, 2, 0, 0, 1, 0, 0, 1, 0},
	{1, 0, 0, 0, 0, 3, 0, 1, 1, 0, 0, 0},
	{3, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0},
	{1, 0, 3, 0, 0, 0, 1, 0, 0, 1, 0, 0},
	{0, 0, 1, 0, 0, 0, 0, 4, 0, 0, 0, 1},
	{1, 0, 3, 0, 0, 0, 1, 0, 0, 1, 0, 1},
	{0, 0, 1, 0, 0, 0, 0, 3, 0, 0, 0, 1},
}

// scoreOf returns a score whose quarter-note windows hold the given
// multiplicities: each count becomes that many notes of the pitch class,
// an octave apart, that fill their window.
func scoreOf(t *testing.T, windows [][fifths.NumPitchClasses]int) score.Score {
	t.Helper()
	var notes []score.Note
	for i, counts := range windows {
		start := score.Tick(i) * q
		for pc, n := range counts {
			for octave := range n {
				notes = append(notes, score.Note{Pitch: 12*(octave+4) + pc, Start: start, End: start + q})
			}
		}
	}
	s, err := score.New(q, notes)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// The golden test, end to end: the notes of Table 1 give the key pair of
// the paper's Fig. 4 and the center that the paper prints. The paper does
// not print the sums; ours come from its formulas. Against the pair C/a,
// the excerpt in C minor comes out as C major: the key pair has to be
// right before the mode can be.
func TestAnalyzeTable1(t *testing.T) {
	s := scoreOf(t, table1)
	eb := fifths.KeyPair{Major: fifths.Eb}
	c := fifths.KeyPair{Major: fifths.C}
	tests := []struct {
		name string
		opts analysis.Options
		key  fifths.KeyPair
		mode fifths.Mode
		sum  float64
	}{
		{"key pair found", analysis.Options{Window: score.Quarter}, eb, fifths.Minor, -3.253},
		{"key pair given", analysis.Options{Window: score.Quarter, KeyPair: &c}, c, fifths.Major, 3.264},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := analysis.Analyze(s, tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			if r.KeyPair != tt.key || r.Mode != tt.mode {
				t.Errorf("got %v, %v; want %v, %v", r.KeyPair, r.Mode, tt.key, tt.mode)
			}
			if sum := r.Coefficients.Sum(); math.Abs(sum-tt.sum) > 0.0005 {
				t.Errorf("sum of coefficients = %.4f, want %.3f", sum, tt.sum)
			}
			if len(r.Trajectory) != len(table1) {
				t.Errorf("got %d points, want %d", len(r.Trajectory), len(table1))
			}
			if math.Abs(r.Center.X+0.096) > 0.0005 || math.Abs(r.Center.Y-0.815) > 0.0005 {
				t.Errorf("center = (%.4f, %.4f), want (-0.096, 0.815)", r.Center.X, r.Center.Y)
			}
		})
	}
}

// A note counts in every window in which it sounds, and so it does in the
// totals that find the key pair: a C held for three quarter notes beside
// two short Bs counts three times against two, which points to C/a.
// Counted once per note, the Bs would win and point to G/e.
func TestAnalyzeCountsHeldNotes(t *testing.T) {
	s, err := score.New(q, []score.Note{
		{Pitch: 60, Start: 0, End: 3 * q},   // C
		{Pitch: 71, Start: 0, End: q / 2},   // B
		{Pitch: 71, Start: q, End: q + q/2}, // B
	})
	if err != nil {
		t.Fatal(err)
	}
	r, err := analysis.Analyze(s, analysis.Options{Window: score.Quarter})
	if err != nil {
		t.Fatal(err)
	}
	if want := (fifths.KeyPair{Major: fifths.C}); r.KeyPair != want {
		t.Errorf("key pair = %v; want %v", r.KeyPair, want)
	}
}

func TestAnalyzeErrors(t *testing.T) {
	piece := scoreOf(t, table1)
	empty := scoreOf(t, nil)
	c := fifths.KeyPair{Major: fifths.C}
	invalid := fifths.KeyPair{Major: 12}
	tests := []struct {
		name string
		s    score.Score
		opts analysis.Options
		want error
	}{
		{"no window length", piece, analysis.Options{}, score.ErrInvalidWindowLength},
		{"invalid key pair", piece, analysis.Options{Window: score.Quarter, KeyPair: &invalid}, analysis.ErrInvalidKeyPair},
		{"no notes, key pair found", empty, analysis.Options{Window: score.Quarter}, analysis.ErrNoNotes},
		{"no notes, key pair given", empty, analysis.Options{Window: score.Quarter, KeyPair: &c}, analysis.ErrNoNotes},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := analysis.Analyze(tt.s, tt.opts); !errors.Is(err, tt.want) {
				t.Errorf("Analyze() error = %v, want %v", err, tt.want)
			}
		})
	}
}
