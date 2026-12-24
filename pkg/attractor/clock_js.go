//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"slices"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/rhythm"
)

// The rack's one clock is the Matrix's. CLOCK keeps it going while the Matrix
// plays nothing, and the LFO and the echo follow it by their NOTE, at the foot
// of the Looper with DUCK.

// clockCells are the cells beside the layers' levels.
func clockCells() []any {
	return []any{
		synthSelect{id: "tm-clock", label: "clock", def: "0", key: "mck", help: doc("tm-clock"),
			opts:  []synthOpt{{"0", "off", doc("tm-clock=0")}, {"1", "on", doc("tm-clock=1")}},
			apply: func(v string) { tm.clock = v == "1" }},
		synthSelect{id: "syn-lfon", label: "lfo", def: keysynth.ClockFree, key: "yln", help: doc("syn-lfon"), opts: clockNoteOpts(keysynth.LFONotes),
			apply: func(v string) { synth.LFO.Note = keysynth.ClockNoteOf(v) }},
		synthSelect{id: "syn-enot", label: "echo", def: keysynth.ClockFree, key: "yen", help: doc("syn-enot"), opts: clockNoteOpts(keysynth.EchoNotes),
			apply: func(v string) { synth.Room.Note = keysynth.ClockNoteOf(v); synthRoomsUpdate(0) }},
		duckKnob(rhythm.DuckID, "duck", "mdk", -1, 0, true, func(v float64) { duck.Amount = v; duck.update() }),
		duckKnob(rhythm.DuckReleaseID, "rel", "mdr", 0.05, rhythm.DuckDefault.Release, false, func(v float64) { duck.Release = v }),
		synthSelect{id: rhythm.DuckFromID, label: "from", def: rhythm.DuckDefault.From, key: "mdf", help: doc(rhythm.DuckFromID),
			opts: synthOptsOf(rhythm.DuckFromID, rhythm.DuckFroms), apply: func(v string) { duck.From = v }},
	}
}

// clockNoteOpts are a NOTE's positions, which mean the same for both.
func clockNoteOpts(notes []string) []synthOpt { return synthOptsOf("clock-note", notes) }

// clockNow is where the Matrix's clock is at audio time now.
func (to *tonematrix) clockNow(now float64) keysynth.Clock {
	_, running := to.beat(now)
	return keysynth.Clock{BPM: to.bpm(), PerBar: to.beatsPerBar(), Running: running,
		Beats: (float64(to.columns) + (now-to.next)/to.stepDur()) / tmPerBeat}
}

// clockCtx is the audio the clock runs on: the Matrix's, or with CLOCK on
// whatever sounds.
func (to *tonematrix) clockCtx() js.Value {
	switch {
	case to.ctx.Truthy() || !to.clock:
		return to.ctx
	case keys.ctx.Truthy():
		return keys.ctx
	}
	return loops.ctx
}

// clockFollowed is the tempo the rooms were last set at.
var clockFollowed float64

// clockFollow has what follows the clock be where it is, every frame.
func clockFollow() {
	bpm := tm.bpm()
	if bpm != clockFollowed {
		clockFollowed = bpm
		synthRoomsUpdate(0)
		for i := range loops.layers {
			loops.layers[i].room.update()
		}
	}
	lfo.follow()
	for i := range loops.layers {
		loops.layers[i].sway.follow()
	}
}

// swayOsc is the LFO's source and how it goes: at hz from the time it would
// have begun its wave.
type swayOsc struct {
	src, out js.Value
	hz, from float64
	shape    string
	busy     float64 // the audio time until which it is being gone over to
}

// swayOscFade is how long one source takes to give way to the next.
const swayOscFade = 0.03

// phase is where in its wave it is at audio time t.
func (o *swayOsc) phase(t float64) float64 {
	x := (t - o.from) * o.hz
	return x - math.Floor(x)
}

// follow has the LFO in step with the clock while its NOTE says so. An
// oscillator cannot be moved along its wave, so another takes its place.
func (l *synthSway) follow() {
	o := &l.now
	if !l.osc.Truthy() {
		return
	}
	p := l.params().LFO
	if !p.Follows() {
		if o.src.Truthy() {
			l.oscSwap(js.Undefined(), 0)
			*o = swayOsc{}
		}
		return
	}
	ctx := l.osc.Get("context")
	t := ctx.Get("currentTime").Float()
	c := tm.clockNow(t)
	hz := p.Hertz(c)
	ph := 0.0
	if o.src.Truthy() {
		if ph = o.phase(t); hz == o.hz && p.Shape == o.shape && math.Abs(p.Late(c, ph)) < 0.004 || t < o.busy {
			return
		}
	}
	ph += p.Late(c, ph)
	wave := make([]float32, swayWavePoints)
	for i := range wave {
		wave[i] = float32(p.Wave((float64(i) + 0.5) / swayWavePoints))
	}
	rate := ctx.Get("sampleRate").Float()
	buf := ctx.Call("createBuffer", 1, swayWavePoints, rate)
	buf.Call("copyToChannel", float32ArrayOf(wave), 0)
	src := ctx.Call("createBufferSource")
	src.Set("buffer", buf)
	src.Set("loop", true)
	src.Get("playbackRate").Set("value", hz*swayWavePoints/rate)
	at := t + synthEchoLead
	ph += synthEchoLead * hz
	ph -= math.Floor(ph)
	src.Call("start", at, ph*swayWavePoints/rate)
	l.oscSwap(src, at)
	o.hz, o.from, o.shape, o.busy = hz, at-ph/hz, p.Shape, at+2*swayOscFade
}

