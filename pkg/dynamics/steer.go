package dynamics

import (
	"math"
	"strconv"
	"strings"
	"sync"
)

// Holding a chaotic flow on one of its hidden loops with small nudges, and
// letting it go again.
//
// The method is the first of the two in K. Pyragas, "Continuous control of
// chaos by self-controlling feedback", Physics Letters A 170, 421 (1992),
// section 2, "External force control": a push K·(y(t) − x) toward the loop y,
// which is nothing on the loop, so what is held is the flow's own motion and
// not a different one; the push is kept under a limit, equation 4, so that it
// is small all the while and the flow is caught when it comes near of itself.
// Every coordinate is pushed (his "multivariable control", the same paper),
// which holds the more firmly the larger K is, and y is the loop's point
// nearest the state rather than one on a clock, so a push never hurries the
// flow along.
//
// His second method, delayed feedback, needs no loop to be known, but fails
// for the Lorenz flow's loops and others with an odd number of multipliers
// above one (H. Nakajima, Physics Letters A 232, 207 (1997); for flows without
// a clock E. Hooton and A. Amann, Physical Review Letters 109, 154101 (2012)).
// The loops here are found first (loop.go), so one method serves every flow.

const (
	// HoldSuffix ends the id of a flow's HOLD.
	HoldSuffix = "-hold"
	// HoldLoopSuffix ends the id of a flow's LOOP.
	HoldLoopSuffix = "-loop"

	// steerPushMost is the hardest a nudge may be, as a share of the loop's
	// usual speed: F₀ of equation 4.
	steerPushMost = 0.05
	// steerReach is how far from the loop nudges begin, as a share of the
	// attractor's size. Past it the flow is left alone.
	steerReach = 1.0 / loopCellsAcross
	// steerOn is how near the loop a run is taken to be on it: an eighth of a
	// pixel of a figure a thousand pixels across.
	steerOn = 1e-4
	// steerHeldOff is how near the loop a held state is.
	steerHeldOff = 0.005
	// steerAsksMost is how many times a loop that was lost when the constants
	// moved is asked for again at the same ones before it is searched for: a
	// search takes tens of milliseconds, too long while a knob is turning.
	steerAsksMost = 12
)

// steerKnobs are one flow's HOLD, 0 to 1, and LOOP, from 1.
type steerKnobs struct{ hold, loop float32 }

// steerKnobsOf are the flows' that have loops to hold, or a reason not to.
var steerKnobsOf = func() map[string]*steerKnobs {
	out := map[string]*steerKnobs{}
	for mode := range loopSeeds {
		out[mode] = &steerKnobs{loop: 1}
	}
	for mode := range holdRefusals {
		out[mode] = &steerKnobs{loop: 1}
	}
	return out
}()

// steerParams are mode's HOLD and LOOP, after its INTG position.
func steerParams(mode string) []Param {
	k, ok := steerKnobsOf[mode]
	if !ok {
		return nil
	}
	return []Param{
		{mode + HoldSuffix, "hold", &k.hold, 0, 0, 1, 0.01},
		{mode + HoldLoopSuffix, "loop", &k.loop, 1, 1, float32(max(HoldLoops(mode), 2)), 1},
	}
}

// SteerParam reports whether id is a flow's HOLD or LOOP, and which flow's.
func SteerParam(id string) (mode string, ok bool) {
	for _, s := range []string{HoldSuffix, HoldLoopSuffix} {
		if mode, ok := strings.CutSuffix(id, s); ok && steerKnobsOf[mode] != nil {
			return mode, true
		}
	}
	return "", false
}

// HoldKnown reports whether mode has a HOLD, one that refuses included.
func HoldKnown(mode string) bool { return steerKnobsOf[mode] != nil }

// HoldLoops is how many loops mode can be held on, 0 for none.
func HoldLoops(mode string) int { return len(loopSeeds[mode].loops) }

