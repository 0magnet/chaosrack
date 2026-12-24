// Package mandelbrot follows one point under z -> z*z + c, from 0, and draws
// its way as the path of one beam beside the outline of the Mandelbrot set.
package mandelbrot

import (
	"math"
	"math/cmplx"
)

const (
	// away is how far from 0 a point can not come back from, for a c that is
	// no farther itself.
	away = 2.0
	// settleSteps is how long a point is given to settle.
	settleSteps = 6000
	// LoopMax is the longest loop looked for.
	LoopMax = 64
	// settleNear is how near a point has to come to where it was.
	settleNear = 1e-7
)

// Fate is what becomes of the point 0 under z -> z*z + c.
type Fate struct {
	// Loop are the places it goes round in the end, none if it runs away or
	// does not settle.
	Loop []complex128
	// Settled is the step from which the loop is counted, a whole number of
	// rounds from the start.
	Settled int
	// Out is the step on which it is farther than 2 from 0, or 0 if never.
	Out int
	// Late is Out without its jumps: it grows evenly as c nears the set.
	Late float64
}

// FateOf follows the point 0.
func FateOf(c complex128) (f Fate) {
	z := complex(0, 0)
	for k := 1; k <= settleSteps; k++ {
		z = z*z + c
		if cmplx.Abs(z) <= away {
			continue
		}
		f.Out = k
		const more = 5 // so that c itself no longer counts
		for range more {
			z = z*z + c
		}
		f.Late = max(float64(k+more)-math.Log2(math.Log(cmplx.Abs(z))), 0)
		return f
	}
	loop := []complex128{z}
	for range LoopMax {
		z = z*z + c
		if cmplx.Abs(z-loop[0]) < settleNear {
			f.Loop, f.Settled = loop, settleSteps
			// The loop from a step that is a whole number of rounds on.
			if turn := settleSteps % len(loop); turn > 0 {
				turn = len(loop) - turn
				f.Loop = append(append([]complex128(nil), loop[turn:]...), loop[:turn]...)
				f.Settled += turn
			}
			return f
		}
		loop = append(loop, z)
	}
	return f
}

const (
	// BulbMax is the greatest of the bulbs BulbPoint knows.
	BulbMax = 12
	// bulbEdge is how near the edge of a bulb it goes, 1 being on it. The
	// loop has no size where the bulb is joined on.
	bulbEdge = 0.97
)

// BulbPoint is a c whose point settles on a loop of period places: in the
// heart at 1, and at 2 and on in the largest bulb on the heart that has such a
// loop. Edge is how far out of the bulb's middle it is, 0 to 1, and round which
// way, in parts of a turn from where the bulb is joined on. Each time round the
// loop brings a place near it nearer by edge, and turns it by round.
func BulbPoint(period int, edge, round float64) complex128 {
	period = min(max(period, 1), BulbMax)
	edge = min(max(edge, 0), 1)
	turn := cmplx.Rect(1, 2*math.Pi*round)
	switch period {
	case 1:
		pull := complex(edge, 0) * turn
		return pull/2 - pull*pull/4
	case 2:
		return -1 + complex(edge/4, 0)*turn
	}
	// The middle, where 0 is on the loop, from a guess: the bulb sits on the
	// heart's edge and is about 1/period^2 of it.
	side := cmplx.Rect(1, 2*math.Pi/float64(period))
	root := side/2 - side*side/4
	out := side / 2 * (1 - side)
	size := math.Sin(math.Pi/float64(period)) / float64(period*period)
	c := root + out/complex(cmplx.Abs(out), 0)*complex(size, 0)
	for range 40 {
		z, dc := complex(0, 0), complex(0, 0)
		for range period {
			z, dc = z*z+c, 2*z*dc+1
		}
		c -= z / dc
	}
	z := complex(0, 0)
	const steps = 24
	for i := 1; i <= steps; i++ {
		pull := complex(bulbEdge*edge*float64(i)/steps, 0) * turn
		for range 6 {
			z, c = bulbNearer(period, z, c, pull)
		}
	}
	return c
}

// bulbNearer is a step of Newton's way to a z on a loop of c whose pull, the
// slope of period steps on, is the one asked for.
func bulbNearer(period int, z, c, pull complex128) (complex128, complex128) {
	at, dz, dc, dzz, dzc := z, complex(1, 0), complex(0, 0), complex(0, 0), complex(0, 0)
	for range period {
		at, dz, dc, dzz, dzc = at*at+c, 2*at*dz, 2*at*dc+1, 2*(dz*dz+at*dzz), 2*(dc*dz+at*dzc)
	}
	// Solve for where at-z and dz-pull are both 0.
	a, b, e, g := dz-1, dc, dzz, dzc
	u, v := z-at, pull-dz
	det := a*g - b*e
	if cmplx.Abs(det) < 1e-14 {
		return z, c
	}
	return z + (u*g-b*v)/det, c + (a*v-e*u)/det
}
