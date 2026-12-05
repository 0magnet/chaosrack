package synth

import (
	"strconv"
	"strings"
)

// Steps is a drum pattern: one step of step beats for each character,
// x a note at pitch, X an accented one, anything else a rest.
//
//	Steps("x...x...x...x...", 36, 0.25) // four on the floor, in sixteenths
func Steps(pattern string, pitch, step float64) []Note {
	var out []Note
	for i, c := range pattern {
		switch c {
		case 'x':
			out = append(out, Note{At: float64(i) * step, Len: step, Pitch: pitch, Vel: 0.7})
		case 'X':
			out = append(out, Note{At: float64(i) * step, Len: step, Pitch: pitch, Vel: 1})
		}
	}
	return out
}

// Melody is notes by name, one step of step beats each, split by spaces: a
// letter, an optional # or b, and an octave, as c4 (middle C), eb2, f#3.
// A . rests and a - holds the note before it a step longer. A name that is
// not a note is skipped.
//
//	Melody("c2 . c3 . eb2 - g2 bb2", 0.5)
func Melody(spec string, step float64) []Note {
	var out []Note
	for i, tok := range strings.Fields(spec) {
		switch tok {
		case ".":
			continue
		case "-":
			if len(out) > 0 {
				out[len(out)-1].Len += step
			}
			continue
		}
		if p, ok := Pitch(tok); ok {
			out = append(out, Note{At: float64(i) * step, Len: step, Pitch: p, Vel: 0.8})
		}
	}
	return out
}

// Pitch is the MIDI note number of a note name such as c4, eb2 or f#3.
func Pitch(name string) (float64, bool) {
	name = strings.ToLower(name)
	if len(name) < 2 {
		return 0, false
	}
	semis := map[byte]int{'c': 0, 'd': 2, 'e': 4, 'f': 5, 'g': 7, 'a': 9, 'b': 11}
	s, ok := semis[name[0]]
	if !ok {
		return 0, false
	}
	rest := name[1:]
	switch rest[0] {
	case '#':
		s++
		rest = rest[1:]
	case 'b':
		if len(rest) > 1 {
			s--
			rest = rest[1:]
		}
	}
	oct, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	return float64((oct+1)*12 + s), true
}

// Kick is a bass drum: a sine bent down from two octaves up.
func Kick() Patch {
	return Patch{
		Osc:   []Osc{{Wave: Sine, Level: 1}},
		Amp:   ADSR{A: 0.001, D: 0.35, S: 0},
		Sweep: 24, SweepTime: 0.12, Gain: 1.4,
	}
}

// Snare is a snare drum: a short tone under band-passed noise.
func Snare() Patch {
	return Patch{
		Osc:    []Osc{{Wave: Noise, Level: 0.8}, {Wave: Triangle, Level: 0.5}},
		Amp:    ADSR{A: 0.001, D: 0.18, S: 0},
		Filter: Filter{Mode: BandPass, Cutoff: 1800, Resonance: 0.3},
		Sweep:  7, SweepTime: 0.05, Gain: 1.2,
	}
}

// Hat is a closed hi-hat: a click of high-passed noise.
func Hat() Patch {
	return Patch{
		Osc:    []Osc{{Wave: Noise, Level: 1}},
		Amp:    ADSR{A: 0.001, D: 0.05, S: 0},
		Filter: Filter{Mode: HighPass, Cutoff: 7000, Resonance: 0.2},
		Gain:   0.5, Pan: 0.3,
	}
}

// Bass is a resonant saw bass whose filter snaps open on each note.
func Bass() Patch {
	return Patch{
		Osc:       []Osc{{Wave: Saw, Level: 0.7}, {Wave: Square, Level: 0.4, Semitones: -12}},
		Amp:       ADSR{A: 0.003, D: 0.2, S: 0.6, R: 0.08},
		Filter:    Filter{Mode: LowPass, Cutoff: 220, Resonance: 0.7, Env: 3.5, KeyTrack: 0.5},
		FilterEnv: ADSR{A: 0.001, D: 0.18, S: 0.1, R: 0.1},
	}
}

// Lead is two detuned saws through a low pass, for a melody.
func Lead() Patch {
	return Patch{
		Osc:       []Osc{{Wave: Saw, Level: 0.5}, {Wave: Saw, Level: 0.5, Semitones: 0.12}},
		Amp:       ADSR{A: 0.01, D: 0.3, S: 0.7, R: 0.25},
		Filter:    Filter{Mode: LowPass, Cutoff: 1200, Resonance: 0.4, Env: 2, KeyTrack: 1},
		FilterEnv: ADSR{A: 0.02, D: 0.4, S: 0.3, R: 0.3},
		Gain:      0.6,
	}
}

// Pad is slow, wide detuned saws and a triangle, for chords.
func Pad() Patch {
	return Patch{
		Osc: []Osc{
			{Wave: Saw, Level: 0.35, Semitones: -0.1},
			{Wave: Saw, Level: 0.35, Semitones: 0.1},
			{Wave: Triangle, Level: 0.4, Semitones: 12},
		},
		Amp:       ADSR{A: 0.8, D: 1, S: 0.8, R: 1.5},
		Filter:    Filter{Mode: LowPass, Cutoff: 900, Resonance: 0.2, Env: 1},
		FilterEnv: ADSR{A: 1.5, D: 2, S: 0.5, R: 1.5},
		Gain:      0.45,
	}
}

// Pluck is a short bright note that dies away, for arpeggios.
func Pluck() Patch {
	return Patch{
		Osc:       []Osc{{Wave: Square, Level: 0.5}, {Wave: Saw, Level: 0.4, Semitones: 12}},
		Amp:       ADSR{A: 0.001, D: 0.3, S: 0, R: 0.1},
		Filter:    Filter{Mode: LowPass, Cutoff: 600, Resonance: 0.5, Env: 4, KeyTrack: 1},
		FilterEnv: ADSR{A: 0.001, D: 0.15, S: 0},
		Gain:      0.6,
	}
}
