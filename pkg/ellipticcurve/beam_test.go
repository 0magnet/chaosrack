package ellipticcurve

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// Every setting makes a path in the picture, the singular curves and the steps
// that end at infinity with them.
func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for _, ab := range append([][2]float64{{0, 0}, {-3, 2}, {-3, -2}, {-8, 8}, {8, 8}, {-8, -8}, {0.1, 0}}, curves...) {
		for _, spot := range []float64{0, 0.25, 0.35, 0.5, 1} {
			for _, dotted := range []bool{false, true} {
				for prime := range Primes {
					if prime > 0 && !dotted {
						break
					}
					d := NewAdder()
					d.A, d.B, d.Spot, d.Dotted, d.Prime, d.Names, d.Steps = ab[0], ab[1], spot, dotted, prime, true, StepsMax
					d.Advance(1e-3)
					d.Beam(&path)
					if n := path.Len(); n < 2 || n > 65535 {
						t.Errorf("%v: %d places", ab, n)
					}
					for i := range path.Len() {
						v := path.Vertices[4*i:]
						if r := max(math.Abs(float64(v[0])), math.Abs(float64(v[1]))); !(r < 1.2*Extent) {
							t.Fatalf("%v at %v: a place %v out", ab, spot, r)
						}
					}
					for _, p := range d.Cycle().Places {
						if !(math.Abs(p[0]) <= 1.0001 && math.Abs(p[1]) <= 1.0001) {
							t.Fatalf("%v at %v: a sample of %v", ab, spot, p)
						}
					}
				}
			}
		}
	}
}

// The chord drawn ends at the third place on the curve, right across the mirror
// from the sum.
func TestChordEndsAcrossFromTheSum(t *testing.T) {
	d := NewAdder()
	d.Steps = 1
	d.Advance(0)
	for n := 2; n <= 5; n++ {
		var path beampath.Path
		d.chord(&path, n, 1)
		p := d.smooth.At(d.spot().Times(n))
		at, across := d.framed().place(p.X, p.Y), d.framed().place(p.X, -p.Y)
		if math.Abs(at[1]) > frameSide || math.Abs(at[0]) > frameSide {
			continue
		}
		place := func(i int) [2]float64 {
			v := path.Vertices[4*i:]
			return [2]float64{float64(v[0]), float64(v[1])}
		}
		near := func(a [2]float64, b beampath.Point) bool { return math.Hypot(a[0]-b[0], a[1]-b[1]) < 1e-5 }
		if !near(place(1), across) || !near(place(path.Len()-1), at) {
			t.Errorf("step %d goes to %v and then %v, want %v and %v", n, place(1), place(path.Len()-1), across, at)
		}
	}
}
