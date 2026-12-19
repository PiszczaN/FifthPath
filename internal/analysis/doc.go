// Package analysis runs the trajectory-of-fifths method on a score: it
// cuts the score into windows, finds the key pair unless it is given, and
// decides between major and minor. It joins the packages score and fifths
// and knows nothing about files or the user interface.
package analysis
