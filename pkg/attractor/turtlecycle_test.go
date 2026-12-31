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

// LAG opens the figure of a source with one channel, and leaves a pair alone.
func TestTheLagOfTheScopeInside(t *testing.T) {
	g, lag := NewInsideModel("xy"), 1.
	knob := func(id string) float64 {
		if id == "xy-lag" {
			return lag
		}
		return InsideKnob("xy")(id)
	}
	apart := func(mono bool) (most float64) {
		f := &GridModelFrame{Seconds: 1. / 60, Rate: 48000, Trail: 2000, Cells: 1, Mono: mono, Window: func(n int) (l, r []float32) {
			for i := range n {
				l = append(l, float32(math.Sin(float64(i)/20)))
			}
			return l, l
		}}
		for _, p := range g.Next(f, knob).Points {
			most = max(most, math.Abs(p[0]-p[1]))
		}
		return most
	}
	if both, one := apart(false), apart(true); both > 1e-6 || one < 0.1 {
		t.Errorf("two channels alike are %v apart, and one with LAG %v", both, one)
	}
}
