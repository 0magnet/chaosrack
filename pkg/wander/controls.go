package wander

import (
	"math"
	"strings"
)

// The Wander module's controls. Its six knobs onto the Keys' sound are the
// Synth bay's (keysynth.SwayControls), for a preset to hold.
const (
	ControlFlow    = "wander-flow"
	ControlRate    = "wander-rate"
	ControlLoop    = "wander-loop"
	ControlFreeze  = "wander-frz"
	ControlRestart = "wander-rst"
	// Screen is the readout.
	Screen = "wander-screen"
)

// Control reports whether id is one of the module's own.
func Control(id string) bool { return strings.HasPrefix(id, "wander-") }

// Columns are the Mixer's columns and the Mod matrix's sources for the three
// outputs.
var Columns = [3]string{"wx", "wy", "wz"}

// Column is the output a column or a source is, or -1.
func Column(key string) int {
	for i, c := range Columns {
		if c == key {
			return i
		}
	}
	return -1
}

// RATE's knob is in twelfths of an octave from one turn a second.
const (
	RateKnobLeast   = -99
	RateKnobMost    = 105
	RateKnobDefault = -28
	// RateDigits is the digits before the point on its readout, which moves
	// its point for the slow ones.
	RateDigits = 4
)

// RateOfKnob is the turns a second RATE at v is.
func RateOfKnob(v float64) float64 { return math.Pow(2, v/12) }

// RateKnobOf is where RATE stands for turns a second.
func RateKnobOf(turns float64) float64 {
	if !(turns > 0) {
		return RateKnobLeast
	}
	return min(max(12*math.Log2(turns), RateKnobLeast), RateKnobMost)
}