// HoldRefusal is why mode cannot be held, "" for a flow that can, or that has
// no HOLD at all.
func HoldRefusal(mode string) string { return holdRefusals[mode] }

// loopSeed is where one of a flow's loops is at its constants' defaults: close
// enough for Newton's method to have it at once (loop.go).
type loopSeed struct {
	turns  int // rises through the section
	period float64
	at     state4
	stiff  float64 // how much of the flow's own stretching its nudges answer
}

// flowLoops are a flow's loops, as TestLoopSeeds writes them (loopseeds.go).
type flowLoops struct {
	axis  int
	step  float64
	ext   state4
	loops []loopSeed
}

// Steer holds a flow on a loop. It is the same for every run of the flow, so
// the picture and the sound, or a whole swarm, can be held by the one.
type Steer struct {
	loop *Loop
	gain []float64 // K at each of the loop's samples
	most float64
}

// newSteer is l held at hold, 0 to 1. At 1 the pull is twice what a small
// distance needs to be brought in by well over half in a turn, against the
// flow's own growth; under 0.05 to 0.4, by the loop, the flow slips off.
func newSteer(l *Loop, hold, stiff float64) *Steer {
	s := &Steer{loop: l, gain: make([]float64, len(l.at)), most: steerPushMost * l.speed}
	pull := 1.5*max(l.Exponent(), 0) + float64(l.Turns)/l.Period
	for i := range s.gain {
		s.gain[i] = 2 * hold * (pull + stiff*max(l.stretch[i], 0))
	}
	return s
}

// holdStrength is the hold of a HOLD knob off 0: from a half, at which every
// loop is known to hold (TestLoopSeeds), so that no position of it slips.
func holdStrength(knob float64) float64 { return 0.5 + 0.5*min(knob, 1) }

// HoldRun is what one run of a flow remembers of being held, between one look
// at the flow (FlowSteered4) and the next: where along the loop it was. A loop
// passes close by itself in places, and a run has to keep to the strand it is
// on to be brought round.
type HoldRun struct {
	loop *Loop // the one it is on, nil while it is on none
	pos  float64
	off  float64 // how far from the loop it was, as a share of the attractor's size
	// riding is a run so near its loop that it is read off it, and at the state
	// it was left in: one moved since is off it.
	riding bool
	// waits is how many steps a run away from the loop takes before it looks
	// for it again.
	waits int8
	at    state4
}

// steerWaits is a run's waits: it is about as many steps as cross steerReach.
const steerWaits = 3

// push is the nudge at v for the run r and its size, 0 away from the loop.
// turns is how many steps of Newton's method go from r.pos to the place
// nearest v.
func (s *Steer) push(r *HoldRun, v *state4, turns int) (u state4, size float64) {
	var p loopPlace
	on := r.loop == s.loop
	if on {
		p = s.loop.settle(v, r.pos, turns)
		on = p.off < steerReach
	}
	if !on {
		p, on = s.loop.nearest(v)
		on = on && p.off < steerReach
	}
	if !on {
		r.loop = nil
		return u, 0
	}
	r.loop, r.pos, r.off = s.loop, p.pos, p.off
	gain := s.gain[int(p.pos)]
	for k := range u {
		u[k] = gain * (p.at[k] - v[k])
		size += u[k] * u[k]
	}
	size = math.Sqrt(size)
	if size > s.most {
		for k := range u {
			u[k] *= s.most / size
		}
		size = s.most
	}
	return u, size
}

// Nudge is the size of the nudge at v as a share of the loop's usual speed,
// and whether v is on the loop, near enough to call it held.
func (s *Steer) Nudge(v [4]float64) (share float64, held bool) {
	p, ok := s.loop.nearest(&v)
	if !ok {
		return 0, false
	}
	_, size := s.push(&HoldRun{}, &v, 2)
	return size / s.loop.speed, p.off < steerHeldOff
}

// Loop is the loop held.
func (s *Steer) Loop() *Loop { return s.loop }

