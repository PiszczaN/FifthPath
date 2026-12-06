package fifths

// KeyPair is a pair of relative keys: a major key and the minor key with
// the same key signature, such as C major and A minor. The major tonic
// names the pair; the minor tonic follows from it.
type KeyPair struct {
	Major PitchClass
}

// Minor returns the tonic of the relative minor key, three fifths
// clockwise from the major tonic: A for C, C for Eb.
func (k KeyPair) Minor() PitchClass {
	return atPosition(k.Major.Position() + 3)
}

// ModeAxis returns the major/minor mode axis of k: the main directed axis
// turned 90 degrees clockwise. Its angle is the paper's phi_major/minor.
// The main axis points one fifth counterclockwise of the major tonic, and
// a quarter turn is three fifths, so the mode axis points two fifths
// clockwise of the major tonic: from B to F for the pair Eb/c.
func (k KeyPair) ModeAxis() Axis {
	return Axis{Head: atPosition(k.Major.Position() + 2)}
}
