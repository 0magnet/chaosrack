package rackhost

import (
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// The diagram is of the constants on the panel: turned after it is drawn,
// it is swept again, and is the one a rack opened at that value draws.
func TestTheBifurcationFollowsTheConstants(t *testing.T) {
	defer dynamics.ResetParams()
	diagram := func(r *Rack) (out [][2]float32) {
		r.analyzers.bif.sweep.Points(1<<30, func(_ int, x, y, _ float32) { out = append(out, [2]float32{x, y}) })
		return out
	}
	drawn := func(sigma string) (*Rack, *clock) {
		dynamics.ResetParams()
		r, c := idleRack(t, "lorenz")
		set(t, r, "lorenz-s", sigma)
		watch(t, r, c, 0.05)
		set(t, r, r.selector, "bifurcation")
		watch(t, r, c, 0.05)        // SWEEP lists the flow's constants once it is shown
		set(t, r, "bif-sweep", "2") // rho
		watch(t, r, c, 10)
		return r, c
	}
	fresh, _ := drawn("20")
	want := diagram(fresh)
	r, c := drawn("10")
	before := diagram(r)
	set(t, r, "lorenz-s", "20")
	watch(t, r, c, 10)
	after := diagram(r)
	if !r.analyzers.bif.sweep.Done() {
		t.Fatal("the sweep did not finish")
	}
	if slices.Equal(after, before) {
		t.Error("the diagram did not follow sigma from 10 to 20")
	} else if !slices.Equal(after, want) {
		t.Error("the diagram swept again is not the one drawn at sigma 20")
	}
}