// Ride is v dt on along the loop itself, for a run that is on it, and false
// for one that is not. A long trail goes round a loop hundreds of times, and
// reading it off costs a small part of what stepping the flow and nudging it
// does; however many steps dt is, it is one reading.
func (s *Steer) Ride(r *HoldRun, v *[4]float64, dt float64) bool {
	l := s.loop
	if !r.riding || r.loop != l {
		r.riding = false
		return false
	}
	if v[0] != r.at[0] || v[1] != r.at[1] || v[2] != r.at[2] || v[3] != r.at[3] {
		for k := range v { // a run kept in single precision comes back a hair off
			if d := (v[k] - r.at[k]) * l.per[k]; !(d < steerOn && d > -steerOn) {
				r.riding = false
				return false
			}
		}
	}
	p := r.pos + dt/l.step
	if n := float64(len(l.at)); p >= n || p < 0 {
		p -= math.Floor(p/n) * n
	}
	r.pos = p
	// Straight from one place of a fine table to the next, off the loop by less
	// than the trail drawn from it is.
	p *= float64(l.fines)
	i := min(int(p), len(l.fine)-2)
	ab := l.fine[i : i+2 : i+2]
	a, b, f := &ab[0], &ab[1], p-float64(i)
	v[0], v[1], v[2], v[3] = a[0]+f*(b[0]-a[0]), a[1]+f*(b[1]-a[1]), a[2]+f*(b[2]-a[2]), a[3]+f*(b[3]-a[3])
	r.at = *v
	return true
}

// board has a run that push found near enough to its loop to be on it ride it
// from here on.
func (s *Steer) board(r *HoldRun, v *state4, dt float64) bool {
	if r.loop != s.loop || r.off >= steerOn {
		return false
	}
	s.loop.fineOnce.Do(s.loop.fineMake)
	r.riding, r.at = true, *v
	return s.Ride(r, v, dt)
}

// stepAt is v one step of f on by RK4, with the nudge at v all through it, or
// along the loop once it is on it.
func (s *Steer) stepAt(r *HoldRun, f Deriv4, v state4, dt float64) state4 {
	if s.Ride(r, &v, dt) {
		return v
	}
	u, _ := s.push(r, &v, 2)
	if s.board(r, &v, dt) {
		return v
	}
	return RK4x4(func(x, y, z, w float64) (float64, float64, float64, float64) {
		a, b, c, d := f(x, y, z, w)
		return a + u[0], b + u[1], c + u[2], d + u[3]
	}, dt, v)
}

// steerFound is a loop as it was found for one setting of a flow's constants,
// or that there was none.
type steerFound struct {
	mode   string
	number int
	sign   [6]float64
	loop   *Loop
	lost   bool // not found by a search either
	asks   int
	made   *Steer // for hold
	hold   float32
	used   int
}

// steerCache are the loops found lately: a rack's speaker, its scene and
// another rack at other constants ask by turns.
var steerCache struct {
	mu    sync.Mutex
	found []*steerFound
	clock int
}

const steerCacheMost = 96

// steerFieldOf is mode's field in full precision and its hidden state's kind.
func steerFieldOf(mode string) (Deriv4, bool) {
	if s, ok := flowSystems4()[mode]; ok {
		return s.F, true
	}
	s, ok := flowSystems[mode]
	if !ok {
		return nil, false
	}
	f := s.f
	if s.fine != nil {
		f = s.fine
	}
	return func(x, y, z, _ float64) (float64, float64, float64, float64) {
		a, b, c := f(x, y, z)
		return a, b, c, 0
	}, true
}

