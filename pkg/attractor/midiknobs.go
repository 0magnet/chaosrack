package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/led"
	"github.com/0magnet/chaosrack/pkg/midicontrol"
)

// MIDIKnob is a knob that a MIDI controller turns, with its range.
type MIDIKnob struct {
	ID             string
	Min, Max, Step float32
}

// At is where a controller at value, of midicontrol.Most, has the knob.
func (k MIDIKnob) At(value int) float64 {
	return float64(k.Min) + float64(value)/midicontrol.Most*float64(k.Max-k.Min)
}

// trailKnob is TRAIL by its own range: a route moves a fraction of it (ModViewRows).
var trailKnob = MIDIKnob{ID: "trail-slider", Min: 1000, Max: 500000, Step: 1000}

// MIDIViewKnob is view knob i (midicontrol.ViewKnobs).
func MIDIViewKnob(i int) (MIDIKnob, bool) {
	if i < 0 || i >= len(midicontrol.ViewKnobs) {
		return MIDIKnob{}, false
	}
	if midicontrol.ViewKnobs[i] == trailKnob.ID {
		return trailKnob, true
	}
	for _, row := range ModViewRows {
		if row.Control == midicontrol.ViewKnobs[i] {
			return MIDIKnob{ID: row.Control, Min: row.Min, Max: row.Max}, true
		}
	}
	return MIDIKnob{}, false
}

// MIDIModelKnob is mode's continuous knob i, from 0 in panel order: one of whole
// steps is passed over.
func MIDIModelKnob(mode string, i int) (MIDIKnob, bool) {
	for _, k := range modelKnobRanges(mode) {
		if led.StepDecimals(k.Step) == 0 {
			continue
		}
		if i == 0 {
			return k, true
		}
		i--
	}
	return MIDIKnob{}, false
}

// modelKnobRanges are mode's knobs in panel order, as the page's attractorParams
// has them.
func modelKnobRanges(mode string) (out []MIDIKnob) {
	for _, k := range ModelOf(mode).Knobs {
		out = append(out, MIDIKnob{k.ID, k.Min, k.Max, k.Step})
	}
	for _, p := range dynamics.Params(mode) {
		out = append(out, MIDIKnob{p.ID, p.Min, p.Max, p.Step})
	}
	if mode == "water" {
		for _, k := range WaterKnobs {
			out = append(out, MIDIKnob{k.ID, k.Min, k.Max, k.Step})
		}
	}
	return out
}
