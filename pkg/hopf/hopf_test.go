package hopf

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

func cross(a, b beampath.Point) beampath.Point {
	return beampath.Point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func dot(a, b beampath.Point) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func less(a, b beampath.Point) beampath.Point {
	return beampath.Point{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

// circleOf is the circle through three places of a ring: its middle, its axis
// and its radius.
func circleOf(r Ring, turn float64) (mid, axis beampath.Point, radius float64) {
	a, b, c := r.At(0.05, turn), r.At(0.39, turn), r.At(0.71, turn)
	u, v := less(b, a), less(c, a)
	axis = cross(u, v)
	n := dot(axis, axis)
	p, q := cross(axis, u), cross(v, axis)
	for i := range mid {
		mid[i] = a[i] + (dot(v, v)*p[i]+dot(u, u)*q[i])/(2*n)
	}
	for i := range axis {
		axis[i] /= math.Sqrt(n)
	}
	return mid, axis, length(less(a, mid))
}

// linked counts how often ring b goes through the disk of ring a, one way less
// the other.
func linked(a, b Ring, turn float64) int {
	mid, axis, radius := circleOf(a, turn)
	const steps = 4000
	count := 0
	was := b.At(0, turn)
	for i := 1; i <= steps; i++ {
		now := b.At(float64(i)/steps, turn)
		from, to := dot(less(was, mid), axis), dot(less(now, mid), axis)
		if (from < 0) != (to < 0) {
			var at beampath.Point
			for k := range at {
				at[k] = was[k] + (now[k]-was[k])*from/(from-to)
			}
			if length(less(at, mid)) < radius {
				if to > from {
					count++
				} else {
					count--
				}
			}
		}
		was = now
	}
	return count
}

// Every ring is a circle, and any two are linked once and the same way round,
// however they are turned.
func TestRingsAreLinkedCircles(t *testing.T) {
	r := NewRings()
	r.Count, r.Tori = 7, 3
	for _, turn := range []float64{0, 25, 100, 215} {
		r.Turn = turn
		r.lay()
		for i, ring := range r.rings {
			mid, axis, radius := circleOf(ring, turn/360)
			for k := range 40 {
				off := less(ring.At(float64(k)/40, turn/360), mid)
				if math.Abs(length(off)-radius) > 1e-6*radius*radius || math.Abs(dot(off, axis)) > 1e-6*radius*radius {
					t.Fatalf("turn %v: ring %d is no circle", turn, i)
				}
			}
			for j, other := range r.rings[:i] {
				if n := linked(ring, other, turn/360); n != 1 && n != -1 {
					t.Errorf("turn %v: rings %d and %d are linked %d times", turn, i, j, n)
				}
			}
		}
	}
	if n := r.LinkCount(); n != 210 {
		t.Errorf("21 rings have %d links", n)
	}
}

// A torus of rings is a torus: without a turn, all are as far from its middle
// circle.
func TestRingsLieOnATorus(t *testing.T) {
	r := NewRings()
	r.Latitude = 20
	r.lay()
	sin, cos := math.Sincos(math.Pi * (0.25 + 20.0/360))
	for _, ring := range r.rings {
		for k := range 50 {
			p := ring.At(float64(k)/50, 0)
			if off := math.Hypot(math.Hypot(p[0], p[2])-1/cos, p[1]); math.Abs(off-sin/cos) > 1e-9 {
				t.Fatalf("it is %v from the middle circle, want %v", off, sin/cos)
			}
		}
	}
}

func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for _, count := range []int{1, 12, CountMax} {
		for _, tori := range []int{1, ToriMax} {
			for _, latitude := range []float64{-LatitudeMax, 0, LatitudeMax} {
				for turn := 0.0; turn < 360; turn += 45 {
					r := NewRings()
					r.Count, r.Tori, r.Latitude, r.Turn = count, tori, latitude, turn
					r.Beam(&path)
					if n := path.Len(); n < 20 || n > 65535 {
						t.Errorf("%d places", n)
					}
					wide := 0.0
					for i := range path.Len() {
						v := path.Vertices[4*i:]
						wide = max(wide, length(beampath.Point{float64(v[0]), float64(v[1]), float64(v[2])}))
					}
					if wide > Extent || wide < 0.7*Extent {
						t.Errorf("%d on %d tori at %v turned %v reach %v", count, tori, latitude, turn, wide)
					}
				}
			}
		}
	}
}

// The sound runs on without a jump, one ring or all, and is as loud wherever
// the turn has it, to within a half.
func TestCycleHasNoJumps(t *testing.T) {
	for _, tori := range []int{1, 3} {
		for _, picked := range []int{0, 1, 5} {
			low, high := math.Inf(1), 0.0
			for turn := 0.0; turn < 360; turn += 5 {
				r := NewRings()
				r.Tori, r.Picked, r.Turn = tori, picked, turn
				places := r.Cycle().Places
				power, mean := 0.0, beampath.Point{}
				for i, p := range places {
					if step := length(less(places[(i+1)%len(places)], p)); step > 0.6 {
						t.Fatalf("%d tori, ring %d, turn %v: a step of %v at %d of %d", tori, picked, turn, step, i, len(places))
					}
					for a := range mean {
						mean[a] += p[a] / float64(len(places))
					}
					power += dot(p, p) / float64(len(places))
				}
				power = math.Sqrt(power - dot(mean, mean))
				low, high = min(low, power), max(high, power)
			}
			if high > 2*low {
				t.Errorf("%d tori, ring %d: the loudness goes from %v to %v", tori, picked, low, high)
			}
		}
	}
}

// Three notes light three rings, an octave the same one, or on more tori the
// one on the next.
func TestNotesLightRings(t *testing.T) {
	brightest := func(tori int, keys ...int) (out []int) {
		r := NewRings()
		r.Tori, r.Picked = tori, 0
		for range 40 {
			r.Press(keys, nil)
			r.Advance(1.0 / 60)
		}
		for i, l := range r.lit() {
			if l > 0.5 {
				out = append(out, i)
			}
		}
		return out
	}
	same := func(got []int, want ...int) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("lit %v, want %v", got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("lit %v, want %v", got, want)
			}
		}
	}
	same(brightest(1, 60, 64, 67), 0, 8, 14)
	same(brightest(1, 60, 72), 0)
	same(brightest(3, 60, 72), 0, 24)
}
