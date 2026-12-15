package rackcanvas

import (
	"github.com/0magnet/progterm/glterm"
)

// touchFirst is a front end on a phone or tablet (TouchFirstSet): the panel
// opens with its knobs big enough for a finger, and the status line says
// how to drive it by touch.
var touchFirst bool

// TouchFirstSet says the rack is driven by touch first, as on a phone. Call
// it from main before the rack runs.
func TouchFirstSet(on bool) { touchFirst = on }

// touchZoomMin is the least zoom the panel opens at when touch comes first:
// a knob about 30 Dp across, which a finger can turn. The panel is then
// wider than a phone, and a finger scrolls it.
const touchZoomMin = 0.85

// touchWideDp is the width from which a window counts as wide enough for
// the whole panel, as a tablet held landscape or a desktop.
const touchWideDp = 900

// pinchState is two fingers on the panel: where they were last, and how far
// apart they were at the start, at what zoom.
type pinchState struct {
	on     bool
	d0, z0 float64
	at     [2]float64
}

// Pinch acts on two fingers: spreading them zooms the panel about their
// middle, as a browser zooms a page, and moving them together scrolls it. A
// press the first finger began is dropped, and a key it held let go.
func (c *Canvas) Pinch(e glterm.PinchEvent) {
	x, y := float64(e.X), float64(e.Y)
	switch e.Phase {
	case glterm.PinchStart:
		c.touched = true
		if c.keyDown >= 0 {
			c.act(&c.parts[c.keyDown], x, y, "release")
			c.keyDown = -1
		}
		if c.drag.scene {
			c.sceneAct(x, y, "up", 0)
		}
		c.drag = dragState{}
		clear(c.held)
		c.pinch = pinchState{on: true, d0: float64(e.Dist), z0: c.zoom, at: [2]float64{x, y}}
	case glterm.PinchMove:
		if !c.pinch.on {
			return
		}
		c.offset[0] -= x - c.pinch.at[0]
		c.offset[1] -= y - c.pinch.at[1]
		c.pinch.at = [2]float64{x, y}
		// Steps of the ratio, from the zoom the pinch began at, so two fingers
		// that only move scroll without the zoom snapping to a step.
		if z := zoomClamp(c.pinch.z0 * glterm.PinchZoom(1, float32(c.pinch.d0), e.Dist)); z != c.zoom {
			c.zoomTo(z, x-float64(c.rack.Min.X), y-float64(c.rack.Min.Y))
		}
	case glterm.PinchEnd:
		c.pinch = pinchState{}
	}
}

// touchZoomFloor is the least zoom fitting the panel may give a window w
// device pixels wide: none on a wide window or without touch first.
func (c *Canvas) touchZoomFloor(w int) float64 {
	if !touchFirst || c.baseScale <= 0 || float64(w)/c.baseScale >= touchWideDp {
		return 0
	}
	return touchZoomMin
}

// touchHint is how to drive the rack by touch: the status line's, and the
// tooltip over the panel until it is first touched.
const touchHint = "drag a knob up or down, tap a switch · pinch to zoom, two fingers or a drag off the knobs to scroll · KBD in the panel's bar brings up the keyboard · ■ or Back stops the rack"

// touchHintTip is the hint as a tooltip at the panel's top left, while touch
// comes first and the panel has not been touched.
func (c *Canvas) touchHintTip() (Tip, bool) {
	if !touchFirst || c.touched || c.content.Empty() {
		return Tip{}, false
	}
	return Tip{Text: touchHint, At: c.content.Min, Now: true}, true
}
