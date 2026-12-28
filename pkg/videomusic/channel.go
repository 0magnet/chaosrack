package videomusic

import "math"

// The parts of a channel, from the schematic CA010270 (the left one's names;
// the right one's are the same).
const (
	partC24     = 0.01e-6 // F, in series from the GAIN pot, and C25 to ground
	partR63     = 47e3    // ohm, and R62
	partR61     = 100e3   // ohm, from the energy back to the detector's input
	partC23     = 4.7e-6  // F, that keeps the energy
	partR60     = 2.2e3   // ohm, in series with the CONTOUR pot
	partContour = 100e3   // ohm, R71
	partC22     = 0.001e-6
	partR58     = 220e3 // ohm, and R56 to ground
	partR54     = 4.3e6 // ohm, the color comparator's hysteresis over R55
	partR55     = 22e3
	partSwing   = 5.0 // V, of the comparator's output

	// energyRest is where C23 rests, as the schematic draws it at TP9.
	energyRest = 1.0
	// rampSwing is the two ramps' sum from bottom to top at TP5, in volts. The
	// scan of the schematic is hard to read there; 200 mV fits its resistors.
	rampSwing = 0.2
	// fullScale is the volts of a sample of 1: our guess at a line output.
	fullScale = 1.0
)

// RampTop is the highest the two ramps reach together, in steps.
const RampTop = 30

// channel is one side of FIG. 6: the detector and integrator of its energy and
// the squarer of its color.
type channel struct {
	rate             float64
	b0, a1, a2       float64 // the band-pass of C24, R63, C25 and R62
	x1, x2, y1, y2   float64
	leak             float64 // of C22's high-pass
	lastIn, coupled  float64
	kept             float64 // the energy, in volts over energyRest
	high             bool    // the squarer's output
	count            int     // the register, 54 or 56 of FIG. 8
	contour, decayed float64
	decayFeedback    float64
}

// tuned makes the filters for a sample rate.
func (c *channel) tuned(rate float64) {
	if c.rate == rate {
		return
	}
	c.rate, c.contour = rate, -1
	// The network is x/(x^2+3x+1) of x = sRC into R61/R62, by the bilinear
	// transform, held exact at its middle.
	const rc = partR63 * partC24
	k := 1 / math.Tan(min(1/(2*rc*rate), 1.5))
	n := k*k + 3*k + 1
	c.b0, c.a1, c.a2 = partR61/partR63*k/n, 2*(1-k*k)/n, (k*k-3*k+1)/n
	c.leak = decayPer(partC22*2*partR58, rate)
	c.decayFeedback = decayPer(partC23*partR61, rate)
}

// hear is one sample, and reports whether the squarer went up at it.
func (c *channel) hear(sample, gain, contour float64) bool {
	in := min(max(sample, -4), 4) * fullScale
	// The energy: the wave's lower half through the band-pass, kept by C23.
	x := in * min(max(gain, 0), 1)
	y := c.b0*(x-c.x2) - c.a1*c.y1 - c.a2*c.y2
	if math.Abs(y) < 1e-15 {
		y = 0
	}
	c.x2, c.x1, c.y2, c.y1 = c.x1, x, c.y1, y
	if contour = min(max(contour, 0), 1); contour != c.contour {
		c.contour, c.decayed = contour, decayPer(partC23*(partR60+contour*partContour), c.rate)
	}
	// C23 runs out to ground through CONTOUR, from its rest up, and through R61.
	c.kept = max((c.kept+energyRest)*c.decayed-energyRest, 0) * c.decayFeedback
	c.kept = max(c.kept, -y)

	// The color: past C22, half of it at the comparator, which turns the wave over.
	c.coupled = (c.coupled + in - c.lastIn) * c.leak
	c.lastIn = in
	at := c.coupled / 2
	was := c.high
	switch low := -partSwing * partR55 / (partR54 + partR55); {
	case at > 0:
		c.high = false
	case at < low:
		c.high = true
	}
	return c.high && !was
}

// energy is what the ramps are compared with, in their steps.
func (c *channel) energy() float64 { return c.kept / rampSwing * RampTop }
