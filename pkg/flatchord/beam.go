package flatchord

import (
	"math"
	"math/cmplx"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

const (
	// Extent is half the side of the picture.
	Extent = 3.0
	// PickMax is the most of a Chord's Pick.
	PickMax = 24
)

// Beside is what stands next to the flat chord.
type Beside int

// The choices of Beside.
const (
	BesideNone Beside = iota
	BesidePlain
	BesideRandom
	BesideShapiro
)

// BesideNames are their names.
var BesideNames = []string{"off", "plain", "random", "shapiro"}

// Chord is the flat chord and another one next to it, at a panel's knobs.
type Chord struct {
	Listener *harmony.Listener
	Count    int // how many harmonics
	Beside   Beside
	Pick     int  // which throw of the coin BesideRandom is
	Solid    bool // time drawn upward
	Other    bool // the sound is the one beside

	made   chordMade
	sums   [][]complex128 // the chords drawn, the flat one first
	peaks  []float64      // how loud each gets, 1 being the mean
	mids   []float64      // where across the picture each has its middle
	scale  float64
	heard  float64
	cycles [2]beampath.Cycle // the flat chord's sound and the other's, once asked for
}

type chordMade struct {
	count  int
	beside Beside
	pick   int
	solid  bool
}

// NewChord is a Chord that has heard nothing.
func NewChord() *Chord {
	return &Chord{Listener: harmony.NewListener(), Count: 23, Beside: BesidePlain, Pick: 1}
}

// Hear takes the next samples of the signal, rate a second.
func (c *Chord) Hear(x []float32, rate int) { c.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (c *Chord) Press(held, struck []int) { c.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (c *Chord) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (c *Chord) Advance(dt float64) {
	c.add()
	if dt <= 0 {
		return
	}
	c.Listener.Advance(min(dt, 0.25))
	c.heard = 0
	for _, l := range c.Listener.Level {
		c.heard = max(c.heard, l)
	}
}

const (
	// steps is how many places a cycle is worked out at.
	steps = 1536
	// frameSide is how far the figures go to each side.
	frameSide = Extent * 0.93
	// apartRoom is the gap between two figures, in mean loudnesses.
	apartRoom = 0.7
)

// add adds the harmonics up, if a knob has moved, and lays the figures out.
func (c *Chord) add() {
	now := chordMade{
		min(max(c.Count, CountMin), CountMax), min(max(c.Beside, 0), BesideShapiro), min(max(c.Pick, 1), PickMax), c.Solid,
	}
	if now == c.made {
		return
	}
	c.made = now
	choices := []Signs{SignsFlat(now.count)}
	switch now.beside {
	case BesidePlain:
		choices = append(choices, SignsPlain)
	case BesideRandom:
		choices = append(choices, SignsRandom(now.count, now.pick))
	case BesideShapiro:
		choices = append(choices, SignsShapiro(now.count))
	}
	c.sums, c.peaks, c.mids = nil, nil, nil
	c.cycles = [2]beampath.Cycle{}
	mean := math.Sqrt(float64(now.count))
	across, high := -apartRoom*mean, 0.0
	for _, s := range choices {
		sum := s.Around(now.count, steps)
		left, right, peak := -mean, mean, 0.0 // the circle has room too
		for _, v := range sum {
			left, right = min(left, real(v)), max(right, real(v))
			high, peak = max(high, math.Abs(imag(v))), max(peak, cmplx.Abs(v))
		}
		across += apartRoom * mean
		c.sums, c.peaks, c.mids = append(c.sums, sum), append(c.peaks, peak/mean), append(c.mids, across-left)
		across += right - left
	}
	c.scale = 2 * frameSide / max(across, 2*max(high, mean))
	if now.solid { // room for its depth when it is turned
		c.scale *= 0.85
	}
	for i := range c.mids {
		c.mids[i] = c.scale * (c.mids[i] - across/2)
	}
}

// Peaks are how loud the flat chord gets and the one beside it, 1 being their
// mean, or 0 for none beside.
func (c *Chord) Peaks() (flat, beside float64) {
	c.add()
	if len(c.peaks) > 1 {
		beside = c.peaks[1]
	}
	return c.peaks[0], beside
}

// place is where chord i is in the picture at a sum, part of the cycle gone.
func (c *Chord) place(i int, v complex128, part float64) beampath.Point {
	x, y := c.mids[i]+c.scale*real(v), c.scale*imag(v)
	if c.made.solid {
		return beampath.Point{x, frameSide * (2*part - 1), -y}
	}
	return beampath.Point{x, y, 0}
}

// The colors and the lights.
const (
	circleHue   = 0.92
	circleLight = 0.75
	restLight   = 0.95
	underNote   = 0.35
	noteLight   = 1.9
	// circleSteps is how many pieces a circle is drawn in.
	circleSteps = 96
)

// Beam puts the chords now in path.
func (c *Chord) Beam(path *beampath.Path) {
	c.add()
	path.Reset()
	mean := math.Sqrt(float64(c.made.count))
	rest := restLight + (underNote-restLight)*c.heard
	for i, sum := range c.sums {
		heard := 1.0
		if len(c.sums) > 1 && c.Other != (i == 1) { // the one that Model Out does not play
			heard = 0.6
		}
		c.circle(path, i, mean, 0)
		if c.made.solid {
			c.circle(path, i, mean, 1)
		}
		for j := range len(sum) + 1 {
			part := float64(j) / float64(len(sum))
			at, hue := c.place(i, sum[j%len(sum)], part), 0.04+0.8*part
			light := heard*rest + noteLight*c.Listener.Level[min(int(part*harmony.Classes), harmony.Classes-1)]
			if j == 0 {
				path.Begin(at, hue, light)
			}
			path.To(at, hue, light)
		}
	}
}

// circle draws the circle chord i would keep to if it were quite even.
func (c *Chord) circle(path *beampath.Path, i int, mean, part float64) {
	for j := range circleSteps + 1 {
		at := c.place(i, cmplx.Rect(mean, 2*math.Pi*float64(j)/circleSteps), part)
		if j == 0 {
			path.Begin(at, circleHue, circleLight)
		}
		path.To(at, circleHue, circleLight)
	}
}

// cycleHz is the lowest harmonic at SPD 0.
const cycleHz = 440

// Cycle is one cycle of the chord as a sound: the sum on X and the same a
// quarter turn on, on Y. Both chords are at one scale, for they have the same
// power, and the louder of the two peaks just fits.
func (c *Chord) Cycle() beampath.Cycle {
	c.add()
	picked := 0
	if c.Other {
		picked = len(c.sums) - 1
	}
	if len(c.cycles[picked].Places) > 0 {
		return c.cycles[picked]
	}
	sum := c.sums[picked]
	k := 0.0
	for _, p := range c.peaks {
		k = max(k, p)
	}
	k = 1 / (k * math.Sqrt(float64(c.made.count)))
	out := beampath.Cycle{Hz: cycleHz, Places: make([]beampath.Point, len(sum))}
	for i, v := range sum {
		out.Places[i] = beampath.Point{k * real(v), k * imag(v)}
	}
	c.cycles[picked] = out
	return out
}
