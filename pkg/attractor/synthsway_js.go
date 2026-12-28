//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// synthSway is what moves an instrument's notes while they sound: the Synth
// bay's LFO, one oscillator for every note, and Wander's three voltages
// (wander_js.go). A note is routed to them as it starts, so nothing of them
// runs under a note that they do not move.
type synthSway struct {
	sound *keysynth.Params // whose routes they are, the Synth bay's when nil
	osc   js.Value         // the LFO at a rate of its own, heard through free
	free  js.Value
	now   swayOsc             // what plays in its place while it follows the clock
	lanes [1 + 3 + 1]swayLane // the LFO's, the voltages', and a held key's pressure
	// vibrato is how much of the LFO the pressure lets onto the pitch.
	vibrato js.Value
	morph   swayMorph
	// shapes are the curves that move the partials one by one, for the strike
	// position they were made for.
	shapes *swayShapes
}

// swayLane is one signal between -1 and 1 and what it goes through.
type swayLane struct {
	in js.Value
	// depths are the gains by destination, and rest the constant that has
	// the level swing under full rather than about it.
	depths map[string]js.Value
	rest   js.Value
	// inhm are the gains onto each partial's pitch, by its number.
	inhm map[int]js.Value
}

type swayShapes struct {
	body  string
	strk  float64
	nodes map[swayShape]js.Value
	feeds []swayWire
	users int
}

type swayShape struct {
	lane, n int
	dest    string
}

var lfo synthSway

// swayWire is a node and the param, or the node, it is connected to.
type swayWire struct{ from, param js.Value }

func swayConnect(routes []swayWire) []swayWire {
	for _, r := range routes {
		r.from.Call("connect", r.param)
	}
	return routes
}

func (l *synthSway) params() *keysynth.Params {
	if l.sound != nil {
		return l.sound
	}
	return &synth
}

// route is lane i's.
func (l *synthSway) route(i int) keysynth.SwayRoute {
	if i == 0 {
		return l.params().LFO.Route()
	}
	if i == swayPress {
		if l.sound != nil {
			return keysynth.SwayRoute{} // a loop's notes are not in the hand
		}
		return l.params().Expression.Press
	}
	return l.params().Sway[i-1]
}

// swayPress is the lane of the pressure.
const swayPress = 4

// moves reports whether any lane moves dest.
func (l *synthSway) moves(dest string) bool {
	for i := range l.lanes {
		if l.route(i).Moves(dest) {
			return true
		}
	}
	return dest == keysynth.LFODestPitch && l.route(swayPress).Moves(keysynth.PressVibrato)
}

// lane is lane i, its signal made on ctx.
func (l *synthSway) lane(ctx js.Value, i int) *swayLane {
	n := &l.lanes[i]
	if n.in.Truthy() {
		return n
	}
	if i == 0 {
		l.osc = ctx.Call("createOscillator")
		l.oscUpdate()
		l.osc.Call("start")
		l.free, n.in = ctx.Call("createGain"), ctx.Call("createGain")
		l.osc.Call("connect", l.free)
		l.free.Call("connect", n.in)
	} else if i == swayPress {
		n.in = hand.pressOut(ctx)
	} else {
		n.in = wandering.out(ctx, i-1)
	}
	n.depths, n.inhm = map[string]js.Value{}, map[int]js.Value{}
	return n
}

// depth is lane i's gain to dest.
func (l *synthSway) depth(ctx js.Value, i int, dest string) js.Value {
	n := l.lane(ctx, i)
	g, ok := n.depths[dest]
	if !ok {
		g = ctx.Call("createGain")
		n.in.Call("connect", g)
		n.depths[dest] = g
		gainSet(g, swayDepth(i, l.route(i), dest))
	}
	return g
}

// swayDepth is what lane i's gain to dest is set to under route r: a change of cents
// or of a factor for a signal of 1, or for the curves the signal itself.
func swayDepth(i int, r keysynth.SwayRoute, dest string) float64 {
	switch {
	case !r.Moves(dest):
		return 0
	case dest == keysynth.LFODestLevel && i != swayPress:
		return r.Depth / 2
	case dest == keysynth.LFODestLevel, dest == keysynth.LFODestIndex, dest == keysynth.LFODestStrike, dest == keysynth.LFODestTilt:
		return r.Depth
	case dest == keysynth.LFODestInhm:
		return r.PartialCents(2, 1) / 3
	case dest == keysynth.LFODestMorph:
		return r.MorphReach(i == swayPress)
	}
	return r.Cents(1)
}

func (l *synthSway) oscUpdate() {
	p := l.params().LFO
	l.osc.Set("type", p.Shape)
	l.osc.Get("frequency").Set("value", p.Rate)
}

// update gives the nodes the knobs' values: a note sounding follows them.
func (l *synthSway) update() {
	if l.osc.Truthy() {
		l.oscUpdate()
	}
	l.morphUpdate()
	for i := range l.lanes {
		n, r := &l.lanes[i], l.route(i)
		for dest, g := range n.depths {
			gainSet(g, swayDepth(i, r, dest))
		}
		if n.rest.Truthy() {
			gainGlide(n.rest, "offset", swayRest(r), keysynth.LevelGlideSeconds)
		}
	}
}

