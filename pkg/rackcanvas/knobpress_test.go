package rackcanvas

import (
	"image"
	"math"
	"strconv"
	"testing"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// stepKnobOf is a dial with a step knob: its control, the step knob's place and
// that of its own knob.
func stepKnobOf(t *testing.T, c *Canvas) (i int, step, knob image.Point) {
	t.Helper()
	for i := range c.surf.Controls {
		ctl := &c.surf.Controls[i]
		if !ctl.PUnit || ctl.IsSelect || ctl.Max <= ctl.Min || !c.knobHand(ctl).FineCap {
			continue
		}
		box := c.surf.Picture.Ctls[ctl.ID]
		var small, large *rackpic.Item
		for _, it := range c.surf.Picture.Items {
			if it == nil || !itemIn(it.X+it.W/2, it.Y+it.H/2, box) {
				continue
			}
			if it.Mark == "stepknob" {
				small = it
			} else if k := c.pageKnobItem(it.X+it.W/2, it.Y+it.H/2); k >= 0 && (large == nil || c.surf.Picture.Items[k].W > large.W) {
				large = c.surf.Picture.Items[k]
			}
		}
		if small != nil && large != nil {
			at := itemAt(t, c, ctl.ID, large)
			// On the ring, off the fine cap.
			at.X += int(0.4 * large.W * c.scale)
			return i, itemAt(t, c, ctl.ID, small), at
		}
	}
	t.Fatal("no dial with a step knob")
	return 0, image.Point{}, image.Point{}
}

func press(c *Canvas, at image.Point, b glterm.Button, mods glterm.Mods) {
	e := glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Action: glterm.Move}
	c.Pointer(e)
	e.Button, e.Mods, e.Action = b, mods, glterm.Press
	c.Pointer(e)
	e.Action = glterm.Release
	c.Pointer(e)
}

// Ctrl and a click put back what the knob under it turns: the value, or the step.
func TestCtrlAndAClickPutTheDefaultBack(t *testing.T) {
	c := canvasLookNew(t, true)
	i, step, knob := stepKnobOf(t, c)
	ctl := &c.surf.Controls[i]
	k, home, was := c.knobHand(ctl), controlsurface.Default(ctl), ctl.Step
	v := k.Text(k.Nudged(k.Nudged(controlsurface.Number(ctl), true, false), true, false))
	c.set(i, v)
	press(c, step, glterm.ButtonLeft, glterm.Ctrl)
	if ctl.Value != v {
		t.Errorf("%s: a click with Ctrl on its step knob made it %s, not %s", ctl.ID, ctl.Value, v)
	}
	c.Pointer(glterm.MouseEvent{X: float32(step.X), Y: float32(step.Y), Button: glterm.WheelDown, Action: glterm.Press})
	if got := c.knobHand(ctl).Step; got == was {
		t.Fatalf("%s: a notch left its step at %v", ctl.ID, got)
	}
	press(c, step, glterm.ButtonLeft, glterm.Ctrl)
	if got := c.knobHand(ctl).Step; math.Abs(got-was) > was*1e-9 {
		t.Errorf("%s: Ctrl and a click left its step at %v, not %v", ctl.ID, got, was)
	}
	press(c, knob, glterm.ButtonLeft, glterm.Ctrl)
	if ctl.Value != home {
		t.Errorf("%s: Ctrl and a click left it at %s, not %s", ctl.ID, ctl.Value, home)
	}
}

// The right button turns nothing, a selector neither.
func TestTheRightButtonTurnsNothing(t *testing.T) {
	c := canvasLookNew(t, true)
	was := map[string]string{}
	for i := range c.surf.Controls {
		ctl := &c.surf.Controls[i]
		if !ctl.PUnit || c.probePlace(ctl.ID).Err != "" {
			continue
		}
		cell, box := c.probePlace(ctl.ID), c.surf.Picture.Ctls[ctl.ID]
		was[ctl.ID] = ctl.Value
		press(c, image.Pt(int(cell.X+box[2]/2*cell.Scale), int(cell.Y+box[3]/2*cell.Scale)), glterm.ButtonRight, 0)
		if ctl.Value != was[ctl.ID] {
			t.Errorf("%s went from %s to %s", ctl.ID, was[ctl.ID], ctl.Value)
		}
	}
	if len(was) == 0 {
		t.Fatal("nothing was pressed")
	}
}

// A touchpad turns a knob a step for each notch it slides, not for each event.
func TestATouchpadTurnsAStepANotch(t *testing.T) {
	c := canvasLookNew(t, true)
	i, _, knob := stepKnobOf(t, c)
	ctl := &c.surf.Controls[i]
	k := c.knobHand(ctl)
	from := k.Lo + 2*k.Step
	c.set(i, k.Text(from))
	for range 50 {
		c.Pointer(glterm.MouseEvent{X: float32(knob.X), Y: float32(knob.Y), Button: glterm.WheelUp, Action: glterm.Press, Scroll: float32(-controlhand.WheelNotchPx / 25 * c.baseScale)})
	}
	want := k.Nudged(k.Nudged(from, true, false), true, false)
	if got, _ := strconv.ParseFloat(ctl.Value, 64); math.Abs(got-want) > k.Step/100 { //nolint:errcheck // 0 is not want
		t.Errorf("%s: two notches in 50 slides went from %v to %s, want %v", ctl.ID, from, ctl.Value, want)
	}
}
