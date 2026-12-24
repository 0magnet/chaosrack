package mandelbrot

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestFates(t *testing.T) {
	for _, w := range []struct {
		c    complex128
		loop int
		out  int
	}{
		{0, 1, 0}, {0.2, 1, 0}, {-1, 2, 0}, {-1.1 + 0.05i, 2, 0}, {-0.12 + 0.74i, 3, 0}, {-1.755, 3, 0},
		{0.28 + 0.53i, 4, 0}, {-1.31, 4, 0}, {-0.5 + 0.55i, 5, 0}, {0.6 + 1.2i, 0, 2}, {0.5, 0, 5}, {-2.1, 0, 1},
		{-1.5436890126920764, 0, 0}, // it lands beside a loop that pushes away, and does not settle
	} {
		f := FateOf(w.c)
		if len(f.Loop) != w.loop || f.Out != w.out {
			t.Errorf("%v: a loop of %d, out at %d, want %d and %d", w.c, len(f.Loop), f.Out, w.loop, w.out)
		}
		for i, z := range f.Loop {
			if next := f.Loop[(i+1)%len(f.Loop)]; cmplx.Abs(z*z+w.c-next) > 1e-5 {
				t.Errorf("%v: %v goes to %v and not %v", w.c, z, z*z+w.c, next)
			}
			// Each place is the start's side of the loop: step k is near place k.
			if f.Settled%len(f.Loop) != 0 {
				t.Errorf("%v: the loop is counted from step %d", w.c, f.Settled)
			}
		}
	}
}

// Wherever a bulb's knobs put it, c is in a bulb of that many places, and the
// pull there is the one asked for.
func TestBulbsHaveTheirLoops(t *testing.T) {
	for period := 1; period <= BulbMax; period++ {
		for _, in := range []float64{0, 0.3, 0.8} {
			for _, round := range []float64{0, 0.2, 0.5, 0.85} {
				c := BulbPoint(period, in, round)
				f := FateOf(c)
				if len(f.Loop) != period {
					t.Errorf("bulb %d, %v out, %v round: %v has a loop of %d", period, in, round, c, len(f.Loop))
					continue
				}
				pull := complex(1, 0)
				for _, z := range f.Loop {
					pull *= 2 * z
				}
				edge := bulbEdge
				if period < 3 {
					edge = 1
				}
				if want := cmplx.Rect(in*edge, 2*math.Pi*round); cmplx.Abs(pull-want) > 1e-3 {
					t.Errorf("bulb %d at %v: the pull is %v, want %v", period, c, pull, want)
				}
			}
		}
		// On the very edge it is still no runaway.
		for round := 0.0; round < 1; round += 0.05 {
			if f := FateOf(BulbPoint(period, 1, round)); f.Out != 0 {
				t.Errorf("bulb %d: it runs away at %v of the way round its edge", period, round)
			}
		}
	}
}

// Late grows by a whole step wherever Out does, and has no jump there.
func TestLateIsEven(t *testing.T) {
	last := FateOf(complex(0.3, 0)).Late
	for x := 0.3005; x < 2; x += 0.0005 {
		late := FateOf(complex(x, 0)).Late
		if late > last+1e-9 || last-late > 0.12 {
			t.Fatalf("at %v it goes from %v to %v", x, last, late)
		}
		last = late
	}
}
