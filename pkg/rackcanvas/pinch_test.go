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
