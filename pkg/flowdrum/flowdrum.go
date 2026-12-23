// Package flowdrum plays the drums from a flow: a point runs along the
// attractor, and where it hurries the bass drum is struck, where it lingers
// the snare, and the hi-hat as it passes from one to the other.
//
// It runs a point of its own, not the one that is drawn, which goes round many
// times a frame. It hears nothing, so its drums cannot drive it.
package flowdrum

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// RateMax is the most hits a minute that can be asked for.
const RateMax = 600

// The drums it plays, General MIDI's.
const (
	Kick  = 36
	Snare = 38
	Hat   = 42
	Tom   = 45 // where it hurries on the attractor's other side
)

// Hit is a drum struck At seconds from the start of what was played, or just
// past its end.
type Hit struct {
	At             float64
	Note, Velocity int
}

const (
	looksKept = 4096 // speeds a flow is measured by
	looksSkip = 1024 // and those before it has settled
	lookSteps = 4    // steps from one to the next
	stepsMost = 2048 // steps measured, or played, at a time
	spreadMin = 0.08 // of the log speeds, under which there is no groove
	outOf     = 1e6  // a point this far out has left
)

// restAfter is the seconds after a drum before it may be struck again.
var restAfter = map[int]float64{Kick: 0.13, Tom: 0.13, Snare: 0.13, Hat: 0.07}

// point is a place on the flow.
type point struct {
	at [4]float64
	t  float64
	// hold is the point's place on the loop of a held flow.
	hold dynamics.HoldRun
}

func (p *point) start(key string, sys *dynamics.FlowSys4) {
	ic := dynamics.InitCondFor(key)
	p.at = [4]float64{float64(ic[0]), float64(ic[1]), float64(ic[2]), sys.W0}
	if p.at[0] == 0 && p.at[1] == 0 && p.at[2] == 0 {
		p.at[0] = 0.1 // not stranded at a fixed point
	}
	p.t = 0
}

// speed is the logarithm of how fast the point moves.
func (p *point) speed(sys *dynamics.FlowSys4) float64 {
	dx, dy, dz, dw := sys.At(p.at, p.t)
	v := 0.5 * math.Log(dx*dx+dy*dy+dz*dz+dw*dw+1e-24)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return math.Log(1e-12)
	}
	return v
}

// step moves the point on, or back to its start if it has left.
func (p *point) step(key string, sys *dynamics.FlowSys4, dt float64) {
	if sys.Steer != nil {
		p.at = sys.WithRun(&p.hold).StepAt(p.at, p.t, dt)
	} else {
		p.at = sys.StepAt(p.at, p.t, dt)
	}
	p.t += dt
	for _, v := range p.at {
		if !(math.Abs(v) < outOf) {
			p.start(key, sys)
			return
		}
	}
}

// levels are the speeds the drums are struck at: marks a fifth, two fifths and
// so on of the time is spent under.
type levels struct {
	mark  [4]float64
	half  float64
	slope float64 // the speed's usual change in a step
	side  float64 // the first coordinate past which the tom takes the bass drum's place
	hits  float64 // hits a step
}

func (l *levels) groove() bool { return l.mark[3]-l.mark[0] > spreadMin && l.hits > 0 }

// trigger strikes the drums as the speed crosses the levels, each again only
// once the speed has gone well back.
type trigger struct {
	last             float64
	started          bool
	fast, slow, high bool
}

// next is the drum struck as the speed becomes v, or 0, and how far from the
// last speed to v it was.
func (g *trigger) next(l *levels, v float64) (note int, part float64) {
	was := g.last
	g.last = v
	if !g.started {
		g.started = true
		g.fast, g.slow, g.high = v > l.mark[3], v < l.mark[0], v > l.half
		return 0, 0
	}
	g.fast = g.fast && v > l.mark[2]
	g.slow = g.slow && v < l.mark[1]
	at := 0.0
	switch {
	case !g.fast && v > l.mark[3]:
		g.fast, g.high, note, at = true, true, Kick, l.mark[3]
	case !g.slow && v < l.mark[0]:
		g.slow, g.high, note, at = true, false, Snare, l.mark[0]
	case !g.high && v > l.mark[2]:
		g.high, note, at = true, Hat, l.mark[2]
	case g.high && v < l.mark[1]:
		g.high, note, at = false, Hat, l.mark[1]
	default:
		return 0, 0
	}
	if v != was {
		part = min(max((at-was)/(v-was), 0), 1)
	}
	return note, part
}

// Drummer plays the drums from a flow.
type Drummer struct {
	Rate float64 // hits a minute, about; 0 is off

	key    string
	sign   [5]float64      // the flow and its constants, by what it does at a point
	steer  *dynamics.Steer // what holds it on a loop, if anything does
	scout  point           // measures the flow
	looks  []float64
	sides  []float64
	skip   int
	levels levels
	ready  bool // levels are key's

	run     point
	trigger trigger
	owed    float64 // of a step
	clock   float64 // seconds played
	struck  map[int]float64
	hits    []Hit
}

