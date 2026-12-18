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
//   - any other note-on → hop to that note's flow mode (pitch mod the catalog).
// Everything goes through the real sliders (input events), so LEDs, knobs,
// permalink and modulation stay truthful.

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/led"
	"strconv"
	"syscall/js"
)

var (
	midiOn     bool
	midiAccess js.Value
	midiMsgFn  js.Func
	midiBindFn js.Func // hands one input midiMsgFn; made once, as it is
)

func midiSetSlider(id string, lo, hi float32, v127 float64) {
	sl := dom.Doc.Call("getElementById", id)
	if !sl.Truthy() {
		return
	}
	val := float64(lo) + v127/127*float64(hi-lo)
	sl.Set("value", strconv.FormatFloat(val, 'g', 6, 64))
	dom.Fire(sl, "input")
}

func midiHandle(this js.Value, args []js.Value) any {
	if !midiOn || len(args) == 0 {
		return nil
	}
	data := args[0].Get("data")
	if !data.Truthy() || data.Get("length").Int() < 3 {
		return nil
	}
	status := data.Index(0).Int()
	d1 := data.Index(1).Int()
	d2 := data.Index(2).Int()
	switch status & 0xF0 {
	case 0xB0: // control change
		v := float64(d2)
		switch {
		case d1 >= 21 && d1 < 21+len(viewModTargets):
			vt := viewModTargets[d1-21]
			midiSetSlider(vt.anchor, vt.min, vt.max, v)
		case len(scenePlaying.inputs) > 0:
			scenePlaying.midiControl(d1-1, v)
		case d1 >= 1:
			params := attractorParams[run.selectedMode]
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
	case 0x90: // note on
		if status&0x0F == 9 && d2 > 0 {
			// Channel 10 is General MIDI's percussion: the Drums.
			drums.hit(d1, d2)
			return nil
		}
		if d2 == 0 {
			return nil
		}
		keys := ModeKeys(ClassFlow3D, ClassFlow4D)
		if audioRack {
			keys = ModeKeys(ClassAudio, ClassParametric)
		}
		if len(keys) == 0 {
			return nil
		}
		next := keys[d1%len(keys)]
		if next != run.selectedMode {
			if sel := dom.Doc.Call("getElementById", "mode-select"); sel.Truthy() {
				sel.Set("value", next)
				dom.Fire(sel, "change")
			}
		}
	}
	return nil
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
		midiAccess.Set("onstatechange", dom.FuncOf(func(js.Value, []js.Value) any {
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
		}
	})
}
