// Package wander is a chaotic flow as a modulation source: three voltages
// between -1 and 1 that move as a slow oscillator's do and never quite repeat,
// until the flow is held on one of its loops. The page and the native rack
// run it alike, sample for sample, from the same start.
package wander

import (
	"math"
	"sync"
)

const (
	// StepsPerTurn is how finely the path is worked out. It is the same at
	// every rate, so a rate changes how fast the path is followed and never
	// the path.
	StepsPerTurn = 256
	// jumpSeconds is how long an output takes to come over to a new start.
	jumpSeconds = 0.05
	// letGo is how far off its loop the flow is let go, as a share of its
	// reach. It takes a few turns to grow into chaos again.
	letGo = 0.02
	// strayMost is how far past its reach a flow may be before it is taken to
	// be lost and is started again. None has been seen to.
	strayMost = 1.5

	trailStride = StepsPerTurn / TrailTurn
	// TrailTurn is how many places of the trail are one turn.
	TrailTurn = 64
	trailMost = 2 * TrailTurn
	// rateMost is a bound no knob comes to.
	rateMost = 1000
)

// Source is one running flow.
type Source struct {
	flow, loop int
	rate       float64
	frozen     bool

	raw   [3]float64   // the flow's own state, at b, while it is free
	on    [][3]float64 // the loop it is held on, in outputs, or nil
	place int          // where on it b is
	a, b  [3]float64   // the outputs a step ago and at the step to come
	at    float64      // how far from a to b it is
	moved bool         // it has been heard or seen since it was started

	// off is what the outputs still have of where they were before a jump,
	// at falling shares of it.
	off      [3]float64
	left     float64 // the share, from 1 to 0
	perStep  float64
	perSec   float64
	trail    [trailMost][3]float64
	trailed  int
	untraced int
}

// NewSource is the first flow at its start.
func NewSource() *Source {
	s := &Source{rate: RateOfKnob(RateKnobDefault)}
	s.begin()
	return s
}

// begin puts the flow, or its loop, at its start.
func (s *Source) begin() {
	f := &Flows[s.flow]
	s.raw, s.on, s.at, s.place = f.start, nil, 0, 0
	if s.loop > 0 {
		s.on = loopTable(s.flow, s.loop)
		s.b = s.on[0]
	} else {
		s.b = f.output(s.raw)
	}
	s.forward()
	s.trailed, s.untraced = 0, 0
}

// output is state p as the three outputs, each -1 to 1.
func (f *Flow) output(p [3]float64) (o [3]float64) {
	for k := range o {
		o[k] = (p[k] - f.middle[k]) / f.reach[k]
	}
	return o
}

// jump has change move the source, and the outputs come over from where they
// were, by perStep of the way a step or perSec of it a second.
func (s *Source) jump(perStep, perSec float64, change func()) {
	was := s.Now()
	moved := s.moved
	change()
	s.left = 0
	if !moved {
		return
	}
	now := s.Now()
	for k := range s.off {
		s.off[k] = was[k] - now[k]
	}
	s.left, s.perStep, s.perSec = 1, perStep, perSec
}

// FlowSet chooses the flow, from its start.
func (s *Source) FlowSet(key string) {
	if i := FlowByKey(key); i != s.flow {
		s.jump(0, 1/jumpSeconds, func() { s.flow = i; s.begin() })
	}
}

// Showing is the flow by its key, and the loop it is held on, 0 for free.
func (s *Source) Showing() (flow string, loop int) { return Flows[s.flow].Key, s.loop }

// RateSet is how many times a second the flow goes round.
func (s *Source) RateSet(turns float64) {
	if turns >= 0 { // and is a number
		s.rate = min(turns, rateMost)
	}
}

// FreezeSet has the flow stand where it is.
func (s *Source) FreezeSet(on bool) { s.frozen = on }

// Restart puts the flow back at its start. The same settings then give the
// same path again.
func (s *Source) Restart() {
	s.jump(0, 1/jumpSeconds, s.begin)
	s.moved = s.left > 0
}

// LoopSet holds the flow on its loop n, from 1, or lets it go for 0. It is
// brought onto the loop over a turn, at the loop's nearest place, and let go a
// little off it, so that it breaks away as chaos does: slowly, then all at
// once.
func (s *Source) LoopSet(n int) {
	n = min(max(n, 0), Loops)
	if n == s.loop {
		return
	}
	s.loop = n
	if !s.moved {
		s.begin()
		return
	}
	s.jump(1.0/StepsPerTurn, 0, func() {
		if n > 0 {
			on := loopTable(s.flow, n)
			i := nearest(on, s.a, s.b)
			s.on, s.place = on, (i+1)%len(on)
			s.a, s.b = on[i], on[s.place]
			return
		}
		f := &Flows[s.flow]
		for k := range s.raw {
			s.a[k] += letGo
			s.raw[k] = f.middle[k] + float64(s.b[k]*f.reach[k]) + float64(letGo*f.reach[k])
		}
		s.on, s.b = nil, f.output(s.raw)
	})
}

// nearest is the place on a loop most like the step from a to b, by where it
// is and by where it is going.
func nearest(on [][3]float64, a, b [3]float64) int {
	const pace = StepsPerTurn / (2 * math.Pi) // a step as a share of a circle's radius
	best, least := 0, math.Inf(1)
	for i := range on {
		p, q := &on[i], &on[(i+1)%len(on)]
		d := 0.0
		for k := range a {
			off, way := a[k]-p[k], pace*((b[k]-a[k])-(q[k]-p[k]))
			d += float64(off*off) + float64(way*way)
		}
		if d < least {
			best, least = i, d
		}
	}
	return best
}

