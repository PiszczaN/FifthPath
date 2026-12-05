package fifths

import (
	"testing"
)

// table1 holds the windows of the paper's Table 1: the first four bars of
// Chopin's Prelude in C minor, Op. 28 No. 20, cut into quarter notes. Each
// row counts the pitch classes C, Db, D, Eb, ... B of one window.
// Source: the paper cited in doc.go, published under CC BY 4.0.
var table1 = [][NumPitchClasses]int{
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

// The golden test: our trajectory of Table 1 must give the numbers that
// the paper prints, rounded the way the paper rounds them.
func TestTrajectoryOfTable1(t *testing.T) {
	tr := NewTrajectory(table1)
	if len(tr) != len(table1) {
		t.Fatalf("got %d points, want %d", len(tr), len(table1))
	}
	center, ok := tr.Center()
	if !ok {
		t.Fatal("Center reported a trajectory without points")
	}
	// The paper: center (-0.096, 0.815), angle 96.7 degrees.
	assertNear(t, "center X", center.X, -0.096, 0.0005)
	assertNear(t, "center Y", center.Y, 0.815, 0.0005)
	assertNear(t, "center angle", center.Angle(), 96.7, 0.05)
}

func TestNewTrajectorySkipsEmptyWindows(t *testing.T) {
	windows := [][NumPitchClasses]int{firstWindow, {}, {G: 1}}
	tr := NewTrajectory(windows)
	if len(tr) != 2 {
		t.Fatalf("got %d points, want 2", len(tr))
	}
	assertVector(t, tr[1], G.Direction())
}

func TestTrajectoryCenter(t *testing.T) {
	tr := Trajectory{{X: 1, Y: 2}, {X: 3, Y: 4}}
	center, ok := tr.Center()
	if !ok {
		t.Fatal("Center reported a trajectory without points")
	}
	assertVector(t, center, Vector{2, 3})
}

func TestCenterOfAnEmptyTrajectory(t *testing.T) {
	if _, ok := NewTrajectory(nil).Center(); ok {
		t.Error("Center reported ok for a trajectory without points")
	}
}
