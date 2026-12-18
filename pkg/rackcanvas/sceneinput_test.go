package rackcanvas

import (
	"image"
	"testing"

	"github.com/0magnet/progterm/glterm"
)

type sceneActs struct{ kinds []string }

func (s *sceneActs) SceneAct(w, h int, _, x, y float64, kind string, delta float64) error {
	s.kinds = append(s.kinds, kind)
	return nil
}

// A drag on the model's pane turns the model and the wheel there zooms it;
// neither touches a knob or scrolls the rack.
func TestTheModelsPaneTakesADragAndTheWheel(t *testing.T) {
	c := canvasLookNew(t, true)
	acts := &sceneActs{}
	c.sceneOn, c.sceneAvailable, c.sceneActor = true, true, acts
	c.Draw(image.Pt(900, 700), 1)
	p := c.scenePane.Min.Add(c.scenePane.Size().Div(2))
	x, y := float32(p.X), float32(p.Y)
	off := c.offset
	for _, e := range []glterm.MouseEvent{
		{X: x, Y: y, Button: glterm.ButtonLeft, Action: glterm.Press},
		{X: x + 20, Y: y, Action: glterm.Move},
		{X: x + 20, Y: y, Button: glterm.ButtonLeft, Action: glterm.Release},
		{X: x, Y: y, Button: glterm.WheelDown, Action: glterm.Press},
	} {
		c.Pointer(e)
	}
	want := []string{"down", "move", "up", "wheel"}
	if len(acts.kinds) != len(want) {
		t.Fatalf("the pane passed %v, want %v", acts.kinds, want)
	}
	for i := range want {
		if acts.kinds[i] != want[i] {
			t.Fatalf("the pane passed %v, want %v", acts.kinds, want)
		}
	}
	if c.offset != off || c.drag.active {
		t.Errorf("the rack moved to %v, or a drag is held: %+v", c.offset, c.drag)
	}
}

// The wheel over the panel away from a knob scrolls it, as the page's does.
func TestTheWheelOffAKnobScrolls(t *testing.T) {
	c := canvasLookNew(t, true)
	for y := c.content.Min.Y + 10; y < c.content.Max.Y; y += 7 {
		for x := c.content.Min.X + 10; x < c.content.Max.X; x += 7 {
			if c.pageKnobAt(c.deviceToPage(float64(x), float64(y))) {
				continue
			}
			before := c.offset[1]
			c.Pointer(glterm.MouseEvent{X: float32(x), Y: float32(y), Button: glterm.WheelDown, Action: glterm.Press})
			if c.offset[1] <= before {
				t.Fatalf("the wheel at %d, %d did not scroll", x, y)
			}
			return
		}
	}
	t.Fatal("no place off a knob")
}

// A wheel step that says how far it went, as a trackpad's does, scrolls
// that far and not a notch.
func TestTheWheelScrollsAsFarAsItWent(t *testing.T) {
	c := canvasLookNew(t, true)
	x, y := float32(c.content.Max.X-3), float32(c.content.Min.Y+40)
	if c.pageKnobAt(c.deviceToPage(float64(x), float64(y))) {
		t.Fatal("a knob at the panel's right edge")
	}
	before := c.offset[1]
	c.Pointer(glterm.MouseEvent{X: x, Y: y, Button: glterm.WheelDown, Action: glterm.Press, Scroll: 7})
	if got := c.offset[1] - before; got != 7 {
		t.Errorf("a step of 7 pixels scrolled %v", got)
	}
}

// sceneWheels records the wheel deltas the pane passes.
type sceneWheels struct{ deltas []float64 }

func (s *sceneWheels) SceneAct(_, _ int, _, _, _ float64, kind string, delta float64) error {
	if kind == "wheel" {
		s.deltas = append(s.deltas, delta)
	}
	return nil
}

// Two fingers spread on the model's pane zoom the model in, as the page's
// pinch does, and leave the panel's zoom and scroll alone.
func TestAPinchOnThePaneZoomsTheModel(t *testing.T) {
	c := canvasLookNew(t, true)
	wheels := &sceneWheels{}
	c.sceneOn, c.sceneAvailable, c.sceneActor = true, true, wheels
	c.Draw(image.Pt(900, 700), 1)
	p := c.scenePane.Min.Add(c.scenePane.Size().Div(2))
	x, y := float32(p.X), float32(p.Y)
	z, off := c.zoom, c.offset
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchStart, X: x, Y: y, Dist: 100})
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchMove, X: x, Y: y, Dist: 150})
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchMove, X: x + 10, Y: y, Dist: 200})
	c.Pinch(glterm.PinchEvent{Phase: glterm.PinchEnd})
	if len(wheels.deltas) != 2 || wheels.deltas[0] >= 0 || wheels.deltas[1] >= 0 {
		t.Fatalf("spreading on the pane passed wheels %v, want two up (negative)", wheels.deltas)
	}
	if c.zoom != z || c.offset != off {
		t.Errorf("the panel zoomed %v to %v or scrolled %v to %v", z, c.zoom, off, c.offset)
	}
}
