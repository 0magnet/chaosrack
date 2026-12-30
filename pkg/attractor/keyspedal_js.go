//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/keysynth"

// pedalSet puts a MIDI keyboard's sustain pedal (keysynth.Pedal) down or up.
func (k *keyboard) pedalSet(down bool) {
	for _, m := range k.pedal.Set(down) {
		k.noteOff(m)
	}
}

// pedalNoteOn holds midi down as a MIDI keyboard does, at velocity vel. A note
// the pedal kept is struck again.
func (k *keyboard) pedalNoteOn(midi, vel int) {
	if midi < keysynth.RangeLow || midi > keysynth.RangeHigh {
		return
	}
	if k.pedal.Struck(midi) {
		k.noteOff(midi)
	}
	k.noteOnAt(midi, 0, keysynth.VelocityGain(vel))
}

// pedalNoteOff lets midi go, or has the pedal keep it.
func (k *keyboard) pedalNoteOff(midi int) {
	_, held := k.voices[midi]
	if (held || k.arp.held[midi] || k.hand.Holds(midi)) && k.pedal.Keeps(midi) {
		return
	}
	k.noteOff(midi)
}
