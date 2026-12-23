package zetapath

import (
	"math"
	"math/cmplx"
	"testing"
)

// known are zeros from A. Odlyzko's table of the first 100,000, by their
// places, to its nine decimals
// (https://www-users.cse.umn.edu/~odlyzko/zeta_tables/zeros1).
var known = map[int]float64{
	1: 14.134725142, 2: 21.022039639, 3: 25.010857580, 4: 30.424876126, 5: 32.935061588,
	6: 37.586178159, 7: 40.918719012, 8: 43.327073281, 9: 48.005150881, 10: 49.773832478, 100: 236.524229666,
}

func TestZerosAreKnown(t *testing.T) {
	for i, want := range known {
		if got := zeros[i-1]; math.Abs(got-want) > 1e-9 {
			t.Errorf("zero %d is at %.9f, want %.9f", i, got, want)
		}
	}
	for i, z := range zeros {
		if v := cmplx.Abs(Zeta(0.5, z)); v > 1e-8 {
			t.Errorf("at %v, zero %d, the function is %v", z, i+1, v)
		}
	}
}

// angle is the Riemann-Siegel theta function at height t, by Stirling's series
// (Edwards, section 6.5).
func angle(t float64) float64 {
	return t/2*math.Log(t/(2*math.Pi)) - t/2 - math.Pi/8 + 1/(48*t) + 7/(5760*t*t*t)
}

// The table has every zero up to HeightMax. Turned by the angle the function is
// a real number on the line, and its changes of sign are the table's zeros.
// There are as many as Riemann's count says, which takes in any off the line:
// the count is angle/pi + 1 + S, and S averages out to nothing (Edwards,
// sections 6.6 and 9.8).
func TestZerosAreAll(t *testing.T) {
	const step = 0.02
	const from = 1.0
	values := zetaAlong(nil, 0.5, from, step, int((HeightMax-from)/step)+1, nil)
	changes, before, off := 0, 0.0, 0.0
	for i, v := range values {
		at := from + step*float64(i)
		now := real(v * cmplx.Exp(complex(0, angle(at))))
		if i > 0 && now*before < 0 {
			if changes >= len(zeros) || zeros[changes] < at-step || zeros[changes] > at {
				t.Fatalf("a zero just under %v is not the table's number %d", at, changes+1)
			}
			changes++
		}
		before = now
		if at > HeightMax-200 {
			off += (float64(changes) - angle(at)/math.Pi - 1) * step / 200
		}
	}
	if changes != len(zeros) {
		t.Errorf("%d changes of sign, and %d zeros in the table", changes, len(zeros))
	}
	if math.Abs(off) > 0.05 {
		t.Errorf("the count is off by %v on average over the last 200", off)
	}
}

func TestZetaKnownValues(t *testing.T) {
	for _, c := range []struct {
		sigma, t float64
		want     complex128
	}{
		{0, 0, -0.5},
		{0.5, 0, -1.4603545088095868},
		{1.5, 0, 2.6123753486854883},
	} {
		if got := Zeta(c.sigma, c.t); cmplx.Abs(got-c.want) > ErrorMax {
			t.Errorf("at %v+%vi it is %v, want %v", c.sigma, c.t, got, c.want)
		}
	}
}

// The error is as small as it is said to be: by its bound, and against a sum
// half as long again, all along the heights and the real parts of the knobs.
func TestZetaError(t *testing.T) {
	for _, sigma := range []float64{0, 0.25, 0.5, 0.75, 1, 1.5} {
		for at := 0.5; at <= HeightMax; at += 7.3 {
			s := complex(sigma, at)
			if e := sumError(s, sumLength(at)); e > ErrorMax/10 {
				t.Fatalf("at %v the sum may be off by %v", s, e)
			}
			length := sumLength(at) * 3 / 2
			longer, _ := sumRest(s, length)
			for n := 1; n < length; n++ {
				longer += cmplx.Exp(-s * complex(math.Log(float64(n)), 0))
			}
			if got := Zeta(sigma, at); cmplx.Abs(got-longer) > ErrorMax {
				t.Fatalf("at %v it is %v, and %v by a longer sum", s, got, longer)
			}
		}
	}
	// A step at a time is as good as each height by itself.
	along := zetaAlong(nil, 0.5, HeightMax-60, 0.03, 2001, nil)
	for i := 0; i < len(along); i += 50 {
		if alone := Zeta(0.5, HeightMax-60+0.03*float64(i)); cmplx.Abs(alone-along[i]) > ErrorMax {
			t.Errorf("step %d is off by %v", i, cmplx.Abs(alone-along[i]))
		}
	}
}
