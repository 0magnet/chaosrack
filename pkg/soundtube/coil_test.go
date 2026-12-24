package soundtube

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/quad"
)

// coiled is the beam's path after secs of keys, all in one signal.
func coiled(t *Tube, secs, amp float64, keys ...int) []float32 {
	t.Beamed = true
	hear(t, secs, amp, false, keys...)
	var path beampath.Path
	t.Beam(&path)
	return slices.Clone(path.Vertices)
}

// coilRadius is how far the beam goes from the path it winds round, on average.
func coilRadius(t *Tube, v []float32) float64 {
	sum := 0.0
	for i := 0; i < len(v); i += 4 {
		p, near := vec{float64(v[i]), float64(v[i+1]), float64(v[i+2])}, math.Inf(1)
		for _, r := range t.ribs {
			d := p.plus(r.at, -1)
			near = min(near, d.dot(d))
		}
		sum += math.Sqrt(near)
	}
	return sum / float64(len(v)/4)
}

// The beam's coil is wide where the sound is loud, and the figure it winds
// round keeps its size.
func TestCoilWidthIsLoudness(t *testing.T) {
	loud, soft := New(), New()
	a, b := coilRadius(loud, coiled(loud, 1, 0.25, 60)), coilRadius(soft, coiled(soft, 1, 0.01, 60))
	if a < 1.7*b {
		t.Errorf("28 dB louder is a coil %v wide to %v", a, b)
	}
	if loud.Reach() != soft.Reach() {
		t.Errorf("the view is framed to %v and %v", loud.Reach(), soft.Reach())
	}
	middle := func(tube *Tube) float64 {
		most := 0.0
		for _, r := range tube.ribs {
			most = max(most, math.Sqrt(r.at.dot(r.at)))
		}
		return most
	}
	if a, b := middle(loud), middle(soft); math.Abs(a-b) > 0.05*a {
		t.Errorf("the ring is %v and %v large", a, b)
	}
}

// A held note's coil stands still, turn on turn, and stays within the reach.
func TestCoilStandsStill(t *testing.T) {
	tube := New()
	before := coiled(tube, 1, 0.2, 60)
	after := coiled(tube, 0.55, 0.2, 60)
	for i := range min(len(before), len(after)) / 4 {
		a, b := before[4*i:], after[4*i:]
		if d := math.Hypot(math.Hypot(float64(a[0]-b[0]), float64(a[1]-b[1])), float64(a[2]-b[2])); d > 0.6 {
			t.Fatalf("point %d of %d moved by %v", i, len(before)/4, d)
		}
		if r := math.Hypot(math.Hypot(float64(a[0]), float64(a[1])), float64(a[2])); r > tube.Reach()+1e-3 || a[3] < 0 || a[3] > 1 {
			t.Fatalf("point %d is %v out and colored %v", i, r, a[3])
		}
	}
}

// The longest window of the lowest note is still one line's points.
func TestCoilFitsALine(t *testing.T) {
	tube := New()
	tube.Path.Turns = quad.TurnsMax
	for _, key := range []int{24, 60, 96} {
		if n := len(coiled(tube, 0.5, 0.2, key)) / 4; n > coilPoints+1 || n < 1000 {
			t.Errorf("key %d is %d points", key, n)
		}
	}
}
