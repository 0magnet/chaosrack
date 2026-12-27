package curlicue

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

func far(p [2]float64) float64 { return math.Hypot(p[0], p[1]) }

// The turn from one step to the next grows by theta each time.
func TestTheTurnGrowsEvenly(t *testing.T) {
	const theta = 0.2371
	turn := func(n int) float64 { return Way(theta, n+1) - Way(theta, n) }
	for n := range 3000 {
		grown := turn(n+1) - turn(n) - theta
		if math.Abs(grown-math.Round(grown)) > 1e-8 {
			t.Fatalf("at step %d the turn grew by %v more than theta", n, grown)
		}
	}
}

// Gauss's sums: at theta 2/L the first L steps end a square root of L away for
// an odd L, where they began for L 2 more than a multiple of 4, and a square
// root of 2L away for a multiple of 4.
func TestGaussSums(t *testing.T) {
	for l := 1; l <= 400; l++ {
		want := [4]float64{math.Sqrt(2 * float64(l)), math.Sqrt(float64(l)), 0, math.Sqrt(float64(l))}[l%4]
		if got := far(Walk(2/float64(l), l)[l]); math.Abs(got-want) > 1e-6 {
			t.Errorf("L %d ends %v away, want %v", l, got, want)
		}
	}
}

// At a fraction p/q in lowest terms with both odd the walk is back after 2q
// steps, and with one even it goes the same q steps over and over, away.
func TestFractions(t *testing.T) {
	for q := 1; q <= 40; q++ {
		for p := 1; p <= q; p++ {
			a, b := p, q
			for b != 0 {
				a, b = b, a%b
			}
			if a != 1 {
				continue
			}
			walk := Walk(float64(p)/float64(q), 4*q)
			if p%2 == 1 && q%2 == 1 {
				if far(walk[2*q]) > 1e-7 {
					t.Errorf("%d/%d is %v away after %d steps", p, q, far(walk[2*q]), 2*q)
				}
				continue
			}
			if got, want := far(walk[q]), math.Sqrt(float64(q)); math.Abs(got-want) > 1e-7 {
				t.Errorf("%d/%d is %v away after %d steps, want %v", p, q, got, q, want)
			}
			if got, want := far(walk[4*q]), 4*math.Sqrt(float64(q)); math.Abs(got-want) > 1e-6 {
				t.Errorf("%d/%d is %v away after %d steps, want %v", p, q, got, 4*q, want)
			}
		}
	}
}

// Berry and Goldberg's step: the walk at theta, seen from afar, is the one at
// 1/theta with fewer steps, its mirror image, larger.
func TestAWalkIsAShorterOneEnlarged(t *testing.T) {
	for _, theta := range []float64{0.05, 0.0817, 0.12} {
		const steps = 4000
		long := Walk(theta, steps)
		short := Walk(-1/theta, int(steps*theta)+1)
		turn, worst := math.Pi/4, 0.0
		for m := 1; m < len(short)-1; m++ {
			// The middle of the curl between two steps of the shorter one.
			at := long[int(math.Round((float64(m)-0.5)/theta))]
			sin, cos := math.Sincos(turn)
			x := (short[m][0]*cos - short[m][1]*sin) / math.Sqrt(theta)
			y := (short[m][0]*sin + short[m][1]*cos) / math.Sqrt(theta)
			worst = max(worst, math.Hypot(at[0]-x, at[1]-y))
		}
		if across := 1 / math.Sqrt(theta); worst > 1.2*across {
			t.Errorf("at %v the walks are %v apart, and a step of the shorter one is %v", theta, worst, across)
		}
	}
}

func TestThePictureHoldsTheWalk(t *testing.T) {
	c := NewCurl()
	c.Turn, c.Fine, c.Steps = 0.618, 0.034, 1000
	for _, turn := range []float64{0, 0.001, 1.0 / 3, 0.5, 0.618, 1} {
		for _, c.Steps = range []int{StepsMin, 1000, StepsMax} {
			c.Turn = turn
			var path beampath.Path
			c.Beam(&path)
			if path.Len() != c.Steps+1 {
				t.Errorf("%d steps are %d places", c.Steps, path.Len())
			}
			most := 0.0
			for i := 0; i < len(path.Vertices); i += 4 {
				most = max(most, math.Hypot(float64(path.Vertices[i]), float64(path.Vertices[i+1])))
			}
			if most > Extent || most < 0.8*Extent {
				t.Errorf("turn %v, %d steps: the walk reaches %v of %v", turn, c.Steps, most, Extent)
			}
		}
	}
}

// A note lights the steps that go its way and no others.
func TestANoteLightsItsWay(t *testing.T) {
	c := NewCurl()
	c.Turn, c.Fine, c.Steps = 0.618, 0.034, 1000
	c.Press([]int{63}, []int{63}) // D sharp, a quarter of a turn on from C: up
	for range 60 {
		c.Advance(1.0 / 60)
	}
	var path beampath.Path
	c.Beam(&path)
	lit := 0
	for n := range c.Steps {
		if path.Lights[n+1] < 1 {
			continue
		}
		lit++
		dx, dy := path.Vertices[4*n+4]-path.Vertices[4*n], path.Vertices[4*n+5]-path.Vertices[4*n+1]
		if off := math.Abs(math.Atan2(float64(dy), float64(dx)) - math.Pi/2); off > math.Pi/harmony.Classes+1e-3 {
			t.Fatalf("step %d is lit and goes %v off", n, off)
		}
	}
	if lit < c.Steps/24 || lit > c.Steps/6 {
		t.Errorf("%d of %d steps are lit", lit, c.Steps)
	}
}
