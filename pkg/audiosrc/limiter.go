package audiosrc

import "math"

// Limiter keeps what the rack gives the speakers under full scale. It leaves
// sound that is under LimiterTop as it is, to the last bit and with no delay.
// A peak over it turns the sound down at once, by just enough and both sides
// alike, and the level comes back slowly once the loud part is over: a sound
// device would cut the peak flat instead, which is heard as a crackle.
//
// The page runs the same in an AudioWorklet (LimiterWorklet).
type Limiter struct {
	peak float64 // what the gain is set for
	hold int     // samples until it falls
}

const (
	// LimiterTop is the most the limiter lets out.
	LimiterTop = 0.97
	// limiterHold is how long a peak is held, a period of the lowest notes, so
	// the gain does not follow the wave; limiterFall is the time constant of
	// the level's return after it.
	limiterHold = 0.05
	limiterFall = 0.6
	// limiterQuiet is a peak that is taken for none, long before the numbers
	// are so small that they are slow to reckon with.
	limiterQuiet = 1e-9
	// limiterInputMost is the loudest sample taken for sound, 60 dB over full
	// scale. An infinite peak would turn everything after it down for good.
	limiterInputMost = 1000
)

// Limit turns l and r down where they need it, at rate samples a second.
func (m *Limiter) Limit(l, r []float32, rate int) {
	hold, fall := int(limiterHold*float64(rate)), math.Exp(-1/(limiterFall*float64(rate)))
	for i := range l {
		x := max(math.Abs(float64(l[i])), math.Abs(float64(r[i])))
		switch {
		case !(x <= limiterInputMost):
			l[i], r[i] = 0, 0
			continue
		case x >= m.peak:
			m.peak, m.hold = x, hold
		case m.hold > 0:
			m.hold--
		default:
			if m.peak *= fall; m.peak < limiterQuiet {
				m.peak = 0
			}
		}
		if m.peak > LimiterTop {
			g := LimiterTop / m.peak
			l[i], r[i] = float32(float64(l[i])*g), float32(float64(r[i])*g)
		}
	}
}
