//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/dom"
)

// A finger on a knob. The knob's own handlers turn it (knobs_js.go): here the
// press is brought to the knob the finger meant, and kept from scrolling the
// panel. touch-action:none says that too, but each browser looks it up its own
// way, and it says nothing of a finger that lands just beside the knob.

// touchTurnSel is what a finger turns or drags, and never scrolls from.
const touchTurnSel = ".knob,.knob-fine,.stepknob:not(.stepnone),.radio-scale,.eqstrip,.scene-keys-lane,.dock-lbl,#dock-resize"

// touchKnobSel is what a finger near it is brought to.
const touchKnobSel = ".knob,.stepknob:not(.stepnone)"

// touchOwnSel is what a finger on it means, however near a knob is.
const touchOwnSel = "a,button,input,select,textarea,label,canvas,[data-midi],[data-drum],[data-tmc],[data-key]"

// touchReach is how far from a knob's edge a finger still turns it, in the
// page's pixels: a fingertip's pad is about 20 px across.
const touchReach = float64(controlhand.FingerRingReach)

// touchFineMin is the smallest fine-trim disc a finger can mean. On a smaller
// one it turns the knob, which a finger in its middle did at a tenth the rate.
const touchFineMin = 24.0

// touchTapMost is how far a finger wanders and has still only tapped.
const touchTapMost = controlhand.FingerTapMost

// touchLegendSel is a printed position round a knob. A finger that taps it
// chooses it, and one that goes on from it turns the knob.
const touchLegendSel = ".knob-dial-lab.clickable,.knob-dial-dot.clickable"

// touchPress is a press that began on a legend.
type touchPress struct {
	legend js.Value
	x, y   float64
}

var touchLegends = map[int]touchPress{}

// touchHold is a finger that turns a knob, since when, and whether it is on
// the knob and not only near it.
type touchHold struct {
	knob js.Value
	at   float64
	on   bool
}

var touchHolds = map[int]touchHold{} // by pointer

// touchTaken is that the finger just put down turns something: its
// touchstart, which comes next, is kept from the browser.
var touchTaken bool

// touchClosest is el or what it is in that sel names.
func touchClosest(el js.Value, sel string) js.Value {
	if !el.Truthy() || el.Get("closest").Type() != js.TypeFunction {
		return js.Null()
	}
	return el.Call("closest", sel)
}

// knobNear is the knob whose edge is nearest (x, y) and within touchReach.
func knobNear(x, y float64) js.Value {
	best, near := js.Null(), touchReach
	for _, reach := range []float64{touchReach / 2, touchReach} {
		for i := range 8 {
			sin, cos := math.Sincos(float64(i) * math.Pi / 4)
			k := touchClosest(dom.Doc.Call("elementFromPoint", x+reach*cos, y+reach*sin), touchKnobSel)
			if !k.Truthy() || best.Truthy() && k.Equal(best) {
				continue
			}
			r := k.Call("getBoundingClientRect")
			w, h := r.Get("width").Float()/2, r.Get("height").Float()/2
			off := math.Hypot(x-r.Get("left").Float()-w, y-r.Get("top").Float()-h) - w
			if off <= near {
				best, near = k, off
			}
		}
	}
	return best
}

// touchKnob is the knob a finger at (x, y) on el turns, if it turns one.
func touchKnob(el js.Value, x, y float64) js.Value {
	if fine := touchClosest(el, ".knob-fine"); fine.Truthy() {
		if fine.Call("getBoundingClientRect").Get("width").Float() < touchFineMin {
			return fine.Call("closest", ".knob")
		}
		return fine
	}
	if on := touchClosest(el, touchTurnSel); on.Truthy() {
		return on
	}
	if !touchClosest(el, rackFrameSel).Truthy() || touchClosest(el, touchOwnSel).Truthy() {
		return js.Null()
	}
	return knobNear(x, y)
}

// wireTouchKnobs has fingers turn knobs. Called once from Run.
func wireTouchKnobs() {
	if js.Global().Call("matchMedia", "(any-pointer: coarse)").Get("matches").Bool() {
		fingersNoted()
	}
	listen := func(name string, fn func(e js.Value)) {
		dom.Doc.Call("addEventListener", name, js.FuncOf(func(_ js.Value, a []js.Value) any {
			fn(a[0])
			return nil
		}), map[string]any{"capture": true, "passive": false})
	}
	listen("pointerdown", func(e js.Value) {
		if !fingerOf(e) || !e.Get("isTrusted").Bool() {
			return
		}
		fingersNoted()
		touchTurned = false
		el, x, y := e.Get("target"), e.Get("clientX").Float(), e.Get("clientY").Float()
		knob := touchKnob(el, x, y)
		if !knob.Truthy() {
			return
		}
		touchTaken = !onKnobTap(e) // a list the browser opens for a tap
		touchHolds[pointerOf(e)] = touchHold{knob, e.Get("timeStamp").Float(), touchClosest(el, touchTurnSel).Truthy()}
		l := touchClosest(el, touchLegendSel)
		if !l.Truthy() {
			l = legendNear(knob, x, y)
		}
		if l.Truthy() {
			touchLegends[pointerOf(e)] = touchPress{l, x, y}
		}
		if touchClosest(el, touchTurnSel).Equal(knob) {
			return // its own press, on its way
		}
		e.Call("stopPropagation")
		knob.Call("dispatchEvent", js.Global().Get("PointerEvent").New("pointerdown", map[string]any{
			"bubbles": true, "cancelable": true, "composed": true, "pointerType": "touch",
			"pointerId": e.Get("pointerId"), "isPrimary": e.Get("isPrimary"),
			"clientX": x, "clientY": y, "button": 0, "buttons": 1,
		}))
	})
	listen("touchstart", func(e js.Value) {
		if touchTaken {
			e.Call("preventDefault")
		}
		touchTaken = false
	})
	listen("pointerup", func(e js.Value) {
		delete(touchHolds, pointerOf(e))
		p, ok := touchLegends[pointerOf(e)]
		if !ok {
			return
		}
		delete(touchLegends, pointerOf(e))
		if math.Hypot(e.Get("clientX").Float()-p.x, e.Get("clientY").Float()-p.y) <= touchTapMost {
			p.legend.Call("click")
		}
	})
	listen("pointercancel", func(e js.Value) {
		delete(touchHolds, pointerOf(e))
		delete(touchLegends, pointerOf(e))
	})
	// WebKit lets sound start as a finger leaves, not as it lands: what the
	// press asked for is asked for again.
	listen("touchend", func(e js.Value) {
		if touchTurned {
			touchTurned = false
			e.Call("preventDefault")
		}
		if !own.trying && len(audioCtxUsers) > 0 && sharedAudioCtx.Truthy() && sharedAudioCtx.Get("state").String() != "running" {
			audioCtxResume()
		}
	})
}
