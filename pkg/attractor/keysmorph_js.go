//go:build js && wasm && !canvasonly

package attractor

import (
	"sync"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// MORPH on the page. A note runs both outlines, an oscillator an axis each,
// started together, and how much of each is heard is worked out once for all
// the notes of an instrument, at every sample, so that an LFO moves it without
// steps. The native rack does the same in outline.Sound.

// keysOutlineWay is how one instrument, moved by a synthSway of its own, goes
// between a set's two outlines.
type keysOutlineWay struct {
	seen  [3]js.Value       // the gains that say what outline.PairLoudness.Seen does
	ends  [2][2][3]js.Value // the set's six numbers for each outline, leveled
	wires []swayWire        // to it from what outlives it
}

const (
	keysMorphPoints = 513  // of a curve of MORPH's
	keysLevelPoints = 8193 // of the one that levels, which is steep where little is seen
)

// morphCurve is f over 0 to 1 as a WaveShaper's curve of points, which is 0 to
// the left of the middle, and there f(0).
func morphCurve(points int, f func(x float64) float64) js.Value {
	curve := make([]float32, points)
	for i := range curve {
		curve[i] = float32(f(max(2*float64(i)/float64(points-1)-1, 0)))
	}
	return float32ArrayOf(curve)
}

// morphCurves are the curves of a way: PairShares, the two outlines' own
// shares, and PairGain.
var morphCurves = sync.OnceValue(func() (c struct {
	parts [3]js.Value
	ends  [2]js.Value
	level js.Value
}) {
	for i := range c.parts {
		c.parts[i] = morphCurve(keysMorphPoints, func(x float64) float64 { return outline.PairShares(x)[i] })
	}
	c.ends[0] = morphCurve(3, func(x float64) float64 { return 1 - x })
	c.ends[1] = morphCurve(3, func(x float64) float64 { return x })
	c.level = morphCurve(keysLevelPoints, outline.PairGain)
	return c
})

// way is the set's for the instrument that sway moves.
func (s *keysOutlineSet) way(ctx js.Value, sway *synthSway) *keysOutlineWay {
	if w := s.ways[sway]; w != nil {
		return w
	}
	shaper := func(curve js.Value) js.Value {
		n := ctx.Call("createWaveShaper")
		n.Set("curve", curve)
		return n
	}
	gain := func(x float64) js.Value {
		g := ctx.Call("createGain")
		g.Get("gain").Set("value", x)
		return g
	}
	w, curves, at := &keysOutlineWay{}, morphCurves(), sway.morphOut(ctx)
	level, seen := shaper(curves.level), s.pair.Seen(s.turn)
	for i := range w.seen {
		part := shaper(curves.parts[i])
		w.wires = append(w.wires, swayWire{at, part})
		w.seen[i] = gain(seen[i])
		part.Call("connect", w.seen[i])
		w.seen[i].Call("connect", level)
	}
	for end := range w.ends {
		share, leveled := shaper(curves.ends[end]), gain(0)
		w.wires = append(w.wires, swayWire{at, share})
		share.Call("connect", leveled)
		level.Call("connect", leveled.Get("gain"))
		for side := range s.mix {
			for axis, turned := range s.mix[side] {
				g := gain(0)
				w.wires = append(w.wires, swayWire{turned, g})
				leveled.Call("connect", g.Get("gain"))
				w.ends[end][side][axis] = g
			}
		}
	}
	swayConnect(w.wires)
	if s.ways == nil {
		s.ways = map[*synthSway]*keysOutlineWay{}
	}
	s.ways[sway] = w
	return w
}

// waysLeave lets go of the ways, once nothing is heard through them.
func (s *keysOutlineSet) waysLeave() {
	for _, w := range s.ways {
		for _, r := range w.wires {
			r.from.Call("disconnect", r.param)
		}
	}
	clear(s.ways)
}

// morphing reports whether MORPH or what moves it is used by the Keys or a
// layer of the Looper's, or a note sounds that already has two outlines: it
// keeps both rather than change over.
func (o *keysOutline) morphing() bool {
	if synth.Morphs() {
		return true
	}
	for i := range loops.layers {
		if loops.layers[i].sound.Morphs() {
			return true
		}
	}
	if _, to := o.source.Ends(); to == nil || !o.ctx.Truthy() {
		return false
	}
	now := o.ctx.Get("currentTime").Float()
	for _, n := range o.notes {
		if n.voice.end > now {
			return true
		}
	}
	return false
}

// swayMorph is where MORPH and what moves it have an instrument's outline.
type swayMorph struct {
	knob, sum js.Value
	out       js.Value // held between 0 and 1
	moved     [swayPress + 1]bool
}

// morphOut is that as a signal.
func (l *synthSway) morphOut(ctx js.Value) js.Value {
	m := &l.morph
	if !m.out.Truthy() {
		m.knob, m.sum, m.out = ctx.Call("createConstantSource"), ctx.Call("createGain"), ctx.Call("createWaveShaper")
		m.out.Set("curve", morphCurve(3, func(x float64) float64 { return x }))
		m.knob.Call("connect", m.sum)
		m.sum.Call("connect", m.out)
		m.knob.Call("start")
	}
	l.morphUpdate()
	return m.out
}

// morphUpdate has it follow the knobs, once a note has used it.
func (l *synthSway) morphUpdate() {
	m := &l.morph
	if !m.out.Truthy() {
		return
	}
	gainGlide(m.knob, "offset", l.params().Morph, keysynth.LevelGlideSeconds)
	for i := range l.lanes {
		if !m.moved[i] && l.route(i).Moves(keysynth.LFODestMorph) {
			m.moved[i] = true
			l.depth(m.sum.Get("context"), i, keysynth.LFODestMorph).Call("connect", m.sum)
		}
	}
}
