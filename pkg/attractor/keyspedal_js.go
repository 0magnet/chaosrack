//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/keysynth"

// keyPedal is a MIDI keyboard's sustain pedal: while it is down, a key let go
// sounds on until it is up.
type keyPedal struct {
	down bool
	kept map[int]bool // the notes let go since it went down
}

// pedalSet puts the pedal down or up.
func (k *keyboard) pedalSet(down bool) {
	k.pedal.down = down
	if down {
		return
	}
	for m := range k.pedal.kept {
		k.noteOff(m)
	}
	clear(k.pedal.kept)
}

// pedalNoteOn holds midi down as a MIDI keyboard does, at velocity vel. A note
// the pedal kept is struck again.
func (k *keyboard) pedalNoteOn(midi, vel int) {
	if midi < keysynth.RangeLow || midi > keysynth.RangeHigh {
		return
	}
	if k.pedal.kept[midi] {
		delete(k.pedal.kept, midi)
		k.noteOff(midi)
	}
	k.noteOnAt(midi, 0, keysynth.VelocityGain(vel))
}

// pedalNoteOff lets midi go, or has the pedal keep it.
func (k *keyboard) pedalNoteOff(midi int) {
	if !k.pedal.down {
		k.noteOff(midi)
		return
	}
	if _, held := k.voices[midi]; !held && !k.arp.held[midi] && !k.hand.Holds(midi) {
		return
	}
	if k.pedal.kept == nil {
		k.pedal.kept = map[int]bool{}
	}
	k.pedal.kept[midi] = true
}