// On reports whether the drummer plays at all.
func (d *Drummer) On() bool { return d.Rate > 0 }

// Rest stops the drummer until it is given a flow again.
func (d *Drummer) Rest() { d.key, d.ready = "", false }

// Play is the hits of the next seconds along flow key, in order. They are the
// drummer's own, good until the next call.
func (d *Drummer) Play(key string, sys dynamics.FlowSys4, seconds float64) []Hit {
	d.hits = d.hits[:0]
	if !d.On() || !(seconds > 0) || sys.F == nil && sys.FT == nil {
		return nil
	}
	defer func() { d.clock += seconds }()
	dt := sys.Dt()
	if !(dt > 0) {
		return nil
	}
	if sign := signOf(&sys, dt); key != d.key || sign != d.sign || sys.Steer != d.steer {
		if key != d.key {
			d.ready = false
		}
		d.key, d.sign, d.steer = key, sign, sys.Steer
		d.scout.start(key, &sys)
		d.looks, d.sides, d.skip = d.looks[:0], d.sides[:0], looksSkip
	}
	if len(d.looks) < looksKept {
		d.measure(&sys, dt)
	}
	if !d.ready || !d.levels.groove() {
		return nil
	}
	d.play(&sys, dt, seconds)
	return d.hits
}

// signOf tells one flow, or setting of its constants, from another.
func signOf(sys *dynamics.FlowSys4, dt float64) [5]float64 {
	a, b, c, e := sys.At([4]float64{0.7, -1.3, 1.9, 0.4}, 0)
	return [5]float64{a, b, c, e, dt}
}

// measure looks at the flow a little more, and sets the levels once it has
// seen enough. Constants turned while it plays are followed this way too.
func (d *Drummer) measure(sys *dynamics.FlowSys4, dt float64) {
	for range stepsMost / lookSteps {
		for range lookSteps {
			d.scout.step(d.key, sys, dt)
		}
		if d.skip > 0 {
			d.skip--
			continue
		}
		d.looks = append(d.looks, d.scout.speed(sys))
		d.sides = append(d.sides, d.scout.at[0])
		if len(d.looks) == looksKept {
			break
		}
	}
	if len(d.looks) < looksKept {
		return
	}
	l := levels{}
	order := slices.Sorted(slices.Values(d.looks))
	for i := range l.mark {
		l.mark[i] = order[(i+1)*looksKept/5]
	}
	l.half = order[looksKept/2]
	var g trigger
	var sides []float64
	hits, change := 0, 0.0
	for i, v := range d.looks {
		if note, _ := g.next(&l, v); note != 0 {
			hits++
			change += math.Abs(v - d.looks[max(i-1, 0)])
			if note == Kick {
				sides = append(sides, d.sides[i])
			}
		}
	}
	if len(sides) > 0 {
		slices.Sort(sides)
		l.side = sides[len(sides)*7/10] // the bass drum mostly
	}
	if hits > 0 {
		l.hits = float64(hits) / (looksKept * lookSteps)
		l.slope = change / float64(hits) / lookSteps
	}
	d.levels = l
	if !d.ready {
		d.run, d.trigger, d.owed, d.ready = d.scout, trigger{}, 0, true
		d.struck = map[int]float64{}
	}
}

func (d *Drummer) play(sys *dynamics.FlowSys4, dt, seconds float64) {
	rate := min(d.Rate, RateMax) / 60 / d.levels.hits // steps a second
	over := d.owed                                    // of the step begun before this call
	d.owed += rate * seconds
	for n := 1; d.owed >= 1 && n <= stepsMost; n++ {
		d.owed--
		was := d.trigger.last
		d.run.step(d.key, sys, dt)
		v := d.run.speed(sys)
		note, part := d.trigger.next(&d.levels, v)
		if note == 0 {
			continue
		}
		// A whole step late, so that it is never before this call's start.
		at := (float64(n) - over + part) / rate
		if note == Kick && d.run.at[0] > d.levels.side {
			note = Tom
		}
		now := d.clock + at
		if last, ok := d.struck[note]; ok && now-last < restAfter[note] {
			continue
		}
		d.struck[note] = now
		d.hits = append(d.hits, Hit{At: at, Note: note, Velocity: velocity(note, math.Abs(v-was)/(d.levels.slope+1e-12))})
	}
	d.owed = min(d.owed, 1)
}

// velocity is how hard a drum is struck, by how suddenly the speed changed
// beside how it usually does.
func velocity(note int, sudden float64) int {
	soft, hard := 72.0, 120.0
	if note == Hat {
		soft, hard = 40, 85
	}
	return int(soft + (hard-soft)*min(sudden/2, 1))
}