// steerFor is what holds mode as its HOLD and LOOP are set, or nil where HOLD
// is 0, the flow has no loops or none was found. With now a loop that was lost
// is searched for at once.
func steerFor(mode string, now bool) *Steer {
	k := steerKnobsOf[mode]
	if k == nil || !(k.hold > 0) || HoldLoops(mode) == 0 {
		return nil
	}
	seeds := loopSeeds[mode]
	number := HoldAsked(mode)
	seed := seeds.loops[number-1]
	f, ok := steerFieldOf(mode)
	if !ok {
		return nil
	}
	var sign [6]float64
	p, q := seed.at, seed.at
	for i := range q {
		q[i] += 0.37 * seeds.ext[i]
	}
	sign[0], sign[1], sign[2], _ = f(p[0], p[1], p[2], p[3])
	sign[3], sign[4], sign[5], _ = f(q[0], q[1], q[2], q[3])

	c := &steerCache
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clock++
	var e, last *steerFound
	for _, o := range c.found {
		if o.mode != mode || o.number != number {
			continue
		}
		if o.sign == sign {
			e = o
		} else if o.loop != nil && (last == nil || o.used > last.used) {
			last = o
		}
	}
	if e == nil {
		e = &steerFound{mode: mode, number: number, sign: sign}
		if last != nil {
			e.loop = loopNear(f, seeds, seed, last.loop.at[0], last.loop.Period)
		}
		if e.loop == nil {
			e.loop = loopNear(f, seeds, seed, seed.at, seed.period)
		}
		if len(c.found) >= steerCacheMost {
			oldest := 0
			for i, o := range c.found {
				if o.used < c.found[oldest].used {
					oldest = i
				}
			}
			c.found[oldest] = e
		} else {
			c.found = append(c.found, e)
		}
	}
	e.used = c.clock
	if e.loop == nil && !e.lost {
		e.asks++
		if now || e.asks > steerAsksMost {
			ic := InitCondFor(mode)
			w0 := 0.0
			if s, ok := flowSystems4()[mode]; ok {
				w0 = s.W0
			}
			e.loop = loopSearched(f, seeds, seed, state4{float64(ic[0]), float64(ic[1]), float64(ic[2]), w0})
			e.lost = e.loop == nil
		}
	}
	if e.loop == nil {
		return nil
	}
	if e.made == nil || e.hold != k.hold {
		e.made, e.hold = newSteer(e.loop, holdStrength(float64(k.hold)), seed.stiff), k.hold
	}
	return e.made
}

// FlowSteered4 is FlowFor4 for whoever draws or plays the flow: held on the
// loop its HOLD and LOOP say, and just FlowFor4 while HOLD is 0. A held flow is
// stepped by RK4, whatever the integrator in force: Euler's steps follow a
// different flow, off the loop by more than the nudges are.
func FlowSteered4(mode string, r *HoldRun) (FlowSys4, bool) { return flowSteered4(mode, r, false) }

func flowSteered4(mode string, r *HoldRun, now bool) (FlowSys4, bool) {
	s, ok := FlowFor4(mode)
	if !ok {
		return s, ok
	}
	if h := steerFor(mode, now); h != nil {
		f, _ := steerFieldOf(mode)
		if r == nil {
			r = &HoldRun{}
		}
		s.Steer, s.run, s.F, s.Euler = h, r, f, false
	}
	return s, true
}

// HeldStep is a held flow in space steps of dt on, r its run.
type HeldStep func(r *HoldRun, x, y, z, dt float64, steps int) (float64, float64, float64)

// FlowHeld steps mode held on its loop, for whoever draws it in space, and is
// false for one that is not held (FlowSteered4).
func FlowHeld(mode string) (step HeldStep, ok bool) {
	_, f, ok := FlowFor(mode)
	if !ok {
		return nil, false
	}
	s := steerFor(mode, false)
	if s == nil {
		return nil, false
	}
	if fine := flowSystems[mode].fine; fine != nil {
		f = fine
	}
	return s.heldStep(f), true
}

