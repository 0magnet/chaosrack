package curlicue

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

// Extent is half the side of the picture.
const Extent = 3.0

// Curl is the walk at a panel's knobs.
type Curl struct {
	Listener *harmony.Listener
	Turn     float64 // what the turn grows by at each step, as a part of a full one
	Fine     float64 // thousandths more of it
	Steps    int

	made   curlMade
	places []beampath.Point // in the picture
	ways   []int            // the twelfth of the compass each step goes to
	cycle  beampath.Cycle
	heard  float64
}

type curlMade struct {
	theta float64
	steps int
}

// NewCurl is a Curl that has heard nothing.
func NewCurl() *Curl {
	return &Curl{Listener: harmony.NewListener(), Turn: 0.003, Fine: 0.1, Steps: 4000}
}

// Hear takes the next samples of the signal, rate a second.
func (c *Curl) Hear(x []float32, rate int) { c.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (c *Curl) Press(held, struck []int) { c.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (c *Curl) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (c *Curl) Advance(dt float64) {
	c.walk()
	if dt <= 0 {
		return
	}
	c.Listener.Advance(min(dt, 0.25))
	c.heard = 0
	for _, l := range c.Listener.Level {
		c.heard = max(c.heard, l)
	}
}

const radius = Extent * 0.9

// walk takes the walk, if a knob has moved, and fits it in the picture.
func (c *Curl) walk() {
	now := curlMade{c.Turn + c.Fine/1000, min(max(c.Steps, StepsMin), StepsMax)}
	if now == c.made && c.places != nil {
		return
	}
	c.made = now
	walked := Walk(now.theta, now.steps)
	lo, hi := walked[0], walked[0]
	for _, p := range walked {
		for a := range p {
			lo[a], hi[a] = min(lo[a], p[a]), max(hi[a], p[a])
		}
	}
	mid, far := [2]float64{(lo[0] + hi[0]) / 2, (lo[1] + hi[1]) / 2}, 0.0
	for _, p := range walked {
		far = max(far, math.Hypot(p[0]-mid[0], p[1]-mid[1]))
	}
	c.places, c.ways = c.places[:0], c.ways[:0]
	for n, p := range walked {
		c.places = append(c.places, beampath.Point{radius * (p[0] - mid[0]) / far, radius * (p[1] - mid[1]) / far})
		if n < now.steps {
			c.ways = append(c.ways, int(Way(now.theta, n)*harmony.Classes+0.5)%harmony.Classes)
		}
	}
	c.cycle = beampath.Cycle{Hz: cycleSteps / float64(2*now.steps)}
	c.cycle.Places = append(c.cycle.Places, c.places...)
	for n := now.steps - 1; n > 0; n-- {
		c.cycle.Places = append(c.cycle.Places, c.places[n])
	}
	c.cycle = c.cycle.Fitted()
}

// The light: a step's at rest, under a note, and what a note adds.
const (
	restLight = 1.1
	underNote = 0.3
	noteLight = 1.8
	hueFrom   = 0.04
	hueWide   = 0.86
)

// Beam puts the walk now in path. A note lights the steps that go its way: C
// those to the right, and each semitone those a twelfth of a turn on.
func (c *Curl) Beam(path *beampath.Path) {
	c.walk()
	path.Reset()
	rest := restLight / (1 + float64(c.made.steps)/10000)
	rest += (underNote*rest - rest) * c.heard
	for n, way := range c.ways {
		hue := hueFrom + hueWide*float64(n)/float64(c.made.steps)
		light := rest + noteLight*c.Listener.Level[way]
		if n == 0 {
			path.Begin(c.places[0], hue, light)
		}
		path.To(c.places[n+1], hue, light)
	}
}

// cycleSteps is how many steps a second the sound takes at SPD 0.
const cycleSteps = 96000

// Cycle is the sound: the walk to its end and back, across on X and up on Y.
func (c *Curl) Cycle() beampath.Cycle {
	c.walk()
	return c.cycle
}
