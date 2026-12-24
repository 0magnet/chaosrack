//go:build js && wasm && !canvasonly

package attractor

// WebMIDI (the Console's MIDI switch): hardware knobs drive the panel. Fixed map, no
// learn step:
//   - CC 1..N → the current mode's float parameters, in panel order (a CC's
//     0–127 spans the parameter's full knob range); while a scene with
//     controls plays, its controls instead, in its plan's order, through
//     the knobs on its bar, so the key editor can record them;
//   - CC 21..28 → the view/motion targets (zoom, pan X/Y, spin X/Y/Z,
//     rainbow, trail) — the classic "knob row two" on compact controllers;
//   - a note-on on channel 10 → that drum on the Drums (drums_js.go);
//   - any other note → that note on the Keys at its velocity, held until it is
//     let go, with CC 64 the sustain pedal;
//   - the pitch wheel turns BEND, and pressing the keys harder (either kind of
//     aftertouch) is what AFTR moves the notes by;
//   - CC 67 (the soft pedal) and CC 80..83 → the Looper's buttons;
//   - a program change → hop to that program's flow mode (mod the catalog).
// Everything goes through the real sliders (input events), so LEDs, knobs,
// permalink and modulation stay truthful.

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/led"
	"github.com/0magnet/chaosrack/pkg/looper"
)

var (
	midiOn     bool
	midiAccess js.Value
	midiMsgFn  js.Func
	midiBindFn js.Func // hands one input midiMsgFn; made once, as it is
)

func midiSetSlider(id string, lo, hi float32, v127 float64) {
	midiSliderSet(id, float64(lo)+v127/127*float64(hi-lo))
}

func midiHandle(this js.Value, args []js.Value) any {
	if !midiOn || len(args) == 0 {
		return nil
	}
	data := args[0].Get("data")
	if !data.Truthy() || data.Get("length").Int() < 2 {
		return nil
	}
	status := data.Index(0).Int()
	d1, d2 := data.Index(1).Int(), 0
	if data.Get("length").Int() > 2 {
		d2 = data.Index(2).Int()
	} else if status&0xF0 != 0xC0 && status&0xF0 != 0xD0 {
		return nil
	}
	drum := status&0x0F == 9 // General MIDI's percussion, channel 10
	switch status & 0xF0 {
	case 0xB0: // control change
		v := float64(d2)
		press, pressing := looper.MIDIPress(d1)
		switch {
		case pressing:
			// A pedal sends every value on its way: one press as it passes 64.
			if down := d2 >= 64; down != midiPressed[d1] {
				midiPressed[d1] = down
				if down {
					loops.push(press)
				}
			}
		case d1 == 64:
			if !drum {
				keys.pedalSet(d2 >= 64)
			}
		case d1 == 120 || d1 == 123: // all sound off, all notes off
			keys.pedalSet(false)
			keys.allOff()
		case d1 >= 21 && d1 < 21+len(viewModTargets):
			vt := viewModTargets[d1-21]
			midiSetSlider(vt.anchor, vt.min, vt.max, v)
		case len(scenePlaying.inputs) > 0:
			scenePlaying.midiControl(d1-1, v)
		case d1 >= 1:
			params := attractorParams[grid.panelMode()]
			idx := 0
			for _, pd := range params {
				if led.StepDecimals(pd.Step) == 0 {
					continue
				}
				idx++
				if idx == d1 {
					midiSetSlider(pd.ID, pd.Min, pd.Max, v)
					break
				}
			}
		}
	case 0x80:
		if !drum {
			keys.pedalNoteOff(d1)
		}
	case 0x90: // note on, and at velocity 0 a note off
		switch {
		case drum && d2 > 0:
			drums.hit(d1, d2)
		case drum:
		case d2 == 0:
			keys.pedalNoteOff(d1)
		default:
			keys.pedalNoteOn(d1, d2)
		}
	case 0xA0: // one key pressed harder
		if !drum {
			hand.keyPressed(d1, float64(d2)/127)
		}
	case 0xD0: // and the whole keyboard
		if !drum {
			hand.pressSet(float64(d1) / 127)
		}
	case 0xE0: // the pitch wheel
		if !drum {
			midiSliderSet("syn-bend", keysynth.BendWheel*float64(d2<<7+d1-8192)/8192)
		}
	case 0xC0: // program change
		modes := ModeKeys(ClassFlow3D, ClassFlow4D)
		if audioRack {
			modes = ModeKeys(ClassAudio, ClassParametric)
		}
		if len(modes) == 0 {
			return nil
		}
		next := modes[d1%len(modes)]
		if next != grid.panelMode() {
			if sel := dom.Doc.Call("getElementById", "mode-select"); sel.Truthy() {
				sel.Set("value", next)
				dom.Fire(sel, "change")
			}
		}
	}
	return nil
}

// midiPressed is the controllers that press the Looper's buttons and are down.
var midiPressed = map[int]bool{}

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
				midiKeysOff() // its keys will not be let go now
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
			midiKeysOff()
		}
	})
}

// midiKeysOff lets go of every key a MIDI keyboard may still hold.
func midiKeysOff() {
	clear(hand.keys)
	hand.pressSet(0)
	if keys.pedal.down || len(keys.voices) > 0 || len(keys.arp.held) > 0 {
		keys.pedalSet(false)
		keys.allOff()
	}
}
