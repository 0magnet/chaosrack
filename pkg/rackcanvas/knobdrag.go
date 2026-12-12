package rackcanvas

import (
	"math"
	"time"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// In the page look a knob turns as the page's does (pkg/attractor
// knobs_js.go): by the angle the pointer goes round the knob's middle. A
// dial's sweep spans its range, a P-unit knob is an encoder of 24 detents a
// turn stepping as the wheel does, and a selector steps an option every
// 360/N degrees.

// knobSweepDeg is how far a dial turns across its range: a whole turn for
// the View module's position knobs (oneTurn), 270 degrees for the rest.
func knobSweepDeg(id string) float64 {
	switch id {
	case "pan-x", "pan-y", "camera-zoom":
		return 360
	}
	return 270
}

// knobDragStart makes a press on a page knob's body a turn round it.
func (c *Canvas) knobDragStart(ctl *racktui.Control, x, y float64) {
	if !c.pageOn() || ctl.IsSwitch || ctl.IsText || !(ctl.IsSelect || ctl.Max > ctl.Min) {
		return
	}
	k := c.pageKnobItem(c.deviceToPage(x, y))
	if k < 0 {
		return
	}
	it := c.surf.Picture.Items[k]
	r := c.pageToDevice(it.X, it.Y, it.W, it.H)
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	c.drag.rotary, c.drag.center = true, [2]float64{cx, cy}
	c.drag.angle = math.Atan2(y-cy, x-cx)
	c.drag.enc.Reset()
}

// knobDragTo turns the knob being dragged by the angle the pointer moved
// round it; fine, with Shift, a tenth as far.
func (c *Canvas) knobDragTo(ctl *racktui.Control, x, y float64, fine bool) {
	cur := math.Atan2(y-c.drag.center[1], x-c.drag.center[0])
	d := math.Remainder(cur-c.drag.angle, 2*math.Pi)
	c.drag.angle = cur
	if fine {
		d /= controlsurface.FineFactor
	}
	switch {
	case ctl.IsSelect:
		detent := 24.0
		if n := len(ctl.Options); n > 0 {
			detent = 360 / float64(n)
		}
		c.drag.turned += d * 180 / math.Pi
		n := int(c.drag.turned / detent)
		if n == 0 {
			return
		}
		c.drag.turned -= float64(n) * detent
		c.set(c.drag.control, controlsurface.Stepped(ctl, n))
	case ctl.PUnit:
		if n := c.drag.enc.Turn(d, float64(time.Now().UnixMilli())); n != 0 {
			c.set(c.drag.control, controlsurface.Stepped(ctl, n))
		}
	default:
		c.drag.from += d / (knobSweepDeg(ctl.ID) * math.Pi / 180)
		c.drag.from = max(0, min(1, c.drag.from))
		c.set(c.drag.control, controlsurface.ValueAtTurn(ctl, c.drag.from))
	}
}
