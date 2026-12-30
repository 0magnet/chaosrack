// Package midicontrol is what a MIDI keyboard or controller does to the rack,
// the same on the page (WebMIDI) and in the native one (pkg/midiport). The map
// is fixed, with no learning:
//
//   - CC 1 and up turn the model's continuous knobs, in panel order. A
//     controller's 0 to 127 spans the knob's range;
//   - CC 21 to 29 turn the view's knobs (ViewKnobs), the second row of knobs on
//     many compact controllers;
//   - a note on channel 10 strikes that drum;
//   - any other note plays that key at its velocity, held until it is let go,
//     with CC 64 the sustain pedal;
//   - the pitch wheel turns BEND, and pressing the keys harder (either kind of
//     aftertouch) is what AFTR moves the notes by;
//   - CC 67 (the soft pedal) and CC 80 to 83 press the Looper's buttons;
//   - a program change goes to that program's flow.
package midicontrol

import (
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// The kinds of a channel message, the high half of its status byte.
const (
	KindNoteOff         = 0x80
	KindNoteOn          = 0x90
	KindKeyPressure     = 0xA0
	KindControl         = 0xB0
	KindProgram         = 0xC0
	KindChannelPressure = 0xD0
	KindPitchBend       = 0xE0
)

// DrumChannel is General MIDI's percussion, channel 10.
const DrumChannel = 9

// Controllers with a meaning of their own (MIDI 1.0 Detailed Specification,
// table III).
const (
	controlSustain     = 64
	controlAllSoundOff = 120
	controlAllNotesOff = 123
	controlView        = 21 // the first of ViewKnobs
)

// Most is a controller's largest value.
const Most = 127

// ViewKnobs are the knobs CC 21 and up turn, by control id. The place of each is
// a controller's assignment: add at the end only.
var ViewKnobs = [...]string{
	"camera-zoom", "pan-x", "pan-y",
	"rotation-controls-x", "rotation-controls-y", "rotation-controls-z",
	"rainbow-freq", "trail-slider", "palette-shift",
}

// Message is a channel message: its kind, its channel from 0, and its data.
type Message struct{ Kind, Channel, First, Second int }

// MessageRead is the channel message in b, or ok false for a system message or
// one cut short.
func MessageRead(b []byte) (m Message, ok bool) {
	if len(b) < 2 || b[0] < 0x80 || b[0] >= 0xF0 {
		return m, false
	}
	m = Message{Kind: int(b[0] & 0xF0), Channel: int(b[0] & 0x0F), First: int(b[1])}
	if len(b) > 2 {
		m.Second = int(b[2])
	} else if m.Kind != KindProgram && m.Kind != KindChannelPressure {
		return m, false
	}
	return m, true
}

// Rack is what a message acts on.
type Rack interface {
	// KeyStrike and KeyRelease are a key at a velocity, and it coming up.
	KeyStrike(note, velocity int)
	KeyRelease(note int)
	KeysRelease() // every key, and the pedal
	Pedal(down bool)
	DrumStrike(note, velocity int)
	// Pressure is how hard the keys are pressed, 0 to 1, and Bend the wheel
	// in semitones.
	Pressure(share float64)
	Bend(semitones float64)
	LooperPress(id string)
	// ViewTurn turns ViewKnobs[i] and ModelTurn the model's knob i, counted
	// from 0, to value of Most of its range.
	ViewTurn(i, value int)
	ModelTurn(i, value int)
	Program(number int)
}

// Hand is one player's controllers. Its zero value is ready.
type Hand struct {
	pressed map[int]bool    // the controllers that press the Looper's buttons and are down
	forces  map[int]float64 // how hard each key is pressed
}

// Take does what m says to r.
func (h *Hand) Take(m Message, r Rack) {
	drum := m.Channel == DrumChannel
	switch m.Kind {
	case KindControl:
		h.control(m.First, m.Second, drum, r)
	case KindProgram:
		r.Program(m.First)
	case KindNoteOn: // and at velocity 0 a note off
		switch {
		case drum && m.Second > 0:
			r.DrumStrike(m.First, m.Second)
		case drum:
		case m.Second == 0:
			r.KeyRelease(m.First)
		default:
			r.KeyStrike(m.First, m.Second)
		}
	}
	if drum {
		return
	}
	switch m.Kind {
	case KindNoteOff:
		r.KeyRelease(m.First)
	case KindKeyPressure:
		r.Pressure(h.keyForce(m.First, float64(m.Second)/Most))
	case KindChannelPressure:
		r.Pressure(float64(m.First) / Most)
	case KindPitchBend:
		r.Bend(keysynth.BendWheel * float64(m.Second<<7+m.First-8192) / 8192)
	}
}

func (h *Hand) control(number, value int, drum bool, r Rack) {
	press, pressing := looper.MIDIPress(number)
	switch {
	case pressing:
		// A pedal sends every value on its way: one press as it passes 64.
		if down := value >= 64; down != h.pressed[number] {
			if h.pressed == nil {
				h.pressed = map[int]bool{}
			}
			h.pressed[number] = down
			if down {
				r.LooperPress(press)
			}
		}
	case number == controlSustain:
		if !drum {
			r.Pedal(value >= 64)
		}
	case number == controlAllSoundOff || number == controlAllNotesOff:
		r.KeysRelease()
	case number >= controlView && number < controlView+len(ViewKnobs):
		r.ViewTurn(number-controlView, value)
	case number >= 1:
		r.ModelTurn(number-1, value)
	}
}

// keyForce is one key pressed to x, and the hardest of them all, which counts.
func (h *Hand) keyForce(note int, x float64) float64 {
	if h.forces == nil {
		h.forces = map[int]float64{}
	}
	h.forces[note] = x
	if x == 0 {
		delete(h.forces, note)
	}
	most := 0.0
	for _, y := range h.forces {
		most = max(most, y)
	}
	return most
}

// Leave is the keyboard gone, or no longer listened to: nothing it held stays.
func (h *Hand) Leave(r Rack) {
	clear(h.forces)
	clear(h.pressed)
	r.Pressure(0)
	r.KeysRelease()
}