func (s *Steer) heldStep(f Deriv) HeldStep {
	var u state4
	nudged := func(x, y, z float64) (float64, float64, float64) {
		a, b, c := f(x, y, z)
		return a + u[0], b + u[1], c + u[2]
	}
	return func(r *HoldRun, x, y, z, dt float64, steps int) (float64, float64, float64) {
		v := state4{x, y, z}
		for ; steps > 0; steps-- {
			if s.Ride(r, &v, dt*float64(steps)) {
				break
			}
			if r.waits > 0 {
				r.waits--
				v[0], v[1], v[2] = RK4(f, dt, v[0], v[1], v[2])
				continue
			}
			var size float64
			u, size = s.push(r, &v, 1)
			switch {
			case s.board(r, &v, dt):
			case size == 0:
				if r.loop == nil {
					r.waits = steerWaits
				}
				v[0], v[1], v[2] = RK4(f, dt, v[0], v[1], v[2])
			default:
				r.pos += dt / s.loop.step // about where the step ends, so the next push has one turn to settle
				v[0], v[1], v[2] = RK4(nudged, dt, v[0], v[1], v[2])
			}
		}
		return v[0], v[1], v[2]
	}
}

// HoldAsked is the loop mode is asked to be held on as its knobs stand, or 0
// while it runs free.
func HoldAsked(mode string) int {
	k := steerKnobsOf[mode]
	if k == nil || !(k.hold > 0) || HoldLoops(mode) == 0 {
		return 0
	}
	return min(max(int(k.loop+0.5), 1), HoldLoops(mode))
}

// HoldState is what a flow's HOLD is doing.
type HoldState int

const (
	// HoldOff is HOLD at 0, or a flow that has none.
	HoldOff HoldState = iota
	// HoldRefused is a flow that cannot be held.
	HoldRefused
	// HoldLost is no loop found at the constants as they are: let go.
	HoldLost
	// HoldSeeking is a loop being looked for, or the flow not yet near it.
	HoldSeeking
	// HoldHeld is the flow on its loop.
	HoldHeld
)

// HoldStateAt is what mode's HOLD is doing with a run of it at v, and the size
// of the nudge there as a share of the flow's usual speed.
func HoldStateAt(mode string, v [4]float64) (state HoldState, nudge float64) {
	k := steerKnobsOf[mode]
	switch {
	case k == nil:
		return HoldOff, 0
	case HoldRefusal(mode) != "":
		return HoldRefused, 0
	case !(k.hold > 0):
		return HoldOff, 0
	}
	s := steerFor(mode, false)
	if s == nil {
		if steerLost(mode) {
			return HoldLost, 0
		}
		return HoldSeeking, 0
	}
	nudge, held := s.Nudge(v)
	if held {
		return HoldHeld, nudge
	}
	return HoldSeeking, nudge
}

// steerLost reports whether the last loop asked for of mode was searched for
// and not found.
func steerLost(mode string) bool {
	c := &steerCache
	c.mu.Lock()
	defer c.mu.Unlock()
	var last *steerFound
	for _, e := range c.found {
		if e.mode == mode && (last == nil || e.used > last.used) {
			last = e
		}
	}
	return last != nil && last.lost
}

// HoldTexts are a HOLD's two displays: what it is doing, and how hard the
// nudges push, in percent of the flow's usual speed.
func HoldTexts(mode string, v [4]float64) (state, nudge string) {
	s, n := HoldStateAt(mode, v)
	switch s {
	case HoldRefused:
		return "refused", ""
	case HoldLost:
		return "no loop", ""
	case HoldSeeking:
		return "seeking", holdPercent(n)
	case HoldHeld:
		return "held", holdPercent(n)
	}
	return "free", ""
}

// holdPercent is a share as percent, in the eight characters of a display.
func holdPercent(share float64) string {
	p := share * 100
	if p < 1e-4 {
		return "<0.0001%"
	}
	dec := 2
	for lim := 0.1; dec < 4 && p < lim; lim /= 10 {
		dec++
	}
	return strconv.FormatFloat(p, 'f', dec, 64) + "%"
}
