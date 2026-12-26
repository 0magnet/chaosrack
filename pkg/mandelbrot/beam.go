package mandelbrot

import (
	"math"
	"math/cmplx"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

const (
	// Extent is half the side of the picture.
	Extent = 3.0
	// StepsMax is the most of an Orbit's Steps.
	StepsMax = 400
	// XMin is the least of its X.
	XMin = -2.1
	// XMax is the most of it.
	XMax = 0.6
	// YMax is how far its Y goes each way.
	YMax = 1.2
)

// Orbit is the way of the point 0 under z -> z*z + c, at a panel's knobs.
type Orbit struct {
	Listener *harmony.Listener
	X, Y     float64 // c, while Bulb is 0
	Bulb     int     // the bulb c is in (BulbPoint), or 0
	Edge     float64 // how near the bulb's edge, 0 to 1
	Round    float64 // which way out, in degrees
	Steps    int     // how many are drawn before the loop it settles on
	Solid    bool    // the steps drawn upward

	made orbitMade
	c    complex128
	fate Fate
	way  []complex128 // the first places, from 0

	beampath.Fitting[orbitFrame]

	shape []beampath.Point // a round of the sound, its swing 1
	hz    float64
	loud  float64 // what it is to be played at
	now   float64 // and is
	cycle beampath.Cycle
	at    float64 // how loud cycle is
	heard float64
}

type orbitMade struct {
	c     complex128
	steps int
	made  bool
}

// NewOrbit is an Orbit that has heard nothing.
func NewOrbit() *Orbit {
	return &Orbit{Listener: harmony.NewListener(), X: -0.17, Y: 0.69, Edge: 0.5, Round: 90, Steps: 60, now: -1}
}

// Hear takes the next samples of the signal, rate a second.
func (o *Orbit) Hear(x []float32, rate int) { o.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (o *Orbit) Press(held, struck []int) { o.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (o *Orbit) Reach() float64 { return Extent }

// loudTime is how many seconds the sound takes to get from one loudness to
// another's.
const loudTime = 0.12

// Advance moves the notes' light and the sound's loudness on dt seconds.
func (o *Orbit) Advance(dt float64) {
	o.follow()
	if dt <= 0 {
		o.now = o.loud
		return
	}
	step := dt / loudTime
	o.now += min(max(o.loud-o.now, -step), step)
	o.Listener.Advance(min(dt, 0.25))
	o.heard = 0
	for _, l := range o.Listener.Level {
		o.heard = max(o.heard, l)
	}
}

// Point is c.
func (o *Orbit) Point() complex128 {
	if o.Bulb > 0 {
		return BulbPoint(o.Bulb, o.Edge, o.Round/360)
	}
	return complex(min(max(o.X, XMin), XMax), min(max(o.Y, -YMax), YMax))
}

// follow follows the point, if a knob has moved.
func (o *Orbit) follow() {
	now := orbitMade{o.Point(), min(max(o.Steps, 1), StepsMax), true}
	if now == o.made {
		return
	}
	o.made, o.c = now, now.c
	o.fate = FateOf(o.c)
	o.way = append(o.way[:0], 0)
	for z := complex(0, 0); len(o.way) <= now.steps && cmplx.Abs(z) <= away; {
		z = z*z + o.c
		o.way = append(o.way, z)
	}
	o.sound()
}

// orbitFrame is the middle of the picture and its scale.
type orbitFrame struct {
	mid   complex128
	scale float64
}

// frame fits the picture to the outline and the places the point goes to
// before it runs away.
func (o *Orbit) frame() orbitFrame {
	left, right, high := -2.0, 0.48, 1.13
	low := -high
	for _, places := range [][]complex128{o.way, o.fate.Loop} {
		for _, z := range places {
			if cmplx.Abs(z) > away {
				continue
			}
			left, right = min(left, real(z)), max(right, real(z))
			low, high = min(low, imag(z)), max(high, imag(z))
		}
	}
	return orbitFrame{complex((left+right)/2, (low+high)/2), 0.93 * Extent / (max(right-left, high-low) / 2)}
}

// The sound.
const (
	// stepRate is how many steps a second the point takes at SPD 0.
	stepRate = 2640
	// soundSteps is how many steps are played of a point that does not settle.
	soundSteps = 96
	// lateFull is the step it runs away on from which that is heard in full.
	lateFull = 12
	// swingHalf is the swing that is played at half the level. Small swings
	// are played louder than they are, but one of nothing is nothing.
	swingHalf = 0.12
)

// sound makes a round of the waveform.
func (o *Orbit) sound() {
	places, loud := o.fate.Loop, 1.0
	switch {
	case o.fate.Out > 0:
		loud = min(max((o.fate.Late-1)/(lateFull-1), 0), 1)
		places = nil
		for z := complex(0, 0); len(places) < soundSteps && cmplx.Abs(z) <= away; z = z*z + o.c {
			places = append(places, z)
		}
	case len(places) == 0:
		for z := complex(0, 0); len(places) < soundSteps; z = z*z + o.c {
			places = append(places, z)
		}
	}
	mean := complex(0, 0)
	for _, z := range places {
		mean += z / complex(float64(len(places)), 0)
	}
	swing := 0.0
	for _, z := range places {
		swing = max(swing, math.Abs(real(z-mean)), math.Abs(imag(z-mean)))
	}
	if swing < 1e-6 || loud == 0 {
		// One place makes no sound: what was heard goes out.
		o.loud = 0
		return
	}
	o.loud = loud * swing / (swing + swingHalf)
	// Half of a step it rests on the place, and half it is on the way.
	pieces := min(max(1536/len(places), 16), 256)
	o.shape = make([]beampath.Point, 0, pieces*len(places))
	for i, z := range places {
		next := places[(i+1)%len(places)]
		for k := range pieces {
			at := (z + (next-z)*complex(max(2*float64(k)/float64(pieces)-1, 0), 0) - mean) / complex(swing, 0)
			o.shape = append(o.shape, beampath.Point{real(at), imag(at)})
		}
	}
	o.hz = stepRate / float64(len(places))
	o.cycle = beampath.Cycle{}
}

// Cycle is the loop the point settles on as a sound, or its way if it has
// none: across on X and up on Y.
func (o *Orbit) Cycle() beampath.Cycle {
	o.follow()
	if o.now < 0 {
		o.now = o.loud
	}
	if o.now == 0 || len(o.shape) == 0 {
		return beampath.Cycle{}
	}
	if len(o.cycle.Places) == 0 || o.at != o.now {
		o.at = o.now
		o.cycle = beampath.Cycle{Hz: o.hz, Places: make([]beampath.Point, len(o.shape))}
		for i := range o.shape {
			o.cycle.Places[i] = o.played(i)
		}
	}
	return o.cycle
}

func (o *Orbit) played(i int) beampath.Point {
	return beampath.Point{o.now * o.shape[i][0], o.now * o.shape[i][1]}
}

// Counts are how many places the point goes round in the end, or 0, and the
// step it runs away on, or 0.
func (o *Orbit) Counts() (loop, out int) {
	o.follow()
	return len(o.fate.Loop), o.fate.Out
}

// place is where z is in the picture, part of the way up.
func (o *Orbit) place(z complex128, part float64) beampath.Point {
	fit := o.Held(nil, o.frame)
	z = (z - fit.mid) * complex(fit.scale, 0)
	if !o.Solid {
		return beampath.Point{real(z), imag(z), 0}
	}
	return beampath.Point{0.8 * real(z), Extent * 0.9 * (2*part - 1), -0.8 * imag(z)}
}

// The colors and the lights.
const (
	outlineHue   = 0.62
	outlineLight = 0.42
	outlineNote  = 1.7
	wayLight     = 0.55
	loopLight    = 1.5
	loopSpot     = Extent * 0.016
	pointHue     = 0.97
)

// Beam puts the outline and the point's way in path.
func (o *Orbit) Beam(path *beampath.Path) {
	o.follow()
	path.Reset()
	for i, part := range Outline() {
		light := outlineLight + outlineNote*o.Listener.Level[i%harmony.Classes]
		for k, c := range part {
			if k == 0 {
				path.Begin(o.place(c, 0), outlineHue, light)
				continue
			}
			path.To(o.place(c, 0), outlineHue, light)
		}
	}
	under := 1 - 0.25*o.heard
	loops := len(o.fate.Loop)
	hue := func(step int) float64 {
		if loops > 1 {
			return 0.04 + 0.5*float64(step%loops)/float64(loops)
		}
		return 0.04 + 0.5*float64(step)/float64(len(o.way))
	}
	o.wayDraw(path, hue, under)
	if loops > 0 && !o.Solid {
		for i := range loops {
			a, b := o.place(o.fate.Loop[i], 0), o.place(o.fate.Loop[(i+1)%loops], 0)
			path.Line(a, b, hue(i), loopLight*under)
		}
		for i, z := range o.fate.Loop {
			path.Rest(o.place(z, 0), loopSpot, hue(i), 1.6*under)
		}
	}
	path.Rest(o.place(o.c, 0), loopSpot, pointHue, 1.8)
}

// wayDraw draws the way from 0, to the edge of the picture if it runs away.
func (o *Orbit) wayDraw(path *beampath.Path, hue func(int) float64, under float64) {
	light := wayLight
	if o.Solid || len(o.fate.Loop) == 0 {
		light = 1.1
	}
	light *= under
	last := len(o.way) - 1
	part := func(i int) float64 { return float64(i) / float64(max(last, 1)) }
	path.Begin(o.place(o.way[0], 0), hue(0), light)
	for i := 1; i <= last; i++ {
		to, end := o.place(o.way[i], part(i)), light
		if cmplx.Abs(o.way[i]) > away {
			to, end = o.edged(o.place(o.way[i-1], part(i-1)), to), 0
		}
		path.To(to, hue(i-1), end)
		if end == 0 {
			break
		}
		if i < last {
			path.Begin(to, hue(i), light)
		}
	}
}

// edged is b, or where the way from a to it leaves the picture.
func (o *Orbit) edged(a, b beampath.Point) beampath.Point {
	part := 1.0
	for i := range b {
		if far := math.Abs(b[i]); far > Extent {
			side := math.Copysign(Extent, b[i])
			part = min(part, (side-a[i])/(b[i]-a[i]))
		}
	}
	for i := range b {
		b[i] = a[i] + part*(b[i]-a[i])
	}
	return b
}
