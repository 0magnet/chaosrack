package attractor

import (
	"math"
	"testing"
)

func TestTurtleCycle(t *testing.T) {
	var c TurtleCycle
	for _, step := range []struct {
		mod, secs, now float64
		next           int
		due            bool
	}{
		{300, 2, 10, 0, false},
		{300, 2, 11.9, 0, false},
		{300, 2, 12, 301, true},
		{301, 0, 13, 0, false}, // paused, which starts the wait again
		{301, 2, 14.5, 0, false},
		{TurtleModTop, 2, 16.5, 1, true},
	} {
		if next, due := c.Next(step.mod, step.secs, step.now); next != step.next || due != step.due {
			t.Errorf("at %v: %d, %v", step.now, next, due)
		}
	}
}

// A Turtle inside with VIEW on end has its axis toward the viewer, and its angles turn it
// from there.
func TestInsidePoseOfTheTurtle(t *testing.T) {
	g := NewInsideModel("turtle")
	at := 0.0
	knob := func(id string) float64 {
		if id == "turtle-view" {
			return at
		}
		return InsideKnob("turtle")(id)
	}
	g.Next(&GridModelFrame{Seconds: 1. / 60, Steps: 1, Scale: 1, Trail: 200, Cells: 1}, knob)
	if g.InsidePose(knob) != nil {
		t.Error("free asks for a pose")
	}
	axis, advances := g.turtle.Axis()
	if !advances {
		t.Fatal("the walk has no axis")
	}
	at = 1
	view := InsideView{Size: 100, Knob: knob, Pose: g.InsidePose(knob)}
	if seen := view.Turn("turtle", turnIdentity).Of(unit(axis)); math.Abs(seen[2]-1) > 1e-9 {
		t.Errorf("end-on the axis is toward %v", seen)
	}
	view.Angles[1] = 90
	if seen := view.Turn("turtle", turnIdentity).Of(unit(axis)); math.Abs(seen[0]-1) > 1e-9 {
		t.Errorf("a quarter turn from there it is toward %v", seen)
	}
}
