package rackcanvas

import (
	"image"
	"strings"
	"testing"

	"github.com/0magnet/progterm/glterm"
)

// A module carried by its header with the left button is where the hand let it go, and the
// press is no press on what is under it.
func TestAHeaderCarriesItsModule(t *testing.T) {
	c := canvasLookNew(t, true)
	at := func(name string) (x, y float64) {
		for _, it := range c.surf.Picture.Items {
			if it != nil && it.H > 400 && it.Fill != nil && strings.Contains(it.Title, " · "+name) {
				return it.X, it.Y
			}
		}
		t.Fatalf("no module %s", name)
		return 0, 0
	}
	x, y := at("Crush")
	overX, overY := at("Sweep")
	c.offset[1] = overY * c.scale
	c.Draw(image.Pt(900, 700), 1)
	event := func(action glterm.Action, x, y float64) {
		r := c.pageToDevice(x, y, 1, 1)
		c.Pointer(glterm.MouseEvent{Action: action, Button: glterm.ButtonLeft, X: float32(r.Min.X), Y: float32(r.Min.Y)})
	}
	event(glterm.Press, x+60, y+8)
	if !c.drag.rack {
		t.Fatal("the header takes no hold")
	}
	event(glterm.Move, overX+30, overY+100)
	event(glterm.Release, overX+30, overY+100)
	if c.drag.rack || c.drag.active {
		t.Error("the hand still holds")
	}
	if _, err := c.surf.Refresh(); err != nil {
		t.Fatal(err)
	}
	if _, nowY := at("Crush"); nowY >= y {
		t.Errorf("Crush is at height %g, and was at %g", nowY, y)
	}
}
