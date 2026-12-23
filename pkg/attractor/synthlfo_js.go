//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// synthLFO is the Synth bay's LFO: one oscillator for every note, the Keys'
// and the Matrix's, and a gain for each thing it moves, made for the first
// note it moves. A note is routed to it as it starts, so nothing of it runs
// under a note while its depth is 0.
type synthLFO struct {
	sound *keysynth.Params // whose LFO it is, the Synth bay's when nil
	osc   js.Value
	// depths are the gains by destination, and rest the constant that has
	// the level swing under full rather than about it.
	depths map[string]js.Value
	rest   js.Value
}

var lfo synthLFO

// lfoRoute is a gain of the LFO's and the param it moves.
type lfoRoute struct{ from, param js.Value }

// ensure makes the LFO's nodes on ctx.
func (l *synthLFO) ensure(ctx js.Value) {
	if l.osc.Truthy() {
		return
	}
	l.osc = ctx.Call("createOscillator")
	l.rest = ctx.Call("createConstantSource")
	l.depths = map[string]js.Value{}
	for _, d := range keysynth.LFODests {
		g := ctx.Call("createGain")
		l.osc.Call("connect", g)
		l.depths[d] = g
	}
	l.update()
	l.osc.Call("start")
	l.rest.Call("start")
}

// update gives the nodes the knobs' values: a note sounding follows them.
func (l *synthLFO) update() {
	if !l.osc.Truthy() {
		return
	}
	p := synth.LFO
	if l.sound != nil {
		p = l.sound.LFO
	}

	l.osc.Set("type", p.Shape)
	l.osc.Get("frequency").Set("value", p.Rate)
	for _, d := range keysynth.LFODests {
		depth := 0.0
		switch {
		case !p.Moves(d):
		case d == keysynth.LFODestLevel:
			depth = p.Depth / 2
		default:
			depth = p.Cents(1)
		}
		l.depths[d].Get("gain").Set("value", depth)
	}
	rest := 0.0
	if p.Moves(keysynth.LFODestLevel) {
		rest = -p.Depth / 2
	}
	l.rest.Get("offset").Set("value", rest)
}

// route has the LFO move param as destination dest.
func (l *synthLFO) route(ctx js.Value, dest string, param js.Value) []lfoRoute {
	l.ensure(ctx)
	out := []lfoRoute{{l.depths[dest], param}}
	if dest == keysynth.LFODestLevel {
		out = append(out, lfoRoute{l.rest, param})
	}
	for _, r := range out {
		r.from.Call("connect", r.param)
	}
	return out
}

// lfoLeave takes a note that has stopped off the LFO, which would keep its
// nodes alive.
func (v *keyVoice) lfoLeave() {
	for _, r := range v.mods {
		r.from.Call("disconnect", r.param)
	}
	v.mods = nil
}
