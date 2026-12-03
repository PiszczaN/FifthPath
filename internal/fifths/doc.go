// Package fifths implements the trajectory-of-fifths method, which tells
// whether a piece of tonal music is in a major or a minor key.
//
// The method and its formulas come from T. Łukaszewicz and D. Kania,
// "Trajectory of Fifths in Tonal Mode Detection", IEEE Access, vol. 13,
// pp. 113763-113772, 2025, https://doi.org/10.1109/ACCESS.2025.3584400.
//
// Angles follow the paper: degrees, counted counter-clockwise from the
// positive X axis, with the Y axis pointing up.
package fifths
