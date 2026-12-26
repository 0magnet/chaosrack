// Package vibration draws the shapes that a plate and a ball take as they ring:
// E. Chladni's sand figures (Entdeckungen über die Theorie des Klanges, 1787) and
// the spherical harmonics.
package vibration

import (
	"math"
	"slices"
	"sync"
)

// Body is what rings, the FORM knob's values.
type Body int

// The bodies.
const (
	SquarePlate Body = iota
	RoundPlate
	Ball
	NumBodies
)

// BodyNames name them, as the FORM dial's values.
var BodyNames = []string{"square plate", "round plate", "ball"}

// LinesMax and CirclesMax are the most still lines and circles a mode has.
const (
	LinesMax   = 12
	CirclesMax = 8
)

// Mode is one way a body rings. A round plate and a ball have Lines still lines
// through the middle or the poles and Circles still circles round it. A square
// plate has so many half waves along one side and along the other.
type Mode struct{ Lines, Circles int }

// allowed is the mode nearest m that the body can have: a plate that is only moved
// or tilted does not ring.
func (b Body) allowed(m Mode) Mode {
	m = Mode{min(max(m.Lines, 0), LinesMax), min(max(m.Circles, 0), CirclesMax)}
	switch {
	case b == SquarePlate && m.Lines+m.Circles == 0:
		m.Lines = 1
	case b == RoundPlate && m.Lines < 2 && m.Circles == 0, b == Ball && m.Lines+m.Circles == 0:
		m.Circles = 1
	}
	return m
}

// told reports whether m is the one of the modes alike in pitch that a pitch
// chooses: the longer number first on a square plate, and as many lines as
// circles on a ball, which is only moved by the modes with one in all.
func (b Body) told(m Mode) bool {
	switch b {
	case SquarePlate:
		return m.Lines >= m.Circles
	case Ball:
		all := m.Lines + m.Circles
		return all > 1 && m.Lines == (all+1)/2
	}
	return true
}

// Pitch is how high the mode sounds, as a frequency with an unknown factor that
// is the same for all of the body's.
func (b Body) Pitch(m Mode) float64 {
	switch b {
	case RoundPlate:
		k := discOf(m).k
		return k * k
	case Ball:
		// A drop held by its surface (Rayleigh, On the capillary phenomena of
		// jets, 1879).
		l := float64(m.Lines + m.Circles)
		return math.Sqrt(l * (l - 1) * (l + 2))
	default:
		return float64(m.Lines*m.Lines + m.Circles*m.Circles)
	}
}

// pitched is a mode and how high it is above the body's lowest, in semitones.
type pitched struct {
	Mode
	up float64
}

// byPitch are the modes of each body from the lowest up.
var byPitch = func() (out [NumBodies]func() []pitched) {
	for b := range NumBodies {
		out[b] = sync.OnceValue(func() (modes []pitched) {
			for lines := range LinesMax + 1 {
				for circles := range CirclesMax + 1 {
					m := Mode{lines, circles}
					if b.allowed(m) != m || !b.told(m) {
						continue
					}
					modes = append(modes, pitched{m, b.Pitch(m)})
				}
			}
			slices.SortStableFunc(modes, func(p, q pitched) int {
				if p.up < q.up {
					return -1
				}
				return 1
			})
			lowest := modes[0].up
			for i := range modes {
				modes[i].up = 12 * math.Log2(modes[i].up/lowest)
			}
			return modes
		})
	}
	return out
}()

// ModeNear is the mode nearest in pitch to so many semitones above the body's
// lowest.
func (b Body) ModeNear(semitones float64) Mode {
	modes := byPitch[b]()
	best := modes[0]
	for _, m := range modes {
		if math.Abs(m.up-semitones) < math.Abs(best.up-semitones)-1e-9 {
			best = m
		}
	}
	return best.Mode
}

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

// legendre is the associated Legendre function of order m and degree m+circles
// at x, with no sign or factor of its own.
func legendre(m, circles int, x float64) float64 {
	was, now := 0.0, math.Pow(1-x*x, float64(m)/2)
	for l := m + 1; l <= m+circles; l++ {
		was, now = now, (float64(2*l-1)*x*now-float64(l+m-1)*was)/float64(l-m)
	}
	return now
}
