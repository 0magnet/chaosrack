package rackhost

import (
	"math"
	"testing"
)

// A hand on a dot of the Rubber Bands moves the dot and leaves the view, and
// one off them turns the view.
func TestBandsDotDragged(t *testing.T) {
	const w, h = 480, 270
	for _, dim := range []string{"0", "1"} {
		o := chordRack(t, bandsKey)
		set(t, o.r, "bands-dim", dim)
		framesFor(t, o, 0.2)
		draw := func() {
			t.Helper()
			if _, _, _, err := o.Frame(w, h, nil, nil); err != nil {
				t.Fatal(err)
			}
		}
		draw()
		r := o.r
		at := func(i int) (x, y float64) {
			r.mu.Lock()
			defer r.mu.Unlock()
			d := &r.scene.bands
			x, y, _ = d.view.PointPlace(r.analyzers.figures[bandsKey].fig.(bandsDots).BeadsShown()[i], d.w, d.h, d.reach)
			return x, y
		}
		act := func(kind string, x, y float64) {
			t.Helper()
			if err := r.SceneAct(w, h, 1, x, y, kind, 0); err != nil {
				t.Fatal(err)
			}
		}
		x, y := at(1)
		act("down", x, y)
		if !r.scene.bands.held {
			t.Fatalf("3-D %s: a press on a dot does not take it", dim)
		}
		act("move", x+30, y+20)
		draw()
		if gx, gy := at(1); math.Hypot(gx-x-30, gy-y-20) > 3 {
			t.Errorf("3-D %s: dragged to %.0f, %.0f, the dot is at %.0f, %.0f", dim, x+30, y+20, gx, gy)
		}
		act("up", x+30, y+20)
		if r.scene.dragging || r.scene.bands.held {
			t.Errorf("3-D %s: the hand still has something", dim)
		}
		act("down", 3, 3)
		if !r.scene.dragging {
			t.Errorf("3-D %s: a press off the dots does not turn the view", dim)
		}
		act("up", 3, 3)
	}
}
