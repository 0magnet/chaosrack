package rackcanvas

import (
	"image"
	"math"
	"testing"

	"github.com/0magnet/progterm/glterm"
)

// Spreading two fingers zooms the panel about their middle, which stays
// over the same point of the panel, and moving them together scrolls it.
func TestPinchZoomsAboutTheFingersAndScrolls(t *testing.T) {
	c := canvasLookNew(t, true)
	z0 := c.zoom
	mid := [2]float64{400, 300}
	before := c.pagePointAt(mid)
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchStart, X: 400, Y: 300, Dist: 100})
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchMove, X: 400, Y: 300, Dist: 300})
	if c.zoom <= z0*1.3 || c.zoomFit {
		t.Fatalf("fingers three times as far apart zoomed %.3f to %.3f, fitting %v", z0, c.zoom, c.zoomFit)
	}
	c.Draw(image.Pt(900, 700), 1)
	if after := c.pagePointAt(mid); math.Abs(after[0]-before[0]) > 2 || math.Abs(after[1]-before[1]) > 2 {
		t.Errorf("the panel's point under the fingers moved from %v to %v", before, after)
	}
	off := c.offset
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchMove, X: 380, Y: 260, Dist: 300})
	if c.offset[0] != off[0]+20 || c.offset[1] != off[1]+40 {
		t.Errorf("the fingers moving left 20 and up 40 scrolled %v to %v", off, c.offset)
	}
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchEnd})
	if c.pinch.on {
		t.Error("the pinch is still on after it ended")
	}
}

// A pinch drops the knob its first finger was turning: the knob stays where
// it was, and letting go does not step a selector.
func TestPinchDropsTheFirstFingersPress(t *testing.T) {
	c := canvasNew(t)
	i, at := dialInView(t, c)
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.ButtonLeft, Action: glterm.Press})
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchStart, X: float32(at.X), Y: float32(at.Y), Dist: 80})
	v := c.surf.Controls[i].Value
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y - 60), Action: glterm.Move})
	if c.surf.Controls[i].Value != v || c.drag.active {
		t.Errorf("after a pinch began the first finger still turns the knob: %s to %s", v, c.surf.Controls[i].Value)
	}
}

// pagePointAt is the panel's point, in page pixels, under the device point p.
func (c *Canvas) pagePointAt(p [2]float64) [2]float64 {
	return [2]float64{(p[0] - float64(c.rack.Min.X) + c.offset[0]) / c.scale, (p[1] - float64(c.rack.Min.Y) + c.offset[1]) / c.scale}
}

// touchFirstFor sets touch first for one test.
func touchFirstFor(t *testing.T) {
	t.Helper()
	TouchFirstSet(true)
	t.Cleanup(func() { TouchFirstSet(false) })
}

// With touch first a switch is thrown when the finger lifts, and not at all
// when a second finger turns the touch into a pinch.
func TestATouchedSwitchWaitsForTheFingerToLift(t *testing.T) {
	touchFirstFor(t)
	c := canvasLookNew(t, true)
	i, at := controlInView(t, c, func(i int) bool { return c.surf.Controls[i].IsSwitch })
	v := c.surf.Controls[i].Value
	press := glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.ButtonLeft, Action: glterm.Press}
	c.Pointer(press)
	if c.surf.Controls[i].Value != v {
		t.Fatal("the switch was thrown before the finger lifted")
	}
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchStart, X: float32(at.X), Y: float32(at.Y), Dist: 80})
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchEnd})
	if c.surf.Controls[i].Value != v {
		t.Fatal("a pinch that began on the switch threw it")
	}
	c.Pointer(press)
	release := press
	release.Action = glterm.Release
	c.Pointer(release)
	if c.surf.Controls[i].Value == v {
		t.Error("a tap did not throw the switch")
	}
}

// With touch first a knob the first finger began to turn goes back when a
// second finger lands.
func TestAPinchPutsBackTheKnobItsFirstFingerTurned(t *testing.T) {
	touchFirstFor(t)
	c := canvasNew(t)
	i, at := dialInView(t, c)
	v := c.surf.Controls[i].Value
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y), Button: glterm.ButtonLeft, Action: glterm.Press})
	c.Pointer(glterm.MouseEvent{X: float32(at.X), Y: float32(at.Y - 60), Action: glterm.Move})
	if c.surf.Controls[i].Value == v {
		t.Fatal("the drag did not turn the knob")
	}
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchStart, X: float32(at.X), Y: float32(at.Y - 60), Dist: 80})
	if c.surf.Controls[i].Value != v {
		t.Errorf("the knob is at %s after the pinch began, want %s", c.surf.Controls[i].Value, v)
	}
}