// forward is one step along the path.
func (s *Source) forward() {
	s.a = s.b
	if s.on != nil {
		s.place++
		if s.place == len(s.on) {
			s.place = 0
		}
		s.b = s.on[s.place]
	} else {
		f := &Flows[s.flow]
		s.raw = f.step(s.raw, f.turn/StepsPerTurn)
		s.b = f.output(s.raw)
		for _, v := range s.b {
			if !(v < strayMost && v > -strayMost) { // or is no number
				s.raw = f.start
				s.b = f.output(s.raw)
				break
			}
		}
	}
	if s.left > 0 {
		s.left = max(s.left-s.perStep, 0)
	}
	s.untraced++
	if s.untraced >= trailStride {
		s.untraced = 0
		s.trail[s.trailed%trailMost] = s.between(0)
		s.trailed++
	}
}

// Advance moves the source on by seconds.
func (s *Source) Advance(seconds float64) {
	s.moved = true
	if s.frozen {
		return
	}
	if s.left > 0 {
		s.left = max(s.left-float64(seconds*s.perSec), 0)
	}
	s.at += float64(float64(seconds*s.rate) * StepsPerTurn)
	for s.at >= 1 {
		s.at--
		s.forward()
	}
}

// Now is the three outputs.
func (s *Source) Now() [3]float64 { return s.between(s.at) }

// between is the three outputs at at of the way through the step.
func (s *Source) between(at float64) (o [3]float64) {
	w := 0.0
	if s.left > 0 {
		w = float64(float64(s.left*s.left) * (3 - float64(2*s.left)))
	}
	for k := range o {
		v := s.a[k] + float64(at*(s.b[k]-s.a[k])) + float64(w*s.off[k])
		o[k] = min(max(v, -1), 1)
	}
	return o
}

// Render makes the next n samples of each output at rate samples a second.
func (s *Source) Render(out *[3][]float32, n int, rate float64) {
	for c := range out {
		if cap(out[c]) < n {
			out[c] = make([]float32, n)
		}
		out[c] = out[c][:n]
	}
	each := 1 / rate
	for i := range n {
		s.Advance(each)
		o := s.Now()
		out[0][i], out[1][i], out[2][i] = float32(o[0]), float32(o[1]), float32(o[2])
	}
}

// Trail is where the flow has lately been, oldest first and where it is now
// last, as the readout draws it: x across and the flow's own axis upward, each
// -1 to 1.
func (s *Source) Trail() [][2]float64 {
	n := min(s.trailed, trailMost)
	out := make([][2]float64, 0, n+1)
	up := Flows[s.flow].up
	for i := s.trailed - n; i < s.trailed; i++ {
		p := &s.trail[i%trailMost]
		out = append(out, [2]float64{p[0], p[up]})
	}
	o := s.Now()
	return append(out, [2]float64{o[0], o[up]})
}

// Shape is the whole path the source follows, for the readout to draw dimly
// under it: the loop, or some turns of the flow. The same one is answered
// every time.
func (s *Source) Shape() [][2]float64 { return shapeOf(s.flow, s.loop) }

const shapeTurns = 24

type loopKey struct{ flow, loop int }

// tables are the loops and the shapes made so far.
var tables struct {
	mu     sync.Mutex
	loops  map[loopKey][][3]float64
	shapes map[loopKey][][2]float64
}

// loopTable is loop n of a flow in outputs, a step apart. What is left open
// between its end and its start is spread along it, so it repeats exactly.
func loopTable(flow, n int) [][3]float64 {
	key := loopKey{flow, n}
	tables.mu.Lock()
	defer tables.mu.Unlock()
	if t := tables.loops[key]; t != nil {
		return t
	}
	f := &Flows[flow]
	l := f.loops[n-1]
	steps := l.turns * StepsPerTurn
	out := make([][3]float64, steps)
	p, h := l.at, l.period/float64(steps)
	for i := range out {
		out[i] = f.output(p)
		p = f.step(p, h)
	}
	open := f.output(p)
	for k := range open {
		open[k] -= out[0][k]
	}
	for i := range out {
		for k := range open {
			out[i][k] -= float64(open[k] * (float64(i) / float64(steps)))
		}
	}
	if tables.loops == nil {
		tables.loops = map[loopKey][][3]float64{}
	}
	tables.loops[key] = out
	return out
}

func shapeOf(flow, loop int) [][2]float64 {
	key := loopKey{flow, loop}
	var on [][3]float64
	if loop > 0 {
		on = loopTable(flow, loop)
	}
	tables.mu.Lock()
	defer tables.mu.Unlock()
	if t := tables.shapes[key]; t != nil {
		return t
	}
	f := &Flows[flow]
	var out [][2]float64
	add := func(o [3]float64) { out = append(out, [2]float64{min(max(o[0], -1), 1), min(max(o[f.up], -1), 1)}) }
	if on != nil {
		for i := 0; i < len(on); i += trailStride {
			add(on[i])
		}
		add(on[0])
	} else {
		p := f.start
		for i := range shapeTurns * StepsPerTurn {
			if i%trailStride == 0 {
				add(f.output(p))
			}
			p = f.step(p, f.turn/StepsPerTurn)
		}
	}
	if tables.shapes == nil {
		tables.shapes = map[loopKey][][2]float64{}
	}
	tables.shapes[key] = out
	return out
}
