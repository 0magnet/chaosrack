package keysynth

import "math"

// LFO is the synth's slow oscillator, one for every note: Rate times a
// second it moves what Dest says, as far as Depth says (0 is off).
type LFO struct {
	Rate, Depth float64
	Shape, Dest string
	// Note has it follow the clock (LFONotes).
	Note string
}

// field is the setting the knob id holds, or nil.
func (l *LFO) field(id string) *float64 {
	switch id {
	case "syn-lfor":
		return &l.Rate
	case "syn-lfod":
		return &l.Depth
	}
	return nil
}

// What the LFO moves.
const (
	LFODestPitch  = "pitch"
	LFODestFilter = "filter"
	LFODestLevel  = "level"
	// The rest are named as the knobs they move: the FM layer's two, and the
	// string's.
	LFODestIndex  = "indx"
	LFODestRatio  = "rato"
	LFODestStrike = "strk"
	LFODestInhm   = "inhm"
	LFODestTilt   = "tilt"
	// LFODestMorph is where between its two curves the outline is.
	LFODestMorph = "mrph"
)

// LFODests are the destination selector's positions, in order.
var LFODests = []string{LFODestPitch, LFODestFilter, LFODestLevel,
	LFODestIndex, LFODestRatio, LFODestStrike, LFODestInhm, LFODestTilt, LFODestMorph}

// LFOShapes are the waveform selector's positions, in order.
var LFOShapes = []string{"sine", "triangle", "square", "sawtooth"}

// How far the LFO moves the pitch and the filter's cutoff either way at full
// depth, in cents: a whole tone, and two octaves. The level it takes from
// full to nothing.
const (
	LFOPitchCents  = 200
	LFOFilterCents = 2400
)

// Moves reports whether the LFO moves dest.
func (l LFO) Moves(dest string) bool { return l.Depth > 0 && l.Dest == dest }

// Cents is how far the LFO moves the pitch or the filter at x, its wave
// between -1 and 1.
func (l LFO) Cents(x float64) float64 {
	if l.Dest == LFODestFilter {
		return x * l.Depth * LFOFilterCents
	}
	return x * l.Depth * LFOPitchCents
}

// Gain is the level the LFO leaves a note at x: full at the top of its wave
// and Depth less at the bottom.
func (l LFO) Gain(x float64) float64 { return 1 - l.Depth*(1-x)/2 }

// Wave is the LFO's wave at phase (0 to 1), as an OscillatorNode of its
// shape makes it.
func (l LFO) Wave(phase float64) float64 {
	switch l.Shape {
	case "triangle":
		return 1 - 4*math.Abs(phase-math.Floor(phase+0.25)-0.25)
	case "square":
		if phase < 0.5 {
			return 1
		}
		return -1
	case "sawtooth":
		if phase < 0.5 {
			return 2 * phase
		}
		return 2*phase - 2
	}
	return math.Sin(2 * math.Pi * phase)
}

// LFODestLabels are LFODests as printed round a selector.
var LFODestLabels = []string{"ptch", "filt", "lvl", "indx", "rato", "strk", "inhm", "tilt", "mrph"}
