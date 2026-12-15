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
		a := rackphone.AreasOf(390, 844, true)
		if c.phone.tabs.Min.Y != int(a.Tabs.Y) || c.rack.Min.Y != int(a.Module.Y) {
			t.Fatalf("page %v: tabs at %v and the module at %v, want %v and %v", page, c.phone.tabs, c.rack, a.Tabs.Y, a.Module.Y)
		}
		_, _, bw, _ := c.phoneBox(c.rack.Dx())
		if w := bw * c.scale; w < 380 || w > 391 {
			t.Errorf("page %v: the module is drawn %.0f wide in a 390 window", page, w)
		}
		from, swiped := c.phone.spot, false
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
		want := from
		want.Page++
		if c.phone.spot != want && c.phone.spot != (rackphone.Spot{Module: from.Module + 1}) {
			t.Errorf("page %v: a swipe left showed %+v after %+v", page, c.phone.spot, from)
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

// A module wider than the phone keeps its slots at least SlotMin wide and
// is shown a page at a time; the model's button gives its room to the
// module and takes it back.
func TestPhoneWideModulePagesAndModelButton(t *testing.T) {
	for _, page := range []bool{false, true} {
		c := canvasLookNew(t, page)
		size := image.Pt(390, 844)
		c.Draw(size, 1)
		wide := -1
		for i, m := range c.surf.Layout.Modules {
			if m.Slots > 3 {
				wide = i
				break
			}
		}
		if wide < 0 {
			t.Fatalf("page %v: no module wider than three slots", page)
		}
		for c.phone.spot.Module < wide {
			c.phoneStep(1)
			c.Draw(size, 1)
		}
		m := c.surf.Layout.Modules[wide]
		_, _, bw, _ := c.phoneModuleBox(wide)
		if slot := bw / float64(m.Slots) * c.scale; slot < rackphone.SlotMin-0.5 {
			t.Errorf("page %v: %s's slots %.0f wide, want at least %v", page, m.Title, slot, rackphone.SlotMin)
		}
		pages := len(c.phonePages(wide, c.rack.Dx()).Starts)
		if pages < 2 {
			t.Fatalf("page %v: %s of %d slots in one page", page, m.Title, m.Slots)
		}
		x0 := c.offset[0]
		c.phoneStep(1)
		c.Draw(size, 1)
		if c.phone.spot != (rackphone.Spot{Module: wide, Page: 1}) || c.offset[0] <= x0 {
			t.Errorf("page %v: a step showed %+v at x %v, want %s's second page right of %v", page, c.phone.spot, c.offset[0], m.Title, x0)
		}
		top := c.phone.tabs.Min.Y
		bw2 := rackphone.ButtonsWidth * c.baseScale
		c.phoneTabPress(float64(c.phone.tabs.Max.X) - bw2*3/4)
		c.Draw(size, 1)
		if !c.phone.modelHidden || c.phone.tabs.Min.Y >= top {
			t.Errorf("page %v: the model's button left the tabs at %d, were %d", page, c.phone.tabs.Min.Y, top)
		}
		c.phoneTabPress(float64(c.phone.tabs.Max.X) - bw2*3/4)
		c.Draw(size, 1)
		if c.phone.modelHidden || c.phone.tabs.Min.Y != top {
			t.Errorf("page %v: the model did not come back: tabs at %d, want %d", page, c.phone.tabs.Min.Y, top)
		}
	}
}
