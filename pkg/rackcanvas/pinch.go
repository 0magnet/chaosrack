package rackcanvas

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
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
	// scene is a pinch begun on the model's pane, which zooms the model;
	// d is the fingers' last distance apart.
	scene bool
	d     float64
}

// pinchSceneWheel is the wheel, in page pixels, of a pinch on the model's
// pane spread to twice as wide: the page's 8 zoom units (input_js.go) at
// rackhost's 0.02 a pixel.
const pinchSceneWheel = 400

// Pinch acts on two fingers: spreading them zooms the panel about their
// middle, as a browser zooms a page, and moving them together scrolls it.
// On the model's pane they zoom the model instead, as the page's canvas
// does. A press the first finger began is dropped, and a key it held let go.
func (c *Canvas) Pinch(e glterm.PinchEvent) {
	x, y := float64(e.X), float64(e.Y)
	switch e.Phase {
	case glterm.PinchStart:
		c.listClose()
		c.touched = true
		if c.keyDown >= 0 {
			c.act(&c.parts[c.keyDown], x, y, "release")
			c.keyDown = -1
		}
		if c.drag.scene {
			c.sceneAct(x, y, "up", 0)
		}
		if c.drag.rack {
			c.rackAct(x, y, "release")
		}
		c.touchUndo()
		c.drag = dragState{}
		clear(c.held)
		c.pinch = pinchState{on: true, d0: float64(e.Dist), z0: c.zoom, at: [2]float64{x, y},
			scene: c.onScene(x, y), d: float64(e.Dist)}
		if c.pinch.scene {
			c.sceneAct(x, y, "pan-begin", 0)
		}
	case glterm.PinchMove:
		if !c.pinch.on {
			return
		}
		if c.pinch.scene {
			c.sceneAct(x, y, "pan", 0)
			if c.pinch.d > 0 && e.Dist > 0 {
				c.sceneAct(x, y, "wheel", -pinchSceneWheel*(float64(e.Dist)/c.pinch.d-1))
			}
			c.pinch.d = float64(e.Dist)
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

// touchSlop is how far, in screen pixels, a finger on a switch may move and
// still throw it when let go.
const touchSlop = 12

// touchPress is what a finger's press began, kept so a second finger can
// take it back: a switch waits to be thrown until the finger lifts, and a
// knob remembers its value at the press.
type touchPress struct {
	tap     bool // control is a switch thrown when the finger lifts
	knob    bool // control is a knob that was at value
	control int
	value   string
	at      [2]float64
}

// switchThrow throws switch i, at once with a mouse and when the finger
// lifts, so a pinch that begins on a switch leaves it.
func (c *Canvas) switchThrow(i int, x, y float64) {
	if !c.finger {
		c.set(i, controlsurface.Toggled(&c.surf.Controls[i]))
		return
	}
	c.touchDown = touchPress{tap: true, control: i, at: [2]float64{x, y}}
}

// touchPressNote remembers the knob a finger began to turn.
func (c *Canvas) touchPressNote() {
	if c.finger && c.dragTurning() && c.drag.control >= 0 {
		c.touchDown = touchPress{knob: true, control: c.drag.control, value: c.surf.Controls[c.drag.control].Value}
	}
}

// touchMove drops a switch's throw once the finger slides off it.
func (c *Canvas) touchMove(x, y float64) {
	if c.touchDown.tap && math.Hypot(x-c.touchDown.at[0], y-c.touchDown.at[1]) > touchSlop*max(1, c.baseScale) {
		c.touchDown = touchPress{}
	}
}

// touchLift throws the switch a finger tapped.
func (c *Canvas) touchLift() {
	if c.touchDown.tap {
		c.set(c.touchDown.control, controlsurface.Toggled(&c.surf.Controls[c.touchDown.control]))
	}
	c.touchDown = touchPress{}
}

// touchUndo takes back what the first finger of a pinch did: no switch is
// thrown, and a knob it began to turn goes back.
func (c *Canvas) touchUndo() {
	c.fingerUndo()
	if t := c.touchDown; t.knob && c.surf.Controls[t.control].Value != t.value {
		c.set(t.control, t.value)
	}
	c.touchDown = touchPress{}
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
const touchHint = "turn a knob, tap a selector for its list, tap a switch · pinch to zoom, two fingers or a drag off the knobs to scroll · KBD in the panel's bar brings up the keyboard · ■ or Back stops the rack"

// touchHintTip is the hint as a tooltip at the panel's top left, while touch
// comes first and the panel has not been touched.
func (c *Canvas) touchHintTip() (Tip, bool) {
	if !touchFirst || c.touched || c.content.Empty() {
		return Tip{}, false
	}
	return Tip{Text: touchHint, At: c.content.Min, Now: true}, true
}
