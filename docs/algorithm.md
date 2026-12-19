# The algorithm

FifthPath implements the method of T. Łukaszewicz and D. Kania, [Trajectory of Fifths in Tonal Mode Detection](https://doi.org/10.1109/ACCESS.2025.3584400) (IEEE Access, 2025).
This page sums up its steps, names the code of each one and lists the choices that the paper leaves open.
Equation numbers refer to the paper; names such as `alpha` and `Eb` are the ones the code uses.

## Steps

1. **Windows.** `score.Windows` cuts the piece into windows of one note value; the paper uses quarter notes.
   The multiplicity of a pitch class is the number of its notes that sound in a window, so a note counts in every window in which it sounds.
2. **Signature and point.** `fifths.NewSignature` turns the multiplicities of a window into twelve vectors on the circle of fifths, each as long as its multiplicity divided by the largest one.
   Their sum is the characteristic point of the window.
3. **Trajectory and center.** `fifths.NewTrajectory` joins the points of successive windows, and `Center` is their mean (eq. 1).
4. **Key pair.** It is either given or found by `fifths.MainAxis`: of the twelve directed axes, the one with the most notes on its right compared with its left.
   The major tonic lies one fifth clockwise of the axis, and its relative minor completes the pair.
5. **Angles.** The mode axis is the main axis turned 90 degrees clockwise, and `alpha` is the angle of a point from it (eq. 4).
   The major quadrant is 0 < alpha < 90 degrees, the minor quadrant -90 < alpha < 0.
6. **Mode.** The coefficients w1, wn and wc map the alpha of the first point, the last point and the center to [-1, 1] (eq. 5), and wm maps the share of points in the major quadrant (eqs. 3 and 6).
   The sign of their sum is the mode: major, minor or undecided (eq. 7).

`analysis.Analyze` runs the steps in this order.

## Choices the paper leaves open

- A window without notes adds no point to the trajectory.
- To find the key pair of a whole piece, a pitch class counts as the sum of its multiplicities over all windows, so a note held for three windows counts three times.
  The key pair can therefore change with the window length; the old FifthPath counted each note once.
- A tie between axes goes to the first one, scanning clockwise from C.
  It is the only rule that does not move with a transposition: a lone C gives the pair Ab/f, but a lone G gives G/e, not Eb/c.
  Only a few notes, such as a single one, can tie; Table 1 has a clear winner.
- A point at the origin, such as the point of a diminished seventh chord, has alpha 0, so w is 0, and lies in neither quadrant.
  The paper says this only of the center.
- A point on a quadrant boundary (alpha 0, 90 or -90) lies in neither quadrant, and without points in either quadrant m is 0.5, so wm is 0.
- `alpha` lies in (-180, 180], so a point opposite the mode axis has alpha 180 and w 1.
- Sums of unit vectors miss exact values by about 1e-14, so a margin of 1e-9 decides wherever a value is sorted at a threshold.
  A point shorter than that is at the origin, an alpha that close to 0, 90 or -90 is on a boundary, an alpha that close to -180 is 180, and a sum of coefficients that close to 0 is undecided.

## Checked against the paper

The tests rebuild the paper's Table 1, the first four bars of Chopin's Prelude in C minor, Op. 28 No. 20, in quarter-note windows.
They match the values that the paper prints: the first point at C with length 1.58, the first chord's axis from D to Ab with the pair Eb/c and alpha -30, the center (-0.096, 0.815) at 96.7 degrees and the excerpt's axis from D to Ab.
The paper does not print the coefficients of this excerpt; ours are w1 = -1, wn = -1, wc = -0.776 and wm = -0.476, so their sum is -3.253 and the mode is minor.
