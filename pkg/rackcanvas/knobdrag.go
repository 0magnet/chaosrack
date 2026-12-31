package rackcanvas

import (
	"math"
	"time"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// In the page look a knob turns as the page's does, through controlhand: by
// the angle the pointer goes round the knob's middle. A dial's sweep spans
// its range, a P-unit knob is an encoder of 24 detents a turn stepping as
// the wheel does, a selector steps an option every 360/N degrees, round and
// round, and a color's hue ring points where the pointer is.

// KnobHander is a rack that knows how its knobs answer a hand: the laps,
// detents and OFF that a control alone does not say. *rackhost.Rack is one.
type KnobHander interface {
	KnobHand(id string, k controlhand.Knob) controlhand.Knob
}

// knobHand is how ctl's knob answers a hand now.
func (c *Canvas) knobHand(ctl *racktui.Control) controlhand.Knob {
	k := controlsurface.KnobHand(ctl)
	if h, ok := c.surf.Rack().(KnobHander); ok {
		k = h.KnobHand(ctl.ID, k)
	}
	return k
}

// knobNudge turns control i a step a notch of the wheel or an arrow key, as the
// page turns its knob.
func (c *Canvas) knobNudge(i, notches int, fine bool) {
	ctl, x, y := &c.surf.Controls[i], float64(c.pointerAt.X), float64(c.pointerAt.Y)
	if c.headed(i) {
		c.set(i, c.headedNudged(i, x, y, notches))
		return
	}
	if turner, ok := c.angleKnobAt(ctl, x, y); ok {
		if err := turner.AngleGrab(ctl.ID); err != nil {
			c.errText = err.Error()
		}
		turner.AngleTurn(ctl.ID, float64(notches)*controlhand.AngleNotch)
		return
	}
	if rate := c.angleRateOf(i); fine && rate != i {
		i, ctl, fine = rate, &c.surf.Controls[rate], false
	}
	c.angleHeld(ctl)
	k := c.knobHand(ctl)
	c.set(i, controlsurface.SteppedPage(ctl, &k, notches, fine))
}

// AngleRater is a rack with angles whose knob has their speed on its cap, and which a
// hand on the knob stops. *rackhost.Rack is one.
type AngleRater interface {
	AngleRate(id string) string
	AngleRated(id string) bool
	AngleGrab(id string) error
}

// angleRateOf is the speed that the cap of control i's knob turns, or i.
func (c *Canvas) angleRateOf(i int) int {
	if rack, ok := c.surf.Rack().(AngleRater); ok {
		if k, found := c.surf.Index(rack.AngleRate(c.surf.Controls[i].ID)); found {
			return k
		}
	}
	return i
}

// angleHeld is a hand on the knob of ctl: an angle with a speed then stops.
func (c *Canvas) angleHeld(ctl *racktui.Control) {
	if rack, ok := c.surf.Rack().(AngleRater); ok && rack.AngleRate(ctl.ID) != "" {
		if err := rack.AngleGrab(ctl.ID); err != nil {
			c.errText = err.Error()
		}
	}
}

// AngleTurner is a rack with the model's angle on a knob round another's.
// *rackhost.Rack is one.
type AngleTurner interface {
	AngleKnob(id string) bool
	AngleGrab(id string) error
	AngleTurn(id string, rad float64)
}

// angleKnobAt is the rack, where x, y of the image is on the angle knob round
// ctl's own, which lies over its middle.
func (c *Canvas) angleKnobAt(ctl *racktui.Control, x, y float64) (AngleTurner, bool) {
	turner, ok := c.surf.Rack().(AngleTurner)
	if !ok || !c.pageOn() || !turner.AngleKnob(ctl.ID) {
		return nil, false
	}
	px, py := c.deviceToPage(x, y)
	outer := c.pageKnobItem(px, py)
	if outer < 0 {
		return nil, false
	}
	b, own, under := c.surf.Picture.Ctls[ctl.ID], 0.0, c.surf.Picture.Items[outer]
	for _, it := range c.surf.Picture.Items {
		if it == nil || it.Round == 0 || it.Fill == nil || it.Pointer() || it.W < pageWheelKnobAtLeast || it.W >= under.W {
			continue
		}
		cx, cy := it.X+it.W/2, it.Y+it.H/2
		if cx < b[0] || cx > b[0]+b[2] || cy < b[1] || cy > b[1]+b[3] || math.Hypot(cx-under.X-under.W/2, cy-under.Y-under.H/2) > 2 {
			continue
		}
		own = max(own, it.W/2)
	}
	off := math.Hypot(px-under.X-under.W/2, py-under.Y-under.H/2)
	return turner, own > 0 && off > own
}

// knobDragStart makes a press on a page knob's body, or its fine cap, a turn
// round it.
func (c *Canvas) knobDragStart(ctl *racktui.Control, x, y float64, fine bool) {
	if !c.pageOn() || ctl.IsSwitch || ctl.IsText || !(ctl.IsSelect || ctl.Max > ctl.Min) {
		return
	}
	k := c.pageKnobItem(c.deviceToPage(x, y))
	if k < 0 {
		return
	}
	it := c.surf.Picture.Items[k]
	// Unrounded, as the page has it: half a pixel is a degree on a small knob.
	cx := float64(c.rack.Min.X) + (it.X+it.W/2)*c.scale - c.offset[0]
	cy := float64(c.rack.Min.Y) + (it.Y+it.H/2)*c.scale - c.offset[1]
	c.drag.rotary, c.drag.center = true, [2]float64{cx, cy}
	c.drag.angle = math.Atan2(y-cy, x-cx)
	c.drag.turned.Reset()
	if turner, ok := c.angleKnobAt(ctl, x, y); ok {
		c.drag.turner = turner
		if err := turner.AngleGrab(ctl.ID); err != nil {
			c.errText = err.Error()
		}
		return
	}
	if i := c.drag.control; c.headed(i) {
		c.drag.onCap, c.drag.last = c.headedPartAt(i, x, y) == headedCap, [2]float64{x - cx, y - cy}
		c.drag.held = &fingerDrag{value: ctl.Value, was: ctl.Value}
	}
	if rack, ok := c.surf.Rack().(AngleRater); fine && ok && rack.AngleRated(ctl.ID) {
		fine = false // the cap is its whole knob
	}
	c.angleHeld(ctl)
	if !ctl.IsSelect {
		c.drag.knob = c.knobHand(ctl)
		c.drag.turn = controlhand.KnobTurnStart(c.drag.knob, controlsurface.Number(ctl), fine)
	}
	if controlsurface.HueRing(ctl) {
		c.set(c.drag.control, controlsurface.HueAt(ctl, x-cx, y-cy))
	}
}

// pageKnobBeside reports whether x, y is off ctl's knob, in a cell that has one.
// The page's mouse turns a knob by its body alone.
func (c *Canvas) pageKnobBeside(ctl *racktui.Control, x, y float64) bool {
	b, ok := c.surf.Picture.Ctls[ctl.ID]
	if !ok || c.pageKnobAt(c.deviceToPage(x, y)) {
		return false
	}
	for _, it := range c.surf.Picture.Items {
		if it != nil && it.Round != 0 && it.Fill != nil && it.W >= pageWheelKnobAtLeast && !it.Pointer() &&
			it.X >= b[0] && it.Y >= b[1] && it.X+it.W <= b[0]+b[2] && it.Y+it.H <= b[1]+b[3] {
			return true
		}
	}
	return false
}

// knobRest lets the held knob come to rest: one with an OFF under its range in
// the detent or in the range.
func (c *Canvas) knobRest() {
	if !c.drag.active || !c.drag.rotary || c.drag.knob.Rest == nil {
		return
	}
	v := controlsurface.Number(&c.surf.Controls[c.drag.control])
	if to := c.drag.knob.Rest(v); to != v {
		c.set(c.drag.control, c.drag.knob.Text(to))
	}
}

// knobDragTo turns the knob being dragged by the angle the pointer moved
// round it. Shift turns it as its fine cap does, a tenth as far.
func (c *Canvas) knobDragTo(ctl *racktui.Control, x, y float64, shift bool) {
	cur := math.Atan2(y-c.drag.center[1], x-c.drag.center[0])
	d := controlhand.AngleStep(c.drag.angle, cur)
	c.drag.angle = cur
	if c.drag.onCap {
		was := c.drag.last
		c.drag.last = [2]float64{x - c.drag.center[0], y - c.drag.center[1]}
		d = controlhand.CapBearing(was, c.drag.last, c.knobCapRadius(c.drag.control)*c.scale)
	}
	switch {
	case c.drag.turner != nil:
		if shift {
			d *= controlhand.FineRatio
		}
		c.drag.turner.AngleTurn(ctl.ID, d)
	case controlsurface.HueRing(ctl):
		c.set(c.drag.control, controlsurface.HueAt(ctl, x-c.drag.center[0], y-c.drag.center[1]))
	case ctl.IsSelect:
		c.drag.turned.Add(d * 180 / math.Pi)
		v, was := ctl.Value, ctl.Value
		if held := c.drag.held; held != nil {
			v, was = held.value, held.was
		}
		stops := c.knobStops(ctl, c.drag.onCap)
		for dir := c.drag.turned.Step(stops); dir != 0; dir = c.drag.turned.Step(stops) {
			step := *ctl
			step.Value = v
			v = c.knobStepped(&step, was, dir, c.drag.onCap)
		}
		if c.drag.held != nil {
			c.heldShow(v)
		} else if v != ctl.Value {
			c.set(c.drag.control, v)
		}
	default:
		at := c.eventAt
		if at.IsZero() {
			at = time.Now()
		}
		if v, moved := c.drag.turn.Turned(controlsurface.Number(ctl), d, float64(at.UnixMicro())/1000, shift); moved {
			c.set(c.drag.control, c.drag.knob.Text(v))
		}
	}
}
