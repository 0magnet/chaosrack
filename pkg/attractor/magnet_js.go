//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// A hand on the Video bay's monitor takes the magnet along, while there is one.

// magnetPage is what the Magnet module does.
func (p *pictureRack) magnetPage() modulePage {
	out := p.knobsPage(&moduleMagnet)
	out.built = p.magnetWire
	return out
}

func (p *pictureRack) magnetWire() {
	face := dom.Doc.Call("getElementById", "video-face")
	if !face.Truthy() {
		return
	}
	held := false
	move := func(e js.Value) (on bool) {
		if p.knobs[pictureKnob(MagnetStrength)] == 0 || !p.media.Truthy() || !p.canvas.Truthy() {
			return false
		}
		box := p.canvas.Call("getBoundingClientRect")
		at, on := MagnetHand(e.Get("clientX").Float()-box.Get("left").Float(), e.Get("clientY").Float()-box.Get("top").Float(),
			box.Get("width").Float(), box.Get("height").Float(), p.canvas.Get("width").Float(), p.canvas.Get("height").Float())
		if !on && !held {
			return false
		}
		for i, id := range []string{MagnetX, MagnetY} {
			if el := dom.Doc.Call("getElementById", id); el.Truthy() {
				setControlValue(el, controlValue(at[i]))
				dispatchControlEvents(el)
			}
		}
		return true
	}
	dom.On(face, "pointerdown", func(_ js.Value, a []js.Value) any {
		if held = move(a[0]); held {
			a[0].Call("preventDefault")
			a[0].Call("stopPropagation")
			face.Call("setPointerCapture", a[0].Get("pointerId"))
		}
		return nil
	})
	dom.On(face, "pointermove", func(_ js.Value, a []js.Value) any {
		if held {
			move(a[0])
		}
		return nil
	})
	for _, name := range []string{"pointerup", "pointercancel"} {
		dom.On(face, name, func(js.Value, []js.Value) any { held = false; return nil })
	}
	// A finger that takes the magnet along does not scroll the panel.
	dom.On(face, "touchstart", func(_ js.Value, a []js.Value) any {
		if held {
			a[0].Call("preventDefault")
		}
		return nil
	})
}
