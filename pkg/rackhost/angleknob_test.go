package rackhost

import (
	"math"
	"testing"
)

// A hand on the Y angle knob stops the spin and auto-rotate, and turns the model
// and no other axis.
func TestTheAngleKnobTurnsTheModel(t *testing.T) {
	r := newRack(t)
	for id, v := range map[string]string{"rotation-controls-y": "0.5", "rotation-controls-x": "0.2", "auto-rotate": "1"} {
		if err := r.Set(id, v); err != nil {
			t.Fatal(err)
		}
	}
	was := r.scene.angle
	if err := r.AngleGrab("rotation-controls-y"); err != nil {
		t.Fatal(err)
	}
	r.AngleTurn("rotation-controls-y", math.Pi/2)
	if x, y, auto := r.value("rotation-controls-x"), r.value("rotation-controls-y"), r.value("auto-rotate"); x != "0.2" || y != "0" || auto != "0" {
		t.Errorf("the rates are %s and %s and auto-rotate %s, want 0.2, 0 and 0", x, y, auto)
	}
	if got := r.scene.angle[1] - was[1]; math.Abs(got-math.Pi/2) > 1e-9 || r.scene.angle[0] != was[0] {
		t.Errorf("the model went from %v to %v", was, r.scene.angle)
	}
}

// The step knob of a selector kept as a number is dark, and turns nothing.
func TestASettingsStepKnobIsDead(t *testing.T) {
	r := newRack(t)
	if err := r.Set(r.selector, "lorenz"); err != nil {
		t.Fatal(err)
	}
	box, ok := r.pic.Ctls["lorenz-intg"]
	if !ok {
		t.Fatal("lorenz-intg is no selector on the panel")
	}
	c := &r.ctls[r.byID["lorenz-intg"]]
	step := c.Step
	for _, it := range r.pic.Items {
		if it == nil || it.Mark != "stepknob" || !inside(it, box) {
			continue
		}
		if err := r.Act(0, it.X+it.W/2, it.Y+it.H/2, "wheel", -1); err != nil {
			t.Fatal(err)
		}
		if c.Step != step || c.Value != "0" {
			t.Errorf("it went to step %v and value %s", c.Step, c.Value)
		}
		return
	}
	t.Error("lorenz-intg has no step knob")
}