// swayRest is what a level under route r rests at, under full.
func swayRest(r keysynth.SwayRoute) float64 {
	if !r.Moves(keysynth.LFODestLevel) {
		return 0
	}
	return -math.Abs(r.Depth) / 2
}

// cents has every lane that moves dest move the detune param.
func (l *synthSway) cents(ctx js.Value, dest string, param js.Value) (out []swayWire) {
	for i := range l.lanes {
		if l.route(i).Moves(dest) {
			out = append(out, swayWire{l.depth(ctx, i, dest), param})
		}
	}
	if dest == keysynth.LFODestPitch && l.route(swayPress).Moves(keysynth.PressVibrato) {
		if !l.vibrato.Truthy() {
			l.vibrato = ctx.Call("createGain")
			l.vibrato.Get("gain").Set("value", 0)
			l.lane(ctx, 0).in.Call("connect", l.vibrato)
			l.depth(ctx, swayPress, keysynth.PressVibrato).Call("connect", l.vibrato.Get("gain"))
		}
		out = append(out, swayWire{l.vibrato, param})
	}
	return swayConnect(out)
}

// factor is node through a gain for each lane that moves dest, a level or the
// FM's index.
func (l *synthSway) factor(ctx js.Value, dest string, node js.Value) (js.Value, []swayWire) {
	var out []swayWire
	for i := range l.lanes {
		if !l.route(i).Moves(dest) {
			continue
		}
		g := ctx.Call("createGain")
		node.Call("connect", g)
		out = append(out, swayWire{l.depth(ctx, i, dest), g.Get("gain")})
		if dest == keysynth.LFODestLevel && i != swayPress {
			n := &l.lanes[i]
			if !n.rest.Truthy() {
				n.rest = ctx.Call("createConstantSource")
				gainGlide(n.rest, "offset", swayRest(l.route(i)), keysynth.LevelGlideSeconds)
				n.rest.Call("start")
			}
			out = append(out, swayWire{n.rest, g.Get("gain")})
		}
		node = g
	}
	return node, swayConnect(out)
}

// partial has every lane that moves the partials move partial n of v, whose
// oscillator is osc, and answers its level through what they need.
func (l *synthSway) partial(ctx js.Value, v *keyVoice, n int, osc, level js.Value) js.Value {
	var out []swayWire
	for i := range l.lanes {
		r := l.route(i)
		switch {
		case r.Moves(keysynth.LFODestInhm):
			if n < 2 {
				continue // the fundamental stays
			}
			from := l.depth(ctx, i, r.Dest)
			g, ok := l.lanes[i].inhm[n]
			if !ok {
				g = ctx.Call("createGain")
				g.Get("gain").Set("value", n*n-1)
				from.Call("connect", g)
				l.lanes[i].inhm[n] = g
			}
			out = append(out, swayWire{g, osc.Get("detune")})
		case r.Moves(keysynth.LFODestStrike), r.Moves(keysynth.LFODestTilt):
			g := ctx.Call("createGain")
			level.Call("connect", g)
			out = append(out, swayWire{l.shape(ctx, v, swayShape{i, n, r.Dest}), g.Get("gain")})
			level = g
		}
	}
	v.mods = append(v.mods, swayConnect(out)...)
	return level
}

// swayCurvePoints is how finely a curve is drawn, odd to have the middle, no
// voltage, exactly.
const swayCurvePoints = 513

// shape is the curve from a signal to what it adds to a partial's level of 1.
func (l *synthSway) shape(ctx js.Value, v *keyVoice, key swayShape) js.Value {
	if p := l.params(); l.shapes == nil || l.shapes.strk != p.Strk || l.shapes.body != p.Body {
		was := l.shapes
		l.shapes = &swayShapes{body: p.Body, strk: p.Strk, nodes: map[swayShape]js.Value{}}
		was.leave(0)
	}
	s := l.shapes
	if v.shapes == nil {
		v.shapes = s
		s.users++
	}
	w, ok := s.nodes[key]
	if !ok {
		curve := make([]float32, swayCurvePoints)
		for i := range curve {
			by := 2*float64(i)/(swayCurvePoints-1) - 1
			curve[i] = float32(keysynth.PartialFactor(s.body, key.dest, key.n, s.strk, by) - 1)
		}
		w = ctx.Call("createWaveShaper")
		w.Set("curve", float32ArrayOf(curve))
		s.nodes[key] = w
		s.feeds = append(s.feeds, swayConnect([]swayWire{{l.depth(ctx, key.lane, key.dest), w}})...)
	}
	return w
}

// leave is n notes done with the curves, which are taken off their signals
// once no note uses them. They are made again if one does.
func (s *swayShapes) leave(n int) {
	if s == nil {
		return
	}
	s.users -= n
	if s.users > 0 {
		return
	}
	for _, r := range s.feeds {
		r.from.Call("disconnect", r.param)
	}
	s.feeds = nil
	clear(s.nodes)
}

// swayLeave takes a note that has stopped off what moves it, which would keep
// its nodes alive.
func (v *keyVoice) swayLeave() {
	for _, r := range v.mods {
		r.from.Call("disconnect", r.param)
	}
	v.mods = nil
	if v.shapes != nil {
		v.shapes.leave(1)
		v.shapes = nil
	}
}
