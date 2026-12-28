// Package bodymode has how a round plate with a free edge and a ball ring: the
// pitch of each mode, and how far it moves each place.
package bodymode

import (
	"math"
	"sync"
)

// Mode is one way a body rings. A round plate and a ball have Lines still lines
// through the middle or the poles and Circles still circles round it.
type Mode struct{ Lines, Circles int }

// PlateModesLowest are the round plate's modes from the lowest up, as PlatePitch
// has them.
var PlateModesLowest = [16]Mode{
	{2, 0}, {0, 1}, {3, 0}, {1, 1}, {4, 0}, {5, 0}, {2, 1}, {0, 2},
	{6, 0}, {3, 1}, {1, 2}, {7, 0}, {4, 1}, {8, 0}, {2, 2}, {0, 3},
}

// PlatePitch is how high the plate's mode sounds, as a frequency with an unknown
// factor that is the same for all.
func PlatePitch(m Mode) float64 {
	k := discOf(m).k
	return k * k
}

// PlateBentAt is how far mode m bends the round plate at r of the way from its
// middle to its rim, -1 to 1.
func PlateBentAt(m Mode, r float64) float64 { return discOf(m).at(m.Lines, r) }

// BallPitch is the same of a drop held by its surface, in a mode with so many
// still lines and circles in all (Rayleigh, On the capillary phenomena of jets,
// 1879).
func BallPitch(all int) float64 {
	l := float64(all)
	return math.Sqrt(l * (l - 1) * (l + 2))
}

// BallBentAt is how far a ball struck at a pole moves in its mode of so many
// circles, at angle radians from there, -1 to 1.
func BallBentAt(circles int, angle float64) float64 { return Legendre(0, circles, math.Cos(angle)) }

// disc is how a round plate with a free edge is bent from its middle to its rim:
// (Jₙ(kr) + c Iₙ(kr)) / most.
type disc struct{ k, c, most float64 }

// poisson is how much a plate narrows as it is stretched, a metal's.
const poisson = 0.33

var discs struct {
	sync.Mutex
	of map[Mode]disc
}

// discOf solves for the plate's mode: its k is where a free edge can have both no
// bending and no shear (A. Leissa, Vibration of Plates, NASA SP-160, 1969, page 10).
func discOf(m Mode) disc {
	discs.Lock()
	defer discs.Unlock()
	if d, ok := discs.of[m]; ok {
		return d
	}
	n := m.Lines
	// Bending and shear at the rim of one of the two functions, which side says
	// J (-1) or I (1).
	edge := func(k, side float64) (bend, shear float64) {
		w, slope := besselOf(n, k, side)
		nn := float64(n * n)
		curve := side*k*k*w - slope + nn*w
		bend = curve + poisson*(slope-nn*w)
		shear = side*k*k*slope - (1-poisson)*nn*(slope-w)
		return bend, shear
	}
	off := func(k float64) float64 {
		bendJ, shearJ := edge(k, -1)
		bendI, shearI := edge(k, 1)
		return (bendJ*shearI - bendI*shearJ) / (bendI * bendI)
	}
	found, at := m.Circles, 0.5
	if n < 2 {
		found-- // its first is no ringing but a move or a tilt
	}
	for step := 0.05; ; at += step {
		if off(at)*off(at+step) > 0 {
			continue
		}
		found--
		if found >= 0 {
			continue
		}
		low, high := at, at+step
		for range 50 {
			if mid := (low + high) / 2; off(low)*off(mid) <= 0 {
				high = mid
			} else {
				low = mid
			}
		}
		at = low
		break
	}
	bendJ, _ := edge(at, -1)
	bendI, _ := edge(at, 1)
	d := disc{k: at, c: -bendJ / bendI, most: 1}
	most := 0.0
	for i := range 201 {
		most = max(most, math.Abs(d.at(n, float64(i)/200)))
	}
	d.most = most
	if discs.of == nil {
		discs.of = map[Mode]disc{}
	}
	discs.of[m] = d
	return d
}

func (d disc) at(n int, r float64) float64 {
	j, _ := besselOf(n, d.k*r, -1)
	i, _ := besselOf(n, d.k*r, 1)
	return (j + d.c*i) / d.most
}

// besselOf is Jₙ(x) for side -1 or Iₙ(x) for 1, and x times its slope.
func besselOf(n int, x, side float64) (w, slope float64) {
	if side < 0 {
		return math.Jn(n, x), float64(n)*math.Jn(n, x) - x*math.Jn(n+1, x)
	}
	return modified(n, x), float64(n)*modified(n, x) + x*modified(n+1, x)
}

// modified is Iₙ(x), as its series.
func modified(n int, x float64) float64 {
	term := 1.0
	for i := 1; i <= n; i++ {
		term *= x / 2 / float64(i)
	}
	sum := term
	for i := 1.0; i < 200; i++ {
		term *= x * x / 4 / (i * (i + float64(n)))
		sum += term
		if term < 1e-16*sum {
			break
		}
	}
	return sum
}

// Legendre is the associated Legendre function of order m and degree m+circles
// at x, with no sign or factor of its own.
func Legendre(m, circles int, x float64) float64 {
	was, now := 0.0, math.Pow(1-x*x, float64(m)/2)
	for l := m + 1; l <= m+circles; l++ {
		was, now = now, (float64(2*l-1)*x*now-float64(l+m-1)*was)/float64(l-m)
	}
	return now
}
