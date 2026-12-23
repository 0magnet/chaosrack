package ellipticcurve

import (
	"math"
	"testing"
)

// sum adds two points by the chord through them and the mirror, knowing nothing
// of the angle.
func sum(c *Smooth, s, t Point) Point {
	slope := (t.Y - s.Y) / (t.X - s.X)
	if s == t {
		slope = (3*s.X*s.X + c.A) / (2 * s.Y)
	}
	x := slope*slope - s.X - t.X
	return Point{X: x, Y: slope*(s.X-x) - s.Y}
}

// curves are the a and b tried: in two pieces, in one, nearly singular ones,
// and secp256k1's.
var curves = [][2]float64{{-3, 1}, {-3, 1.99}, {-3, -1.99}, {-8, 0}, {-1, 0}, {1, 1}, {0, 7}, {0, -7}, {5, -8}, {-3, 2.01}, {-3, -2.01}, {8, 0}, {-0.1, 8}}

// A point is on the curve, and going on by equal steps of the angle is adding
// it by chords again and again.
func TestAngleAddsAsChordsDo(t *testing.T) {
	for _, ab := range curves {
		c := SmoothOf(ab[0], ab[1])
		if c.Singular {
			t.Fatalf("%v is singular", ab)
		}
		for _, turn := range []float64{0.07, 0.131, 0.29, 0.443, 0.612, 0.93} {
			s := Spot{turn, c.Pieces() == 2}
			first := c.At(s)
			byChord := first
			for n := 1; n <= 12; n++ {
				if n > 1 {
					byChord = sum(c, byChord, first)
				}
				p := c.At(s.Times(n))
				size := 1 + math.Abs(p.X*p.X*p.X)
				if off := p.Y*p.Y - (p.X*p.X*p.X + c.A*p.X + c.B); math.Abs(off) > 1e-9*size*(1+math.Abs(c.A)+math.Abs(c.B)) {
					t.Errorf("%v: %d times the point at %v is off the curve by %v", ab, n, turn, off)
				}
				if far := math.Hypot(p.X-byChord.X, (p.Y-byChord.Y)/size); far > 1e-4*size {
					t.Errorf("%v: %d times the point at %v is %v by the angle and %v by chords", ab, n, turn, p, byChord)
				}
			}
		}
	}
}

// y is half the slope of x over the angle's own measure, so the two are
// Weierstrass's function and its derivative.
func TestAngleRunsEvenly(t *testing.T) {
	for _, ab := range curves {
		c := SmoothOf(ab[0], ab[1])
		for _, turn := range []float64{0.2, 0.35, 0.7} {
			s := Spot{turn, c.Pieces() == 2}
			const d = 1e-6
			run := 2 * d * c.period / c.scale
			slope := (c.At(Spot{turn + d, s.Loop}).X - c.At(Spot{turn - d, s.Loop}).X) / run
			if y := c.At(s).Y; math.Abs(slope/2-y) > 1e-5*(1+math.Abs(y)) {
				t.Errorf("%v at %v: x climbs by %v, and y is %v", ab, turn, slope, y)
			}
		}
	}
}

func TestSingularCurves(t *testing.T) {
	for _, c := range []struct {
		a, b     float64
		singular bool
		pieces   int
	}{
		{0, 0, true, 1}, {-3, 2, true, 2}, {-3, -2, true, 2}, {-0.75, 0.25, true, 2},
		{-3, 1.9, false, 2}, {-3, 2.1, false, 1}, {0, 0.1, false, 1}, {0.1, 0, false, 1}, {-0.1, 0, false, 2},
	} {
		s := SmoothOf(c.a, c.b)
		if s.Singular != c.singular || s.Pieces() != c.pieces {
			t.Errorf("%v %v: singular %v in %d pieces", c.a, c.b, s.Singular, s.Pieces())
		}
		for _, x := range s.Roots {
			if off := x*x*x + c.a*x + c.b; math.Abs(off) > 1e-9 {
				t.Errorf("%v %v: %v is no root, by %v", c.a, c.b, x, off)
			}
		}
	}
	if p := SmoothOf(-3, 1).At(Spot{0.25, true}.Times(4)); !p.Infinite {
		t.Errorf("four quarter turns are at %v", p)
	}
}

// Over a prime the points are a group: a sum is on the curve, the order of
// adding does not matter, and every round's length divides the count of all.
func TestPrimeIsGroup(t *testing.T) {
	for _, p := range Primes {
		for _, ab := range [][2]int{{0, 7}, {-3, 1}, {2, 3}, {-8, 8}} {
			c := PrimeOf(p, ab[0], ab[1])
			if c.Singular {
				continue
			}
			all := len(c.Spots) + 1
			// Hasse's bound (Silverman, V.1.1).
			if off := float64(all - p - 1); off*off > 4*float64(p) {
				t.Errorf("%d points over %d", all, p)
			}
			on := map[Remainders]bool{{Infinite: true}: true}
			for _, s := range c.Spots {
				on[s] = true
			}
			for i := 0; i < len(c.Spots); i += 1 + p/40 {
				s := c.Spots[i]
				if n := len(c.Round(s)); all%n != 0 {
					t.Fatalf("%v over %d: %v comes round after %d, of %d points", ab, p, s, n, all)
				}
				for j := 0; j < len(c.Spots); j += 1 + p/20 {
					u, v := c.Spots[j], c.Spots[(i+3*j+1)%len(c.Spots)]
					if !on[c.Add(s, u)] || c.Add(c.Add(s, u), v) != c.Add(s, c.Add(u, v)) || c.Add(s, u) != c.Add(u, s) {
						t.Fatalf("%v over %d: %v, %v and %v do not add up", ab, p, s, u, v)
					}
				}
			}
		}
	}
}
