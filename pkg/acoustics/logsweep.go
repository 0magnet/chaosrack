package acoustics

import "math"

// LogSweep is one exponential sine sweep, the stimulus of A. Farina, "Simultaneous
// measurement of impulse response and distortion with a swept-sine technique" (2000).
type LogSweep struct {
	Low, High float64 // Hz
	Seconds   float64
	Level     float64 // the peak, 1 at full scale
}

const (
	logSweepLow     = 20
	logSweepHigh    = 20000
	logSweepSeconds = 5
	// logSweepUnder is how much of a rate the sweep goes up to where that is lower.
	logSweepUnder = 0.45
	// The fades at its ends, in seconds: a period of its lowest note, and a click's worth.
	logSweepFadeIn  = 0.05
	logSweepFadeOut = 0.01
)

// LogSweepFor is the sweep to measure with at level, a peak in dBFS, between a player
// and a recorder at these rates.
func LogSweepFor(level float64, rates ...int) LogSweep {
	s := LogSweep{Low: logSweepLow, High: logSweepHigh, Seconds: logSweepSeconds, Level: math.Pow(10, level/20)}
	for _, r := range rates {
		s.High = min(s.High, logSweepUnder*float64(r))
	}
	return s
}

// rise is how long the sweep takes for a factor of e in frequency, in seconds.
func (s LogSweep) rise() float64 { return s.Seconds / math.Log(s.High/s.Low) }

// At is the sweep t seconds after it began.
func (s LogSweep) At(t float64) float64 {
	if t < 0 || t >= s.Seconds {
		return 0
	}
	x := s.Level * math.Sin(2*math.Pi*s.Low*s.rise()*math.Expm1(t/s.rise()))
	fade := min(t/logSweepFadeIn, (s.Seconds-t)/logSweepFadeOut)
	if fade < 1 {
		x *= 0.5 * (1 - math.Cos(math.Pi*fade))
	}
	return x
}

// Samples is the whole sweep at rate samples a second.
func (s LogSweep) Samples(rate int) []float32 {
	out := make([]float32, int(s.Seconds*float64(rate)))
	for i := range out {
		out[i] = float32(s.At(float64(i) / float64(rate)))
	}
	return out
}

// power is what the power spectrum of the sweep at rate is near f, without its ripple.
func (s LogSweep) power(f float64, rate int) float64 {
	f = min(max(f, s.Low), s.High)
	return s.Level * s.Level / 4 * s.rise() / f * float64(rate) * float64(rate)
}
