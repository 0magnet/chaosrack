package differentialmotion

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

// Extent is half the side of the picture.
const Extent = 3.0

// Join is what the beam draws besides the dots.
type Join int

// The joins: nothing, a line from each dot to the next, and the curve all the
// dots are on.
const (
	JoinNone Join = iota
	JoinLines
	JoinCurve
)

// JoinNames are the joins by name.
var JoinNames = []string{"dots", "lines", "curve"}

// Dots is the pattern at a panel's knobs, and what it has heard and played.
type Dots struct {
	Listener *harmony.Listener
	Pattern
	// Run is how many rounds a minute dot 1 makes by itself, from Round on.
	Run    float64
	Lift   float64 // how far the dots stand apart in depth, 0 to 1
	Join   Join
	Scale  Scale
	Lowest int // the MIDI key of dot 1

	ran     float64 // how far RUN has gone
	was     float64 // the round of the last frame
	seen    bool
	heard   float64
	flash   [DotsMax + 1]float64
	strikes []Strike

	cycle beampath.Cycle
	made  cycleMade
}

type cycleMade struct {
	Pattern
	lift float64
}

// NewDots are Dots that have heard nothing.
func NewDots() *Dots {
	return &Dots{Listener: harmony.NewListener(), Pattern: Pattern{Count: 48, Spread: 1}, Lowest: 36}
}

// Hear takes the next samples of the signal, rate a second.
func (d *Dots) Hear(x []float32, rate int) { d.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (d *Dots) Press(held, struck []int) { d.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (d *Dots) Reach() float64 { return Extent }

// Now is the pattern as it stands: Round and what RUN has added.
func (d *Dots) Now() Pattern {
	p := d.Pattern
	p.Count = min(max(p.Count, DotsMin), DotsMax)
	p.Round += d.ran
	if p.Round > 1 {
		p.Round -= math.Floor(p.Round)
	}
	return p
}

// flashSeconds is how fast the light of a dot that crossed goes out.
const flashSeconds = 0.3

// Advance moves the pattern and the light on dt seconds, and has the dots that
// cross the line play.
func (d *Dots) Advance(dt float64) {
	if dt <= 0 {
		return
	}
	d.ran += dt * d.Run / 60
	d.ran -= math.Floor(d.ran)
	if d.Run == 0 {
		d.ran = 0
	}
	d.Listener.Advance(min(dt, 0.25))
	d.heard = 0
	for _, l := range d.Listener.Level {
		d.heard = max(d.heard, l)
	}
	for i := range d.flash {
		d.flash[i] *= math.Exp(-dt / flashSeconds)
	}
	now := d.Now()
	from := d.was
	d.was = now.Round
	// 1 is 0 again, so the way there may be over it.
	move := now.Round - from
	move -= math.Round(move)
	if first := !d.seen; first || dt > pauseMost || math.Abs(move) > moveMost {
		d.seen = true
		return
	}
	crossed := now.Crossings(from, from+move)
	for _, c := range crossed {
		d.flash[c.Speed] = 1
	}
	d.strikes = append(d.strikes[:0], d.Scale.strikes(crossed, d.Lowest, dt)...)
}

// NotesStruck are the notes played since the last call.
func (d *Dots) NotesStruck() []Strike {
	out := d.strikes
	d.strikes = nil
	return out
}

const (
	radius = Extent * 0.9
	// climb is half the height of the figure at a Lift of 1.
	climb = Extent * 0.8
	// lineOver is how far the line goes on past the outermost dot.
	lineOver = 0.08
	// curveSteps is how many pieces a round of the curve is drawn in, and
	// curveLeast how many it has in all at least.
	curveSteps = 32
	curveLeast = 160
)

// The light: a dot's at rest, under a note, and what a note and a crossing add.
const (
	dotLight   = 1.5
	underNote  = 0.35
	noteLight  = 1.6
	flashLight = 1.8
	lineLight  = 0.35
	joinLight  = 0.55
	hueFrom    = 0.04
	hueWide    = 0.86
)

// at is where a dot of that speed is. Its height goes with its speed, as its
// angle does, so all of them are on one screw.
func (d *Dots) at(p Pattern, speed float64) beampath.Point {
	x, y := p.Place(speed)
	part := (speed - 1) / float64(p.Count-1)
	return beampath.Point{radius * x, radius * y, climb * min(max(d.Lift, 0), 1) * (2*part - 1)}
}

// Beam puts the figure now in path.
func (d *Dots) Beam(path *beampath.Path) {
	path.Reset()
	p := d.Now()
	count := float64(p.Count)
	hue := func(speed float64) float64 { return hueFrom + hueWide*(speed-1)/(count-1) }

	start := p
	start.Round = 0
	const lineSteps = 24
	for i := range lineSteps + 1 {
		speed := 1 + (count-1)*float64(i)/lineSteps
		at := d.at(start, speed)
		if i == 0 {
			path.Begin(at, hue(speed), lineLight)
		}
		path.To(at, hue(speed), lineLight)
	}
	outer := d.at(start, count)
	if p.Spread < 0 {
		outer = d.at(start, 1)
	}
	over := outer
	over[0] += Extent * lineOver
	path.Line(outer, over, hueFrom, lineLight)

	switch d.Join {
	case JoinLines:
		for k := 1; k < p.Count; k++ {
			speed := float64(k)
			path.Line(d.at(p, speed), d.at(p, speed+1), hue(speed), joinLight)
		}
	case JoinCurve:
		steps := curveLeast + int(curveSteps*(count-1)*math.Abs(p.Round))
		for i := range steps + 1 {
			speed := 1 + (count-1)*float64(i)/float64(steps)
			if i == 0 {
				path.Begin(d.at(p, speed), hue(speed), joinLight)
				continue
			}
			path.To(d.at(p, speed), hue(speed), joinLight)
		}
	case JoinNone:
	}

	size := Extent * 0.02 * min(1, math.Sqrt(48/count))
	rest := dotLight * (1 + (underNote-1)*d.heard)
	for k := 1; k <= p.Count; k++ {
		class := d.Scale.Note(k, d.Lowest) % harmony.Classes
		light := rest + noteLight*d.Listener.Level[class] + flashLight*d.flash[k]
		path.Rest(d.at(p, float64(k)), size*(1+0.8*d.flash[k]), hue(float64(k)), light)
	}
}

// cycleHz is how often a second the sound goes through the dots at SPD 0.
const cycleHz = 110

// Cycle is the sound: the dots' places one after another, the slowest first.
func (d *Dots) Cycle() beampath.Cycle {
	now := cycleMade{d.Now(), d.Lift}
	if now == d.made {
		return d.cycle
	}
	d.made = now
	d.cycle = beampath.Cycle{Hz: cycleHz, Places: make([]beampath.Point, 0, now.Count)}
	for k := 1; k <= now.Count; k++ {
		d.cycle.Places = append(d.cycle.Places, d.at(now.Pattern, float64(k)))
	}
	d.cycle = d.cycle.Fitted()
	return d.cycle
}
