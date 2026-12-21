package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gomidi "gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/smf"
)

// cadence writes a MIDI file of three chords, a quarter note each: C major,
// G major and C major again. It returns the path of the file.
func cadence(t *testing.T) string {
	t.Helper()
	var track smf.Track
	for _, chord := range [][]uint8{{60, 64, 67}, {55, 59, 62}, {60, 64, 67}} {
		for _, key := range chord {
			track.Add(0, gomidi.NoteOn(0, key, 100))
		}
		track.Add(480, gomidi.NoteOff(0, chord[0]))
		for _, key := range chord[1:] {
			track.Add(0, gomidi.NoteOff(0, key))
		}
	}
	track.Close(0)
	s := smf.New()
	s.TimeFormat = smf.MetricTicks(480)
	if err := s.Add(track); err != nil {
		t.Fatal(err)
	}
	data, err := s.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "cadence.mid")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// The cadence is in C major. Against the pair F/d, the same chords come
// out as D minor: the key pair has to be right before the mode can be.
func TestRun(t *testing.T) {
	path := cadence(t)
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"key pair found", []string{path}, "" +
			"Key pair        C/a\n" +
			"Points          3\n" +
			"Center          1.533, 1.077\n" +
			"w1, wn, wc, wm  0.500, 0.500, 0.170, 0.556\n" +
			"Sum             1.726\n" +
			"Mode            C major\n"},
		{"key pair given", []string{"-key", "F", path}, "" +
			"Key pair        F/d\n" +
			"Points          3\n" +
			"Center          1.533, 1.077\n" +
			"w1, wn, wc, wm  -0.500, -0.500, -0.830, -1.000\n" +
			"Sum             -2.830\n" +
			"Mode            D minor\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code %d. stderr %q", code, stderr.String())
			}
			if got := stdout.String(); got != tt.want {
				t.Errorf("stdout:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

// Help is not an error, but like the errors it writes only to stderr.
func TestRunErrors(t *testing.T) {
	path := cadence(t)
	tests := []struct {
		name   string
		args   []string
		code   int
		stderr string
	}{
		{"help", []string{"-h"}, 0, "usage:"},
		{"no file", nil, 2, "usage:"},
		{"two files", []string{path, path}, 2, "usage:"},
		{"unknown flag", []string{"-x", path}, 2, "flag provided but not defined: -x"},
		{"unknown window length", []string{"-window", "long", path}, 2, `unknown window length "long"`},
		{"sharp tonic", []string{"-key", "F#", path}, 2, `unknown tonic "F#"`},
		{"missing file", []string{"missing.mid"}, 1, "missing.mid"},
		{"not a MIDI file", []string{"main.go"}, 1, "read main.go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.code || !strings.Contains(stderr.String(), tt.stderr) {
				t.Errorf("exit code %d, stderr %q; want %d and %q in it", code, stderr.String(), tt.code, tt.stderr)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout %q, want nothing", stdout.String())
			}
		})
	}
}
