package rackcanvas

import (
	"image"
	"testing"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/rackphone"
)

// A narrow upright window shows one module as wide as it under the tabs,
// and a swipe to the left shows the next.
func TestPhoneShowsOneModuleAndSwipes(t *testing.T) {
	for _, page := range []bool{false, true} {
		c := canvasLookNew(t, page)
		size := image.Pt(390, 844)
		c.Draw(size, 1)
		if !c.phone.on {
			t.Fatalf("page %v: a 390 by 844 window is not laid out as a phone", page)
		}
		a := rackphone.AreasOf(390, 844)
		if c.phone.tabs.Min.Y != int(a.Tabs.Y) || c.rack.Min.Y != int(a.Module.Y) {
			t.Fatalf("page %v: tabs at %v and the module at %v, want %v and %v", page, c.phone.tabs, c.rack, a.Tabs.Y, a.Module.Y)
		}
		_, _, bw, _ := c.phoneBox()
		if w := bw * c.scale; w < 380 || w > 391 {
			t.Errorf("page %v: the module is drawn %.0f wide in a 390 window", page, w)
		}
		from, swiped := c.phone.cur, false
		for y := float32(c.rack.Min.Y + 4); y < float32(c.rack.Max.Y) && !swiped; y += 8 {
			c.Pointer(glterm.MouseEvent{Action: glterm.Move, X: 300, Y: y})
			c.Pointer(glterm.MouseEvent{Action: glterm.Press, Button: glterm.ButtonLeft, X: 300, Y: y})
			swiped = c.drag.pan
			c.Pointer(glterm.MouseEvent{Action: glterm.Move, X: 200, Y: y + 5})
			c.Pointer(glterm.MouseEvent{Action: glterm.Release, Button: glterm.ButtonLeft, X: 150, Y: y + 5})
		}
		if !swiped {
			t.Fatalf("page %v: nowhere in the module to swipe", page)
		}
		if c.phone.cur != from+1 {
			t.Errorf("page %v: a swipe left showed module %d after %d", page, c.phone.cur, from)
		}
		c.phoneTabPress(float64(c.phone.tabs.Max.X - 5))
		c.Draw(size, 1)
		if c.phone.on || !c.phone.offer {
			t.Fatalf("page %v: ▦ left the phone layout on, or no ▯ to come back by", page)
		}
		at := c.phone.back.Min.Add(c.phone.back.Size().Div(2))
		c.Pointer(glterm.MouseEvent{Action: glterm.Press, Button: glterm.ButtonLeft, X: float32(at.X), Y: float32(at.Y)})
		c.Pointer(glterm.MouseEvent{Action: glterm.Release, Button: glterm.ButtonLeft, X: float32(at.X), Y: float32(at.Y)})
		c.Draw(size, 1)
		if !c.phone.on {
			t.Errorf("page %v: ▯ did not bring the phone layout back", page)
		}
	}
}

// A wide window keeps the whole rack.
func TestPhoneOffWide(t *testing.T) {
	c := canvasNew(t)
	if c.phone.on {
		t.Fatal("a 900 by 700 window is laid out as a phone")
	}
}