// swayWavePoints is how finely a followed LFO's wave is drawn.
const swayWavePoints = 4096

// oscSwap goes over from the source playing to src, or back to the free
// oscillator, at audio time at.
func (l *synthSway) oscSwap(src js.Value, at float64) {
	o := &l.now
	ctx := l.osc.Get("context")
	at = max(at, ctx.Get("currentTime").Float()+synthEchoLead)
	fade := func(out js.Value, from, to float64) {
		g := out.Get("gain")
		g.Call("setValueAtTime", from, at)
		g.Call("linearRampToValueAtTime", to, at+swayOscFade)
	}
	if o.src.Truthy() {
		fade(o.out, 1, 0)
		o.src.Call("stop", at+swayOscFade)
	} else {
		fade(l.free, 1, 0)
	}
	if !src.Truthy() {
		fade(l.free, 0, 1)
		return
	}
	o.src, o.out = src, ctx.Call("createGain")
	o.out.Get("gain").Set("value", 0)
	src.Call("connect", o.out)
	o.out.Call("connect", l.lanes[0].in)
	fade(o.out, 0, 1)
}

// ── DUCK ─────────────────────────────────────────────────────────────────

// duckKnob is one of DUCK's knobs.
func duckKnob(id, label, key string, least, def float64, signed bool, apply func(float64)) synthKnob {
	return synthKnob{id: id, label: label, min: least, max: 1, step: 0.01, def: def, key: key, help: doc(id), signed: signed, then: apply}
}

// ducking is DUCK on the page: every source but the drums reaches the
// speakers through rest, whose gain the envelope moves.
type ducking struct {
	rhythm.Duck
	rest       js.Value
	env, depth js.Value // the envelope, 0 to 1, and how far it is felt

	hits []duckHit // the last one, and those planned
}

var duck = ducking{Duck: rhythm.DuckDefault}

// update sets how far the hits are felt.
func (d *ducking) update() {
	if !d.rest.Truthy() {
		return
	}
	if d.Amount != 0 && !d.env.Truthy() {
		ctx := d.rest.Get("context")
		d.env, d.depth = ctx.Call("createConstantSource"), ctx.Call("createGain")
		d.env.Get("offset").Set("value", 0)
		d.env.Call("connect", d.depth)
		d.depth.Get("gain").Set("value", 0)
		d.depth.Get("gain").Set(gainGlideMark, 0)
		d.depth.Call("connect", d.rest.Get("gain"))
		d.env.Call("start")
	}
	if d.env.Truthy() {
		gainSet(d.depth, -d.Amount)
		gainSet(d.rest, rhythm.DuckGain(d.Amount, 0))
	}
}

// hit is drum voice v struck at audio time t, which may be before one planned
// already.
func (d *ducking) hit(v int, t float64) {
	if d.Amount == 0 || !d.env.Truthy() || !d.Hears(v) {
		return
	}
	i := len(d.hits)
	for i > 0 && d.hits[i-1].at > t {
		i--
	}
	later := slices.Clone(d.hits[i:])
	d.hits = d.hits[max(i-1, 0):i]
	d.plan(t)
	for _, h := range later {
		d.plan(h.at)
	}
}

// duckHit is a hit, and where the envelope was as it came.
type duckHit struct{ at, e float64 }

// plan adds the next hit, at audio time t.
func (d *ducking) plan(t float64) {
	e := 0.0
	if n := len(d.hits); n > 0 {
		last := d.hits[n-1]
		if s := t - last.at; s < rhythm.DuckAttack {
			e = last.e + (1-last.e)*s/rhythm.DuckAttack
		} else {
			e = math.Exp((rhythm.DuckAttack - s) / d.Tau())
		}
	}
	p := d.env.Get("offset")
	p.Call("cancelScheduledValues", t)
	p.Call("setValueAtTime", e, t)
	p.Call("linearRampToValueAtTime", 1, t+rhythm.DuckAttack)
	p.Call("setTargetAtTime", 0, t+rhythm.DuckAttack, d.Tau())
	d.hits = append(d.hits, duckHit{t, e})
}

// playing reports whether the Matrix plays, and ticking whether its clock goes.
func (to *tonematrix) playing() bool { return to.run && to.ctx.Truthy() }
func (to *tonematrix) ticking() bool { return to.playing() || to.clock && to.clockCtx().Truthy() }

// join makes the way to the speakers' two inputs spk that DUCK is on, and
// answers what goes in it.
func (d *ducking) join(ctx, spk js.Value) js.Value {
	in, sides := ctx.Call("createChannelMerger", 2), ctx.Call("createChannelSplitter", 2)
	d.rest = ctx.Call("createGain")
	gainSet(d.rest, 1)
	in.Call("connect", d.rest)
	d.rest.Call("connect", sides)
	for side := range 2 {
		sides.Call("connect", spk, side, side)
	}
	return in
}
