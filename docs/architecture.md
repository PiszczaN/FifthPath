# Architecture

The domain code lives in `internal/` and knows nothing about Wails or the user interface, so it can be tested on its own.
Each package has one reason to change:

| Package | What it holds |
| --- | --- |
| `fifths` | The paper's method: pitch classes, signatures, trajectories, axes, coefficients and the mode |
| `score` | Notes in musical time and the windows they are cut into |
| `midi` | The reader of standard MIDI files |
| `analysis` | The steps in order, from a score to a result |

```mermaid
flowchart LR
    midi --> score
    analysis --> score
    analysis --> fifths
    score --> fifths
```

An arrow means "imports".
`fifths` imports none of the others, so its tests need nothing but the paper.
The command-line tool in `cmd/fifthpath-cli` imports all four: it reads a file with `midi` and analyzes it with `analysis`.

## Reading MIDI files

The parser is our own, for the reasons in [ADR 0004](adr/0004-read-midi-files-with-our-own-parser.md).

`midi.Read` cuts a file into tracks, reads the events of each track and pairs them into notes:

- All tracks start at tick 0, also in a format 2 file, whose tracks are independent patterns.
- Notes on channel 10, the drum channel of General MIDI, are skipped: their keys choose drums, not pitches.
- A note that ends where it starts is skipped, because it never sounds.
- A key struck again while it still sounds gives two notes, and its first release ends the earlier one.
- A note that still sounds at the end of its track ends there.
- Chunks of unknown kinds and data after the last track are skipped.
- A file timed in SMPTE frames gives `ErrTimeCode`.
- A file with a fault, such as a track cut short, gives `ErrInvalidFile` with the cause inside.
- Tempo, time signature, velocity and instruments are not read: windows are note values, so the analysis needs none of them.

## Limits for broken files

`score.Windows` refuses a score that needs more than `MaxWindows` windows (`1 << 18`, eighth notes for over 36 hours at 60 quarter notes a minute) with `ErrTooManyWindows`.
Without the limit, a broken file of 62 bytes asked for about 200 GB, and a Go program that runs out of memory stops with a fatal error that `recover` cannot catch.

`midi.Read` refuses a file over 16 MB with `ErrTooLarge`.
It compares every length in the file with the bytes that are left, so a false length costs no memory.

`FuzzRead` feeds both functions with broken files.
