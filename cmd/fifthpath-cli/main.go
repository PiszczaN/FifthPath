// Command fifthpath-cli analyzes a standard MIDI file and prints its key
// pair, the four mode coefficients and the mode.
//
// Usage:
//
//	fifthpath-cli [-window length] [-key tonic] file.mid
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/PiszczaN/FifthPath/internal/analysis"
	"github.com/PiszczaN/FifthPath/internal/fifths"
	"github.com/PiszczaN/FifthPath/internal/midi"
	"github.com/PiszczaN/FifthPath/internal/score"
)

// windowLengths maps the names that -window accepts to note values.
var windowLengths = map[string]score.NoteValue{
	"eighth":          score.Eighth,
	"quarter":         score.Quarter,
	"half":            score.Half,
	"whole":           score.Whole,
	"double-whole":    score.DoubleWhole,
	"quadruple-whole": score.QuadrupleWhole,
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run does the work of main and returns the exit code: 0 on success, 1 when
// the file cannot be analyzed and 2 when the command line is wrong.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fifthpath-cli", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		printErr(stderr, "usage: fifthpath-cli [-window length] [-key tonic] file.mid")
		fs.PrintDefaults()
	}
	window := fs.String("window", "quarter", "window `length`: eighth, quarter, half, whole, double-whole or quadruple-whole")
	key := fs.String("key", "", "major `tonic` of the key pair, such as Eb for Eb/c; found from the notes when not given")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	opts, err := options(*window, *key)
	if err != nil {
		printErr(stderr, err)
		return 2
	}
	r, err := analyzeFile(fs.Arg(0), opts)
	if err != nil {
		printErr(stderr, err)
		return 1
	}
	if _, err := io.WriteString(stdout, report(r)); err != nil {
		printErr(stderr, err)
		return 1
	}
	return 0
}

// printErr prints a message for the user on stderr. When even that fails,
// nobody is left to tell, so the error of the write is dropped.
func printErr(stdErr io.Writer, msg any) {
	_, _ = fmt.Fprintln(stdErr, msg)
}

// options turns the values of -window and -key into analysis options.
func options(window, key string) (analysis.Options, error) {
	length, ok := windowLengths[window]
	if !ok {
		return analysis.Options{}, fmt.Errorf("unknown window length %q", window)
	}
	opts := analysis.Options{Window: length}
	if key != "" {
		tonic, ok := pitchClass(key)
		if !ok {
			return analysis.Options{}, fmt.Errorf("unknown tonic %q: use a name such as C, Eb or Gb", key)
		}
		opts.KeyPair = &fifths.KeyPair{Major: tonic}
	}
	return opts, nil
}

// pitchClass returns the pitch class that has the given name, the way
// fifths.PitchClass names it.
func pitchClass(name string) (fifths.PitchClass, bool) {
	for i := range fifths.NumPitchClasses {
		if p := fifths.PitchClass(i); p.String() == name {
			return p, true
		}
	}
	return 0, false
}

// analyzeFile reads the MIDI file at path and analyzes its notes.
func analyzeFile(path string, opts analysis.Options) (analysis.Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return analysis.Result{}, err
	}
	defer f.Close() //nolint:errcheck // the file is only read, so closing it cannot lose data
	s, err := midi.Read(bufio.NewReader(f))
	if err != nil {
		return analysis.Result{}, fmt.Errorf("read %s: %w", path, err)
	}
	r, err := analysis.Analyze(s, opts)
	if err != nil {
		return analysis.Result{}, fmt.Errorf("analyze %s: %w", path, err)
	}
	return r, nil
}

// report returns r as text for a person to read, one value per line.
func report(r analysis.Result) string {
	k := r.KeyPair
	c := r.Coefficients
	var b strings.Builder
	fmt.Fprintf(&b, "%-16s%v/%s\n", "Key pair", k.Major, strings.ToLower(k.Minor().String()))
	fmt.Fprintf(&b, "%-16s%d\n", "Points", len(r.Trajectory))
	fmt.Fprintf(&b, "%-16s%.3f, %.3f\n", "Center", r.Center.X, r.Center.Y)
	fmt.Fprintf(&b, "%-16s%.3f, %.3f, %.3f, %.3f\n", "w1, wn, wc, wm", c.First, c.Last, c.Center, c.Quadrants)
	fmt.Fprintf(&b, "%-16s%.3f\n", "Sum", c.Sum())
	fmt.Fprintf(&b, "%-16s%s\n", "Mode", modeName(r))
	return b.String()
}

// modeName names the key that the mode of r points to, such as "C minor".
func modeName(r analysis.Result) string {
	switch r.Mode {
	case fifths.Major:
		return r.KeyPair.Major.String() + " major"
	case fifths.Minor:
		return r.KeyPair.Minor().String() + " minor"
	}
	return "undecided"
}
