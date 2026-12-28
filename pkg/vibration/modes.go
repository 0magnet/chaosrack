// Package vibration draws the shapes that a plate and a ball take as they ring:
// E. Chladni's sand figures (Entdeckungen über die Theorie des Klanges, 1787) and
// the spherical harmonics.
package vibration

import (
	"math"
	"slices"
	"sync"

	"github.com/0magnet/chaosrack/pkg/bodymode"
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
		return bodymode.PlatePitch(bodymode.Mode(m))
	case Ball:
		return bodymode.BallPitch(m.Lines + m.Circles)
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
