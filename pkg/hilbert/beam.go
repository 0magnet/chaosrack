package hilbert

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

// Extent is half the side of the picture.
const Extent = 3.0

// Curve is the curve with the pitches from C1 to B8 along it, at a panel's
// knobs.
type Curve struct {
	Listener *harmony.Listener
	Order    int
	Cube     bool
	Bend     float64 // 0 is a straight line and 1 the curve
	Whole    bool    // the whole sound is shown, and not only its notes
	Names    bool
	View     beampath.View // the side it is seen from, for its names

	made   curveMade
	places []beampath.Point // in the picture
	half   float64
	cells  [][3]int
	cycle  beampath.Cycle
	fresh  []float64
	levels []float64 // how much each third of a semitone is lit
	heard  float64
	labels beampath.Labels
}

type curveMade struct {
	order int
	cube  bool
	bend  float64
}

// NewCurve is a Curve that has heard nothing.
func NewCurve() *Curve {
	return &Curve{
		Listener: harmony.NewListener(), Order: 5, Bend: 1, Whole: true,
		fresh: make([]float64, acoustics.NoteBins), levels: make([]float64, acoustics.NoteBins),
	}
}

// Hear takes the next samples of the signal, rate a second.
func (c *Curve) Hear(x []float32, rate int) { c.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (c *Curve) Press(held, struck []int) { c.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (c *Curve) Reach() float64 { return Extent }

// Advance moves the light on dt seconds.
func (c *Curve) Advance(dt float64) {
	c.lay()
	if dt <= 0 {
		return
	}
	dt = min(dt, 0.25)
	c.Listener.Advance(dt)
	clear(c.fresh)
	if c.Whole {
		c.Listener.Spectrum(c.fresh)
	}
	for key, l := range c.Listener.Keys {
		for i := range acoustics.NoteSteps { // the note, and a third of a semitone to each side
			if at := key*acoustics.NoteSteps + i - 1; at >= 0 {
				c.fresh[at] = max(c.fresh[at], l)
			}
		}
	}
	rise, fall := 1-math.Exp(-dt/riseTime), 1-math.Exp(-dt/fallTime)
	c.heard = 0
	for i, to := range c.fresh {
		ease := fall
		if to > c.levels[i] {
			ease = rise
		}
		c.levels[i] += (to - c.levels[i]) * ease
		if c.levels[i] < 1e-3 {
			c.levels[i] = 0
		}
		c.heard = max(c.heard, c.levels[i])
	}
}

const (
	// riseTime and fallTime are how many seconds the light takes to come and
	// go. The notes have taken their own time already.
	riseTime = 0.015
	fallTime = 0.08
	// squareSide and cubeSide are half the sides of the picture's square, and
	// of its cube, which has corners to turn.
	squareSide = Extent * 0.87
	cubeSide   = Extent * 0.62
	// namesRoom is how much smaller it is with names round it.
	namesRoom = 0.92
)

// lay lays the curve out, if a knob has moved.
func (c *Curve) lay() {
	now := curveMade{max(c.Order, 1), c.Cube, min(max(c.Bend, 0), 1)}
	if now.order = min(now.order, OrderMaxSquare); c.Cube {
		now.order = min(now.order, OrderMaxCube)
	}
	if now == c.made {
		return
	}
	if now.order != c.made.order || now.cube != c.made.cube {
		c.cells = Cells(now.order, now.cube)
	}
	c.made = now
	c.places, c.half = Bent(c.cells, now.bend)
	c.cycle = c.sound()
}

// Counts are how many cells the line goes through and how long it is, the side
// of the square being 1.
func (c *Curve) Counts() (cells int, long float64) {
	c.lay()
	return len(c.cells), float64(len(c.cells)-1) / float64(int(1)<<c.made.order)
}

// size is how large a step of the curve is in the picture.
func (c *Curve) size() float64 {
	k := squareSide
	if c.made.cube {
		k = cubeSide
	}
	if c.Names {
		k *= namesRoom
	}
	return k / c.half
}

// at is where the line is in the picture, part of its length on.
func (c *Curve) at(part, size float64) beampath.Point {
	along := min(max(part, 0), 1) * float64(len(c.places)-1)
	i := min(int(along), len(c.places)-2)
	along -= float64(i)
	a, b := c.places[i], c.places[i+1]
	for k := range a {
		a[k] = size * (a[k] + along*(b[k]-a[k]))
	}
	return a
}

// The lights.
const (
	restLight = 0.95
	underNote = 0.3
	noteLight = 1.9
	markLight = 1.6
	hueFrom   = 0.1
	hueWide   = 0.8
)

// Beam puts the line now in path.
func (c *Curve) Beam(path *beampath.Path) {
	c.lay()
	path.Reset()
	size := c.size()
	rest := restLight + (underNote-restLight)*c.heard
	// Places enough for a light of its own at each third of a semitone.
	pieces := (2*acoustics.NoteBins + len(c.places) - 2) / (len(c.places) - 1)
	last := pieces * (len(c.places) - 1)
	for i := range last + 1 {
		part := float64(i) / float64(last)
		at, hue := c.at(part, size), hueFrom+hueWide*part
		light := rest + noteLight*c.level(part)
		if i == 0 {
			path.Begin(at, hue, light)
			continue
		}
		path.To(at, hue, light)
	}
	var labels []beampath.Label
	for octave := range acoustics.NoteOctaves {
		part := float64(octave) / acoustics.NoteOctaves
		at, hue := c.at(part, size), hueFrom+hueWide*part
		light := markLight * (1 - 0.4*c.heard)
		path.Rest(at, Extent*0.014, hue, light)
		labels = append(labels, beampath.Label{
			Text: "C" + strconv.Itoa(octave+1), At: at, Room: Extent * 0.02, High: Extent * 0.075, Hue: hue, Light: 1.8, Must: true, Outward: true,
		})
	}
	if c.Names {
		c.labels.Write(path, c.View, labels, Extent)
	}
}

// level is how much the line is lit, part of its length on.
func (c *Curve) level(part float64) float64 {
	at := part*float64(len(c.levels)) - 0.5
	i := int(math.Floor(at))
	at -= float64(i)
	of := func(i int) float64 { return c.levels[min(max(i, 0), len(c.levels)-1)] }
	v := of(i) + at*(of(i+1)-of(i))
	return v * v
}

const (
	// soundHz is how often a second it goes along the line and back at SPD 0.
	soundHz = 440
	// soundPlaces is how many places that is taken at, and soundFine how many
	// each is the mean of.
	soundPlaces = 2048
	soundFine   = 8
)

// sound is the way along the line and back at an even pace.
func (c *Curve) sound() beampath.Cycle {
	out := beampath.Cycle{Hz: soundHz, Places: make([]beampath.Point, soundPlaces)}
	for i := range out.Places {
		for k := range soundFine {
			part := 2 * (float64(i) + float64(k)/soundFine) / soundPlaces
			if part > 1 {
				part = 2 - part
			}
			for a, v := range c.at(part, 1.0/soundFine) {
				out.Places[i][a] += v
			}
		}
	}
	return out.Fitted()
}

// Cycle is the line as a sound: across on X, up on Y and, for a cube, its depth
// on Z.
func (c *Curve) Cycle() beampath.Cycle {
	c.lay()
	return c.cycle
}
