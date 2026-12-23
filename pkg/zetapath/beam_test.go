package zetapath

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// nearest is how near the middle of the picture the drawn path comes, the cross
// there and the dots left out.
func nearest(z *Trace) float64 {
	near := math.Inf(1)
	for i := range z.values {
		if !z.pole(i) {
			p := z.place(i)
			near = min(near, math.Hypot(p[0], p[1]))
		}
	}
	return near
}

// The path goes through the middle on the line at one half, wherever there is a
// zero, and misses it to either side.
func TestPathGoesThroughTheMiddle(t *testing.T) {
	for _, from := range []float64{0, 100, 527.3, FromMax} {
		z := NewTrace()
		z.From = from
		z.Advance(0)
		if z.Zeros() == 0 || nearest(z) > 1e-9 {
			t.Errorf("from %v, %d zeros, the path misses the middle by %v", from, z.Zeros(), nearest(z))
		}
		for _, sigma := range []float64{0.45, 0.49, 0.51, 0.6} {
			z.Sigma = sigma
			z.Advance(0)
			if nearest(z) < 1e-4 {
				t.Errorf("from %v at %v the path comes within %v of the middle", from, sigma, nearest(z))
			}
		}
	}
}

func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for _, from := range []float64{0, 0.3, 14, 1000} {
		for _, sigma := range []float64{0, 0.5, 1, 1.5} {
			for _, solid := range []bool{false, true} {
				for _, long := range []float64{LongMin, 54, LongMax} {
					z := NewTrace()
					z.From, z.Sigma, z.Solid, z.Long, z.Names = from, sigma, solid, long, true
					z.Beam(&path)
					if n := path.Len(); n < 30 || n > 65535 {
						t.Errorf("%v %v: %d places", from, sigma, n)
					}
					for i := range path.Len() {
						v := path.Vertices[4*i:]
						if r := math.Hypot(float64(v[0]), float64(v[1])); !(r < 2*Extent) || !(v[3] >= 0 && v[3] <= 1) {
							t.Fatalf("%v %v: a place %v out, colored %v", from, sigma, r, v[3])
						}
					}
				}
			}
		}
	}
}

// The sound is the path evenly in height, there and back without a jump, and
// the number 2 is a tone in it at the pitch the manual gives.
func TestCycleIsThePath(t *testing.T) {
	z := NewTrace()
	z.From = 200
	c := z.Cycle()
	n := len(c.Places)
	for i := range c.Places {
		a, b := c.Places[i], c.Places[(i+1)%n]
		if d := math.Hypot(a[0]-b[0], a[1]-b[1]); d > 0.2 {
			t.Fatalf("a jump of %v at %d", d, i)
		}
	}
	seconds := 1 / c.Hz / 2 // the way up
	power := func(hz float64) float64 {
		var x, y, all float64
		for i, p := range c.Places[:n/2] {
			sin, cos := math.Sincos(2 * math.Pi * hz * seconds * float64(i) / float64(n/2))
			window := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n/2))
			x, y, all = x+window*(p[0]*cos-p[1]*sin), y+window*(p[1]*cos+p[0]*sin), all+window
		}
		return math.Hypot(x, y) / all
	}
	two := cycleSpeed * math.Ln2 / (2 * math.Pi)
	if at, beside := power(two), power(two*0.7); at < 3*beside {
		t.Errorf("%v at %v Hz and %v beside it", at, two, beside)
	}
}

func BenchmarkTrace(b *testing.B) {
	// Between 999 and 1000, so that each time is a new stretch.
	z := NewTrace()
	z.From = 1000
	for b.Loop() {
		z.From = 1999 - z.From
		z.Advance(0)
	}
}
