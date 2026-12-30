package rackhost

import (
	"testing"
	"time"
)

// With auto-rotate off and the rates at 0 nothing turns the model, whatever the model.
func TestAutoRotateOffHoldsTheModel(t *testing.T) {
	r, c := idleRack(t, "globe")
	for _, key := range []string{"globe", "torus", "lorenz", "polyhedron"} {
		set(t, r, r.selector, key, "auto-rotate", "1")
		for range 5 {
			c.t = c.t.Add(50 * time.Millisecond)
			frame(t, r)
		}
		set(t, r, "auto-rotate", "0")
		frame(t, r)
		at := r.viewAngle
		for range 10 {
			c.t = c.t.Add(50 * time.Millisecond)
			frame(t, r)
		}
		if r.viewAngle != at {
			t.Errorf("%s turned from %v to %v", key, at, r.viewAngle)
		}
	}
}
