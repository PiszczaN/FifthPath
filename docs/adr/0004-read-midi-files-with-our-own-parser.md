---
status: accepted
date: 2026-12-23
---

# Read MIDI files with our own parser

## Context and Problem Statement

The app opens files from anywhere, so a MIDI file can be damaged or hostile.
Our first reader used gomidi 2.3.24, the usual Go library for MIDI, and tests with such files showed three problems:

* it reserves the memory that a length in the file claims, so a file of 32 bytes asks for almost 4 GB;
* it fills an event that is cut short with zeros and accepts a file with missing tracks, without an error;
* it panics on a file timed in SMPTE frames.

The analysis needs only a small part of a file: its resolution, and when each key starts and ends.
What should read it?

## Considered Options

* gomidi, with a check of the file in front of it
* Another Go library, such as go-audio/midi
* Our own parser

## Decision Outcome

Chosen option: "Our own parser", because the part of the format that we need fits in about 320 lines of Go.
A check in front of gomidi would have to read every event itself, so it would already be most of a parser.
go-audio/midi, the most used library after gomidi, is archived and points its readers to gomidi, and the others have even fewer users (checked in December 2026).

### Consequences

* Good, because every length is compared with the bytes that are left, so a false length costs no memory.
* Good, because a damaged file gives an error that names the problem, not a result made from wrong notes.
* Good, because the fuzz test no longer skips any input, and the project has one less dependency.
* Bad, because we maintain the parser ourselves.
* Bad, because some damaged files that gomidi accepted are now refused.
* Neutral, because gomidi can also write files and read MIDI keyboards; if the app needs that one day, we will look at it again.
