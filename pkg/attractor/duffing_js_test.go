//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// The page's Duffing generator fills the trail with the ring, measured as
// warmCenter measures a frame so no GL is needed.
func TestThePageDrawsTheDuffingRing(t *testing.T) {
	gen := modeGenerate["duffing"]
	if gen == nil {
		t.Fatal("duffing has no page generator")
	}
	savedMode, savedWarm, savedInteg := run.selectedMode, centerWarm, integ3DMode
	t.Cleanup(func() { run.selectedMode, centerWarm, integ3DMode = savedMode, savedWarm, savedInteg })
	run.selectedMode = "duffing"
	centerWarm.on = true
	for range 3 {
		gen()
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := range sim.steps {
		x, y, z := float64(sim.vertBuf[4*i]), float64(sim.vertBuf[4*i+1]), float64(sim.vertBuf[4*i+2])
		r := math.Hypot(x, z) - dynamics.DuffingRing
		if !(math.Abs(r) < 3 && math.Abs(y) < 3) {
			t.Fatalf("vertex %d at (%v, %v, %v) is off the ring", i, x, y, z)
		}
		lo, hi = min(lo, r), max(hi, r)
	}
	if lo > -0.5 || hi < 0.5 {
		t.Errorf("the trail spans x from %.2f to %.2f: not both wells", lo, hi)
	}
}

// A link to the Duffing ring carries every constant turned off its default
// under a key that names that constant's control, at its value.
func TestTheDuffingLinkRoundTrips(t *testing.T) {
	ps := attractorParams["duffing"]
	saved := make([]float32, len(ps))
	for i, p := range ps {
		saved[i] = *p.Value
	}
	savedMode := run.selectedMode
	t.Cleanup(func() {
		run.selectedMode = savedMode
		for i, p := range ps {
			*p.Value = saved[i]
		}
	})
	run.selectedMode = "duffing"
	want := map[string]float32{}
	for i, p := range ps {
		if p.Label == "intg" {
			continue
		}
		*p.Value = p.Min + (p.Max-p.Min)*float32(i+1)/float32(len(ps)+1)
		if *p.Value == p.Def {
			*p.Value += p.Step // a link leaves out what is at its default
		}
		want[p.ID] = *p.Value
	}
	var b strings.Builder
	writeParams(&b)
	got := map[string]float32{}
	for _, kv := range strings.Split(strings.TrimPrefix(b.String(), "&"), "&") {
		k, v, _ := strings.Cut(kv, "=")
		f, ok := linkFloat(v)
		if !ok {
			t.Fatalf("%q is not a number", kv)
		}
		got["duffing-"+strings.TrimPrefix(k, "p.")] = float32(f)
	}
	for id, v := range want {
		if g, ok := got[id]; !ok || math.Abs(float64(g-v)) > 1e-5*max(1, math.Abs(float64(v))) {
			t.Errorf("%s=%v reads back from the link %q as %v", id, v, b.String(), g)
		}
	}
}
