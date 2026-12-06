package fifths

// Axis is a directed axis of the circle of fifths: a diameter through two
// opposite pitch classes that points toward Head. Looking along it, the
// five pitch classes clockwise from Head lie on its right and the five
// counterclockwise from Head on its left.
type Axis struct {
	Head PitchClass
}

// MainAxis returns the main directed axis of a window or a whole piece in
// which pitch class p sounds counts[p] times: of the twelve directed axes,
// the one with the most notes on its right compared with its left. The
// paper weighs the sides with the vector lengths of the signature; those
// are the counts divided by the largest count, so the same axis wins, and
// whole numbers keep ties exact. A tie goes to the first axis, scanning
// heads clockwise from C.
//
// Without notes there is no main axis; then MainAxis reports false.
func MainAxis(counts [NumPitchClasses]int) (Axis, bool) {
	if counts == [NumPitchClasses]int{} {
		return Axis{}, false
	}
	best := Axis{Head: C}
	for pos := 1; pos < NumPitchClasses; pos++ {
		a := Axis{Head: atPosition(pos)}
		if a.balance(counts) > best.balance(counts) {
			best = a
		}
	}
	return best, true
}

// balance returns the counts on the right of a minus the counts on its
// left. The two pitch classes on the axis lie on neither side.
func (a Axis) balance(counts [NumPitchClasses]int) int {
	head := a.Head.Position()
	sum := 0
	for step := 1; step < NumPitchClasses/2; step++ {
		sum += counts[atPosition(head+step)] - counts[atPosition(head-step)]
	}
	return sum
}

// Angle returns the direction of a in degrees, in the range (-180, 180]:
// the angle of its head.
func (a Axis) Angle() float64 {
	return a.Head.Angle()
}

// KeyPair returns the pair of relative keys that a points to: the major
// tonic lies one fifth (30 degrees) clockwise from Head.
func (a Axis) KeyPair() KeyPair {
	return KeyPair{Major: atPosition(a.Head.Position() + 1)}
}
