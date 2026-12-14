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
	c.drag.turned.Reset()
	if controlsurface.HueRing(ctl) {
		c.set(c.drag.control, controlsurface.HueAt(ctl, x-cx, y-cy))
	}
}

// knobDragTo turns the knob being dragged by the angle the pointer moved
// round it; fine, with Shift or on the fine cap, a dial a tenth as far. A
// P-unit's detent is a whole step either way: the native rack keeps a value on
// its step, where the page's fine cap moves its slider a tenth of one.
func (c *Canvas) knobDragTo(ctl *racktui.Control, x, y float64, fine bool) {
	cur := math.Atan2(y-c.drag.center[1], x-c.drag.center[0])
	d := controlhand.AngleStep(c.drag.angle, cur)
	c.drag.angle = cur
	scale := 1.0
	if fine {
		scale = controlhand.FineRatio
	}
	switch {
	case controlsurface.HueRing(ctl):
		c.set(c.drag.control, controlsurface.HueAt(ctl, x-c.drag.center[0], y-c.drag.center[1]))
	case ctl.IsSelect:
		c.drag.turned.Add(d * 180 / math.Pi)
		v := ctl.Value
		for dir := c.drag.turned.Step(len(ctl.Options)); dir != 0; dir = c.drag.turned.Step(len(ctl.Options)) {
			step := *ctl
			step.Value = v
			v = controlsurface.OptionStepped(&step, dir, true)
		}
		if v != ctl.Value {
			c.set(c.drag.control, v)
		}
	case ctl.PUnit:
		if n := c.drag.enc.Turn(d, float64(time.Now().UnixMilli())); n != 0 {
			c.set(c.drag.control, controlsurface.Stepped(ctl, n))
		}
	default:
		c.drag.from = controlhand.Clamp(controlhand.DialTurned(c.drag.from, 0, 1, controlhand.SweepDeg(ctl.ID), d, scale), 0, 1)
		c.set(c.drag.control, controlsurface.ValueAtTurn(ctl, c.drag.from))
	}
}
