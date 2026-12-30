//go:build js && wasm && !canvasonly

package attractor

// WebMIDI (the Console's MIDI switch): hardware knobs drive the panel, by the map
// that pkg/midicontrol has for every rack. While a scene with controls plays, the
// model's controllers turn the scene's instead, in its plan's order.
// Everything goes through the real sliders (input events), so LEDs, knobs,
// permalink and modulation stay truthful.

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/midicontrol"
)

var (
	midiOn     bool
	midiAccess js.Value
	midiMsgFn  js.Func
	midiBindFn js.Func // hands one input midiMsgFn; made once, as it is
)

func midiHandle(_ js.Value, args []js.Value) any {
	if !midiOn || len(args) == 0 {
		return nil
	}
	data := args[0].Get("data")
	if !data.Truthy() {
		return nil
	}
	b := make([]byte, min(data.Get("length").Int(), 3))
	for i := range b {
		b[i] = byte(data.Index(i).Int()) //nolint:gosec // a byte of a Uint8Array
	}
	if m, ok := midicontrol.MessageRead(b); ok {
		midiHand.Take(m, midiPage{})
	}
	return nil
}

// midiHand is the hand on the MIDI keyboards, and midiPage the page as it plays
// it (midicontrol.Rack).
var midiHand midicontrol.Hand

type midiPage struct{}

func (midiPage) KeyStrike(note, velocity int) { keys.pedalNoteOn(note, velocity) }
func (midiPage) KeyRelease(note int)          { keys.pedalNoteOff(note) }
func (midiPage) Pedal(down bool)              { keys.pedalSet(down) }
func (midiPage) DrumStrike(note, velocity int) {
	drums.hit(note, velocity)
}
func (midiPage) Pressure(share float64) { hand.pressSet(share) }
func (midiPage) Bend(semitones float64) { midiSliderSet("syn-bend", semitones) }
func (midiPage) LooperPress(id string)  { loops.push(id) }

func (midiPage) KeysRelease() {
	if keys.pedal.Down() || len(keys.voices) > 0 || len(keys.arp.held) > 0 {
		keys.pedalSet(false)
		keys.allOff()
	}
}

func (midiPage) ViewTurn(i, value int) {
	if k, ok := MIDIViewKnob(i); ok {
		midiSliderSet(k.ID, k.At(value))
	}
}

// ModelTurn turns the model's knob, or while a scene with controls plays, the
// scene's, through the knobs on its bar, so that the key editor can record them.
func (midiPage) ModelTurn(i, value int) {
	if len(scenePlaying.inputs) > 0 {
		scenePlaying.midiControl(i, float64(value))
		return
	}
	if k, ok := MIDIModelKnob(grid.panelMode(), i); ok {
		midiSliderSet(k.ID, k.At(value))
	}
}

func (midiPage) Program(number int) {
	modes := ModeKeys(ClassFlow3D, ClassFlow4D)
	if audioRack {
		modes = ModeKeys(ClassAudio, ClassParametric)
	}
	if len(modes) == 0 {
		return
	}
	if next := modes[number%len(modes)]; next != grid.panelMode() {
		if sel := dom.Doc.Call("getElementById", "mode-select"); sel.Truthy() {
			sel.Set("value", next)
			dom.Fire(sel, "change")
		}
	}
}

func midiBindInputs() {

	if !midiAccess.Truthy() {
		return
	}
	if midiBindFn.IsUndefined() {
		midiBindFn = dom.FuncOf(func(this js.Value, a []js.Value) any {
			a[0].Set("onmidimessage", midiMsgFn)
			return nil
		})
	}
	midiAccess.Get("inputs").Call("forEach", midiBindFn)
}

func startMIDI() {
	nav := js.Global().Get("navigator")
	if !nav.Truthy() || !nav.Get("requestMIDIAccess").Truthy() {
		return
	}
	if midiMsgFn.IsUndefined() {
		midiMsgFn = dom.FuncOf(midiHandle)
	}
	if midiAccess.Truthy() {
		midiBindInputs()
		return
	}
	then := dom.FuncOf(func(this js.Value, a []js.Value) any {
		midiAccess = a[0]
		midiBindInputs()
		// New devices plugged in later bind too.
		midiAccess.Set("onstatechange", dom.FuncOf(func(_ js.Value, e []js.Value) any {
			if len(e) > 0 && e[0].Get("port").Truthy() && e[0].Get("port").Get("state").String() == "disconnected" {
				midiHand.Leave(midiPage{}) // its keys will not be let go now
			}
			midiBindInputs()
			return nil
		}))
		return nil
	})
	// Denial is a normal answer, and it arrives as a REJECTED PROMISE. Without
	// this the refusal went nowhere: the browser logged an unhandled rejection
	// that nobody reads, the switch stayed on, and MIDI simply never worked —
	// indistinguishable, from the person's side, from having no device plugged
	// in. The mic and the websocket already say when they fail; this now says
	// it the same way and puts the switch back, so the panel stops claiming
	// something that is not true.
	fail := dom.FuncOf(func(_ js.Value, a []js.Value) any {
		reason := "denied"
		if len(a) > 0 && a[0].Truthy() {
			if m := a[0].Get("message"); m.Truthy() {
				reason = m.String()
			}
		}
		aud.showAudioStatus("MIDI: " + reason)
		midiOn = false
		if sw := dom.Doc.Call("getElementById", "midi-sw"); sw.Truthy() {
			sw.Set("checked", false)
		}
		return nil
	})
	nav.Call("requestMIDIAccess").Call("then", then, fail)
}

func wireMIDISwitch() {
	wireSwitch("midi-sw", func(on bool) {
		midiOn = on
		if midiOn {
			startMIDI()
		} else {
			midiHand.Leave(midiPage{})
		}
	})
}
