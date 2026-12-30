package basin

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The sound: the way of the point, or its final pattern alone, gone along at
// the system's Pace and round again.

// Voice is a way as a sound: a round of it and how loud it is.
type Voice struct {
	shape []beampath.Point // its swing 1
	hz    float64
	loud  float64 // what it is to be played at
	now   float64 // and is, below 0 before there was any
	cycle beampath.Cycle
	at    float64 // how loud cycle is
}

const (
	// loudTime is how many seconds the sound takes to get from one loudness to
	// another's.
	loudTime = 0.12
	// swingHalf is the swing played at half the level, in halves of the map as it
	// opens: small swings are played louder than they are.
	swingHalf = 0.05
	// returnPart is how much of a round goes back to its start.
	returnPart = 0.03
	// stepPlaces is into how many places a jump is cut.
	stepPlaces = 32
	// setHeard is how many ticks of a set are played.
	setHeard = 4000
)

// NewVoice is a Voice with nothing to say.
func NewVoice() Voice { return Voice{now: -1} }

// Advance moves the loudness on dt seconds.
func (v *Voice) Advance(dt float64) {
	if dt <= 0 || v.now < 0 {
		v.now = v.loud
		return
	}
	step := dt / loudTime
	v.now += min(max(v.loud-v.now, -step), step)
}

// Make has the voice go through places hz times a second, less where it is not
// closed and has to go back. It rests on each if it goes in jumps. half is the
// swing that is played at half the level.
func (v *Voice) Make(places []beampath.Point, closed, jumps bool, half, hz float64) {
	low := beampath.Point{math.Inf(1), math.Inf(1), math.Inf(1)}
	high := beampath.Point{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, p := range places {
		for k := range p {
			low[k], high[k] = min(low[k], p[k]), max(high[k], p[k])
		}
	}
	swing := max((high[0]-low[0])/2, (high[1]-low[1])/2, (high[2]-low[2])/2)
	if len(places) < 2 || !(swing > 2e-3*half) {
		v.loud = 0 // one place makes no sound: what was heard goes out
		return
	}
	v.loud = swing / (swing + half)
	at := func(p beampath.Point) beampath.Point {
		for k := range p {
			p[k] = (p[k] - (low[k]+high[k])/2) / swing
		}
		return p
	}
	shape := make([]beampath.Point, 0, len(places))
	for i, p := range places {
		if !jumps {
			shape = append(shape, at(p))
			continue
		}
		// Half of a step it rests on the place, and half it is on the way.
		if i == len(places)-1 && !closed {
			break
		}
		a, b := at(p), at(places[(i+1)%len(places)])
		for k := range stepPlaces {
			shape = append(shape, between(a, b, max(2*float64(k)/stepPlaces-1, 0)))
		}
	}
	whole := 1.0
	if !closed {
		back := max(int(returnPart*float64(len(shape))), 2)
		whole = float64(len(shape)+back) / float64(len(shape))
		from, to := shape[len(shape)-1], shape[0]
		for i := range back {
			shape = append(shape, between(from, to, 0.5-0.5*math.Cos(math.Pi*float64(i+1)/float64(back+1))))
		}
	}
	v.shape, v.hz, v.cycle = shape, hz/whole, beampath.Cycle{}
}

// Cycle is the voice as it is now.
func (v *Voice) Cycle() beampath.Cycle {
	if v.now < 0 {
		v.now = v.loud
	}
	if v.now == 0 || len(v.shape) == 0 {
		return beampath.Cycle{}
	}
	if len(v.cycle.Places) == 0 || v.at != v.now {
		v.at = v.now
		v.cycle = beampath.Cycle{Hz: v.hz, Places: make([]beampath.Point, len(v.shape))}
		for i, p := range v.shape {
			for k := range p {
				p[k] *= v.now
			}
			v.cycle.Places[i] = p
		}
	}
	return v.cycle
}

// soundMake makes the round anew.
func (e *Explorer) soundMake() {
	system, known := SystemOf(e.View), e.chart.Known
	states, ticks := e.way.states, 0.0
	if n := len(e.way.ticks); n > 0 {
		ticks = e.way.ticks[n-1]
	}
	e.heardLast = e.Last
	closed := e.way.closed
	if closed {
		states = states[1:]
	}
	if e.Last {
		states, ticks = nil, 0
		if i := int(e.way.end); i < len(known.List) {
			end := &known.List[i]
			ticks, closed = float64(len(end.Places)), end.Kind != EndSet
			if end.Kind == EndSet {
				ticks = setHeard
			}
			v := end.Places[0]
			for range int(ticks) {
				known.law.Trace(&v, func(at State) { states = append(states, at) })
			}
		}
	}
	// What has gone off is heard as far as the map's edge and a little over.
	for i, v := range states {
		if x, y := e.spot(v); !(max(math.Abs(x), math.Abs(y)) < 4*math.Pow(2, e.View.Zoom)) {
			ticks *= float64(i) / float64(len(states))
			states = states[:i]
			break
		}
	}
	places := make([]beampath.Point, len(states))
	for i, v := range states {
		places[i] = beampath.Point{v[0], v[1], v[2]}
		if system.Size[2] == 0 || system.Size[3] > 0 {
			places[i][2] = 0 // no third way to go, or a speed
		}
	}
	e.voice.Make(places, closed, system.Steps, swingHalf*system.Half, system.Pace/ticks)
}

// Cycle is the way as a sound, or the final pattern: across on X, up on Y, and
// the third coordinate of a flow that has one on Z.
func (e *Explorer) Cycle() beampath.Cycle {
	e.follow()
	if e.heardLast != e.Last && e.View.Of == nil {
		e.soundMake()
	}
	return e.voice.Cycle()
}
