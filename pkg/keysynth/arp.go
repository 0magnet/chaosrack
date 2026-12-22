package keysynth

import (
	"math"
	"slices"
)

// Arp is the arpeggiator: what it does with the keys held, how many of its
// notes go to a beat, and over how many octaves.
type Arp struct {
	Mode    string
	Rate    string
	Octaves int
}

// The arpeggiator's modes.
const (
	ArpOff    = "off"
	ArpUp     = "up"
	ArpDown   = "down"
	ArpUpDown = "updn"
)

// ArpModes are the mode selector's positions, in order.
var ArpModes = []string{ArpOff, ArpUp, ArpDown, ArpUpDown}

// ArpRates are the rate selector's positions, in order: a quarter note, an
// eighth and its triplet, a sixteenth and its triplet, a thirty-second.
var ArpRates = []string{"4", "8", "8t", "16", "16t", "32"}

// ArpRateSixteenths is the rate that swings with the Matrix.
const ArpRateSixteenths = "16"

// arpPerBeat is how many notes a rate plays to the beat.
var arpPerBeat = map[string]float64{"4": 1, "8": 2, "8t": 3, "16": 4, "16t": 6, "32": 8}

// ArpGate is how much of its step a note is held for.
const ArpGate = 0.8

// On reports whether held keys are played one at a time.
func (a Arp) On() bool { return a.Mode != "" && a.Mode != ArpOff }

// StepSeconds is how far apart the notes are at bpm beats a minute.
func (a Arp) StepSeconds(bpm float64) float64 {
	n := arpPerBeat[a.Rate]
	if n == 0 {
		n = 4
	}
	return 60 / bpm / n
}

// Notes is one round of the keys held, lowest first and over the octaves, as
// the mode orders them: up and down plays its top and its bottom once.
func (a Arp) Notes(held []int) []int {
	held = slices.Clone(held)
	slices.Sort(held)
	var up []int
	for o := range max(a.Octaves, 1) {
		for _, m := range held {
			if n := m + 12*o; n <= RangeHigh {
				up = append(up, n)
			}
		}
	}
	slices.Sort(up)
	up = slices.Compact(up)
	switch a.Mode {
	case ArpDown:
		slices.Reverse(up)
	case ArpUpDown:
		for i := len(up) - 2; i > 0; i-- {
			up = append(up, up[i])
		}
	}
	return up
}

// ArpAlign is the time nearest t on the grid of steps dur apart through
// beat, and which step of the beat's grid it is.
func ArpAlign(t, beat, dur float64) (at float64, step int) {
	k := math.Round((t - beat) / dur)
	return beat + k*dur, int(k)
}
