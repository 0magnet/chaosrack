package effectchain

import "math"

// crusherSeconds is how long the crusher remembers how loud the sound was.
const crusherSeconds = 0.5

// crusher keeps few samples a second, each on one of few steps. The steps are
// of the sound's own loudness, so that a quiet one is crushed as a loud one is.
type crusher struct {
	fall, peak, due float64
	heldL, heldR    float64
}

func newCrusher(rate float64) *crusher { return &crusher{fall: math.Exp(-1 / (crusherSeconds * rate))} }

func (c *crusher) start(_ *block) {
	c.peak = 0
	c.due = 1
}

func (c *crusher) run(b *block) {
	steps := math.Pow(2, b.now[CrusherBits]-1)
	for i := range b.n {
		c.peak = max(math.Abs(b.l[i]), math.Abs(b.r[i]), c.peak*c.fall, 1e-6)
		c.due += b.now[CrusherRate] / b.rate
		if c.due >= 1 {
			c.due -= math.Floor(c.due)
			c.heldL = stepped(b.l[i]/c.peak, steps) * c.peak
			c.heldR = stepped(b.r[i]/c.peak, steps) * c.peak
		}
		b.l[i] = c.heldL
		b.r[i] = c.heldR
	}
}

// stepped is x on the nearest of steps between 0 and 1.
func stepped(x, steps float64) float64 { return math.Floor(x*steps+0.5) / steps }
