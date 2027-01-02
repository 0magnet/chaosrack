//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// The hand on the page's screens (screenhand.go).

// screenHandWire has a press on el that begin takes, and the drag after it, be the
// screen's: neither the scene nor a scroll of the panel has them.
func screenHandWire(el js.Value, begin func(e js.Value) bool, move func(e js.Value), end func()) {
	held := false
	dom.On(el, "pointerdown", func(_ js.Value, a []js.Value) any {
		e := a[0]
		if held || !rackPowered() || e.Get("button").Int() != 0 {
			return nil
		}
		if held = begin(e); held {
			e.Call("preventDefault")
			e.Call("stopPropagation")
			el.Call("setPointerCapture", e.Get("pointerId"))
		}
		return nil
	})
	dom.On(el, "pointermove", func(_ js.Value, a []js.Value) any {
		if held {
			move(a[0])
		}
		return nil
	})
	for _, name := range []string{"pointerup", "pointercancel"} {
		dom.On(el, name, func(js.Value, []js.Value) any {
			if held {
				held = false
				end()
			}
			return nil
		})
	}
	dom.On(el, "touchstart", func(_ js.Value, a []js.Value) any {
		if held {
			a[0].Call("preventDefault")
		}
		return nil
	})
}

// handOn is where e is on el, and el's size, in CSS pixels.
func handOn(el, e js.Value) (x, y, w, h float64) {
	box := el.Call("getBoundingClientRect")
	return e.Get("clientX").Float() - box.Get("left").Float(), e.Get("clientY").Float() - box.Get("top").Float(),
		box.Get("width").Float(), box.Get("height").Float()
}

// tvHandRack is the Video bay's screen's.
type tvHandRack struct{ hand TVHand }

func (t *tvHandRack) begin(face, e js.Value) bool {
	if !insides.on || TVTurns(insides.model) == ScreenTurnsNothing {
		return false
	}
	x, y, w, h := handOn(face, e)
	return t.hand.Begin(insides.handView(), videoCubeShows(), videoSolidNow(), x, y, w, h)
}

func (t *tvHandRack) move(face, e js.Value) {
	if !insides.on {
		return
	}
	x, y, _, _ := handOn(face, e)
	for i, deg := range t.hand.Turned(insides.handView(), insides.model, insides.outer(), videoCubeShows(), videoSolidNow(), x, y) {
		setParamSlider(InsideAngles[i], deg)
	}
}

// wireMonitorHands has the monitors of the scene take a hand: bay 1's, bay 2's and the
// Record module's.
func wireMonitorHands() {
	for _, b := range rackBays {
		wireMonitorHand(bayMonitorID(b.Label, b.N), bayMonSwitchID(b.Label, b.N), stagePart)
	}
	wireMonitorHand("view-preview", "view-mon-on", recRegionRect)
	wireMonitorHand("rec-preview", "rec-mon-on", recRegionRect)
}

func stagePart(canvas js.Value) (x, y, w, h float64) {
	return stageOn(canvas.Get("width").Float(), canvas.Get("height").Float())
}

// wireMonitorHand wires the one with id, which its switch turns on and which has what
// part says of the scene's canvas.
func wireMonitorHand(id, power string, part func(canvas js.Value) (x, y, w, h float64)) {
	el := dom.Doc.Call("getElementById", id)
	if !el.Truthy() || el.Get("screenHanded").Truthy() {
		return
	}
	el.Set("screenHanded", true)
	hand, input, onInput := MonitorHand{}, tvHandRack{}, false
	screenHandWire(el, func(e js.Value) bool {
		if onInput = id == "view-preview" && inputs.at >= 0; onInput {
			return checkedOn(power) && input.begin(el, e)
		}
		inside := ""
		if insides.on {
			inside = insides.model
		}
		turns := MonitorTurns(run.selectedMode, inside, insides.layer)
		left, top, sw, sh, ok := stageBox()
		if !ok || !checkedOn(power) || turns == ScreenTurnsNothing || run.stopped || rqaTrendShown() && id != "view-preview" && id != "rec-preview" {
			return false
		}
		canvas := glctx.Canvas.Call("getBoundingClientRect")
		kx, ky := canvas.Get("width").Float()/glctx.Canvas.Get("width").Float(), canvas.Get("height").Float()/glctx.Canvas.Get("height").Float()
		px, py, pw, ph := part(glctx.Canvas)
		seen := [4]float64{canvas.Get("left").Float() + px*kx - left, canvas.Get("top").Float() + py*ky - top, pw * kx, ph * ky}
		x, y, w, h := handOn(el, e)
		sx, sy, ok := hand.Begin(x, y, w, h, seen, [2]float64{sw, sh})
		if !ok {
			return false
		}
		insides.monitored = turns == ScreenTurnsInside
		beginDrag(sx+left, sy+top)
		return true
	}, func(e js.Value) {
		if onInput {
			input.move(el, e)
			return
		}
		left, top, _, _, ok := stageBox()
		if !ok {
			return
		}
		x, y, _, _ := handOn(el, e)
		sx, sy := hand.Moved(x, y)
		dragMove(sx+left, sy+top, false)
	}, func() {
		insides.monitored = false
		grab.spinEnd()
		grab.tiltEnd()
	})
}
