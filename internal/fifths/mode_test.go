package fifths

import "testing"

func TestModeString(t *testing.T) {
	tests := []struct {
		m    Mode
		want string
	}{
		{Minor, "minor"},
		{Undecided, "undecided"},
		{Major, "major"},
		{Mode(2), "Mode(2)"},
	}
	for _, tt := range tests {
		if got := tt.m.String(); got != tt.want {
			t.Errorf("String() = %q, want %q", got, tt.want)
		}
	}
}

func TestCoefficientsSum(t *testing.T) {
	c := Coefficients{First: 1, Last: -0.5, Center: 0.25, Quadrants: -0.125}
	if got := c.Sum(); got != 0.625 {
		t.Errorf("Sum() = %v, want 0.625", got)
	}
}

func TestCoefficientsMode(t *testing.T) {
	tests := []struct {
		name string
		c    Coefficients
		want Mode
	}{
		{"all major", Coefficients{1, 1, 1, 1}, Major},
		{"all minor", Coefficients{-1, -1, -1, -1}, Minor},
		{"more major", Coefficients{1, -1, 0.5, -0.25}, Major},
		{"a tie", Coefficients{First: 1, Last: -1}, Undecided},
		{"no votes", Coefficients{}, Undecided},
	}
	for _, tt := range tests {
		if got := tt.c.Mode(); got != tt.want {
			t.Errorf("%s: Mode() = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// A trajectory along the mode axis leans to neither mode: its coefficients
// add up to 0, give or take rounding, for every key pair.
func TestModeAlongTheModeAxis(t *testing.T) {
	for p := C; p <= B; p++ {
		k := KeyPair{Major: p}
		var counts [NumPitchClasses]int
		counts[k.ModeAxis().Head] = 1
		c, _ := NewTrajectory([][NumPitchClasses]int{counts, counts}).Coefficients(k)
		if got := c.Mode(); got != Undecided {
			t.Errorf("%v: Mode() = %v, want undecided (sum %v)", p, got, c.Sum())
		}
	}
}

// Table 1 is the start of Chopin's Prelude in C minor, Op. 28 No. 20.
func TestModeOfTable1(t *testing.T) {
	c, ok := NewTrajectory(table1).Coefficients(KeyPair{Major: Eb})
	if !ok {
		t.Fatal("Coefficients reported a trajectory without points")
	}
	if got := c.Mode(); got != Minor {
		t.Errorf("Mode() = %v, want minor (sum %v)", got, c.Sum())
	}
}
