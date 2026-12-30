package rackhost

import (
	"image"
	"testing"
)

// AREA at region has the next drag choose the part to record, then gives the drag back.
func TestADragChoosesTheRegion(t *testing.T) {
	r, _ := idleRack(t, "lorenz")
	set(t, r, "auto-rotate", "0")
	turned := func() [3]float64 {
		gpuFrame(t, r, 400, 200)
		return r.viewAngle
	}
	drag := func(x0, y0, x1, y1 float64) {
		t.Helper()
		for _, at := range []struct {
			x, y float64
			kind string
		}{{x0, y0, "down"}, {(x0 + x1) / 2, (y0 + y1) / 2, "move"}, {x1, y1, "move"}, {x1, y1, "up"}} {
			if err := r.SceneAct(400, 200, 1, at.x, at.y, at.kind, 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	set(t, r, recordRegionSwitch, "1")
	was := turned()
	drag(100, 100, 102, 101)
	if r.region.at.chosen() || !r.region.armed {
		t.Error("a click chose a region")
	}
	drag(300, 150, 100, 50)
	if got := r.region.at.on(image.Pt(400, 200)); got != image.Rect(100, 50, 300, 150) {
		t.Errorf("the region is %v", got)
	}
	if turned() != was {
		t.Error("the drag turned the model too")
	}
	if n := len(r.recordLineCells(400, 200)); n != 4 {
		t.Errorf("a line of %d sides round it", n)
	}
	f := gpuFrame(t, r, 400, 200)
	if f.Take != nil {
		t.Error("a frame is asked for with no take running")
	}
	drag(20, 20, 380, 180)
	if got := r.region.at.on(image.Pt(400, 200)); got != image.Rect(100, 50, 300, 150) {
		t.Errorf("a later drag moved the region to %v", got)
	}
	if turned() == was {
		t.Error("the later drag does not turn the model")
	}
	set(t, r, recordRegionSwitch, "0")
	if r.region.at.chosen() || len(r.recordLineCells(400, 200)) != 0 {
		t.Error("the region stays with AREA at full")
	}
}

// The part of a scene a take has keeps the take's size, and a window made another size
// fits in it.
func TestATakeKeepsItsSizeAsTheWindowDoesNot(t *testing.T) {
	half := recordArea{0.25, 0.25, 0.75, 0.75}
	for _, c := range []struct {
		area        recordArea
		whole, size image.Point
		crop        image.Point
	}{
		{recordArea{}, image.Pt(1001, 701), image.Pt(1000, 700), image.Pt(1000, 700)},
		{half, image.Pt(1000, 700), image.Pt(500, 350), image.Pt(500, 350)},
		{recordArea{}, image.Pt(500, 350), image.Pt(1000, 700), image.Pt(1000, 700)},
		{recordArea{}, image.Pt(700, 700), image.Pt(1000, 700), image.Pt(700, 700)},
		{half, image.Pt(2000, 700), image.Pt(500, 350), image.Pt(500, 175)},
	} {
		drawn, crop := recordFit(c.area, c.whole, c.size)
		if crop.Size() != c.crop || !crop.In(image.Rectangle{Max: drawn}) {
			t.Errorf("%v of %v for %v: %v of %v, want %v", c.area, c.whole, c.size, crop, drawn, c.crop)
		}
	}
}
