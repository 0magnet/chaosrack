//go:build js && wasm && !canvasonly

package attractor

// The synthesizer the keyboard plays: one engine, every voice a setting of
// it, and every setting a knob on the Synth bay (synth_js.go). It is built
// out of plain Web Audio nodes, so a key sounds the moment it is pressed —
// nothing is rendered or loaded first.
//
// A note is up to four layers, summed into a lowpass filter, then the note's
// own release gain:
//
//   - STRING, additive partials, which is the piano: overtones not quite
//     harmonic (a stiff string's run sharp, by B·n², most of why a piano does
//     not sound like an organ), each falling away at its own rate, the high
//     ones faster (DAMP), so the tone darkens as it sustains; weighted by
//     where the hammer or quill strikes (STRK), which a string cannot sound
//     at a node; the lowest from two strings a few cents apart (UNI), whose
//     slow beating is a piano's unison.
//   - FM, a sine modulated by another at RATO times its frequency, the depth
//     (INDX) fading over IDEC: the electric piano's bark fading to a pure tone.
//   - WAVE, one oscillator: a generator waveform, the organ's drawbars, or the
//     tuned shift-register noise.
//   - NOISE, a burst of filtered noise at TONE times the note: a hammer, a
//     quill, a tine's click.
//
// AMP shapes every layer alike: an attack, then a fall towards SUS with
// time constant DEC, longer in the bass than the treble as far as KTRK says,
// and REL to let go. The filter opens at BRGT times the note and closes
// towards DARK times it over FDEC — a plucked string brightest at the pluck.

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// keyVoice is one sounding note: what it is made of, and how it ends.
type keyVoice struct {
	g    js.Value   // its output, into the master chain: the release, and glide's re-attack
	srcs []js.Value // every source it started, stopped together
	rel  float64    // how long letting go takes, in seconds
	osc  js.Value   // a plain waveform's oscillator, which the shape knob retypes live
	// released is whether it has been let go, and end when it stops sounding,
	// on the audio clock: what admit steals by.
	released bool
	end      float64
	// start is when it starts on the audio clock, and midi its note.
	start float64
	midi  int
	// cost is how many sources it runs, what keysSourcesMost counts.
	cost int
}

// release lets the note go at audio time t: its output falls away over rel,
// and its sources stop once it has.
func (v *keyVoice) release(t float64, now bool) {
	g := v.g.Get("gain")
	if now {
		g.Call("cancelScheduledValues", t)
		g.Call("setValueAtTime", g.Get("value"), t)
	}
	g.Call("setTargetAtTime", 0, t, v.rel/4)
	v.released, v.end = true, t+v.rel+0.05
	for _, s := range v.srcs {
		s.Call("stop", t+v.rel+0.05)
	}
}

// envelope gives gain param p the amp envelope at time t0: up to peak over
// atk, then towards peak·sus with time constant tau.
func envelope(p js.Value, peak, atk, sus, tau, t0 float64) {
	p.Call("setValueAtTime", 0, t0)
	p.Call("linearRampToValueAtTime", peak, t0+atk)
	p.Call("setTargetAtTime", peak*sus, t0+atk, tau)
}

// startVoice starts one note at audio time t0, as the Synth bay is set.
func (k *keyboard) startVoice(ctx js.Value, midi int, t0 float64) *keyVoice {
	s := &synth
	hz := keysynth.Hz(midi)
	nyq := ctx.Get("sampleRate").Float() / 2
	v := &keyVoice{g: ctx.Call("createGain"), rel: s.Rel, end: math.Inf(1), start: t0, midi: midi}
	v.cost = len(s.Partials(midi, nyq)) + 2 // the partials, FM or a waveform
	k.admit(v, ctx.Get("currentTime").Float())
	v.g.Call("connect", k.master)

	lp := ctx.Call("createBiquadFilter")
	lp.Set("type", "lowpass")
	lp.Get("Q").Set("value", s.Reso)
	lf := lp.Get("frequency")
	from, to := s.Cutoffs(hz, nyq)
	lf.Call("setValueAtTime", from, t0)
	lf.Call("setTargetAtTime", to, t0, s.Fdec)
	lp.Call("connect", v.g)

	tau := s.Tau(midi)
	add := func(o js.Value) { v.srcs = append(v.srcs, o) }

	for _, p := range s.Partials(midi, nyq) {
		add(synthSine(ctx, lp, p.Hz, p.Amp, s.Atk, s.Sus, p.Tau, t0))
	}
	if s.FM > 0 {
		car := ctx.Call("createOscillator")
		car.Get("frequency").Set("value", hz)
		mod := ctx.Call("createOscillator")
		mod.Get("frequency").Set("value", hz*s.Rato)
		idx := ctx.Call("createGain") // deviation, in hertz: index times the modulator
		ig := idx.Get("gain")
		ig.Call("setValueAtTime", s.FMDepth(hz), t0)
		ig.Call("setTargetAtTime", s.FMDepth(hz)*keysynth.FMFloor, t0, s.Idec)
		mod.Call("connect", idx)
		idx.Call("connect", car.Get("frequency"))
		amp := ctx.Call("createGain")
		envelope(amp.Get("gain"), s.FM*0.9, s.Atk, s.Sus, tau, t0)
		car.Call("connect", amp)
		amp.Call("connect", lp)
		car.Call("start", t0)
		mod.Call("start", t0)
		add(car)
		add(mod)
	}
	if s.Wave > 0 {
		var o js.Value
		peak := s.Wave * 0.8
		switch s.Shape {
		case "noise":
			// The shift-register loop, tuned to the key by its playback rate.
			o = ctx.Call("createBufferSource")
			o.Set("buffer", gen.noiseBuffer(ctx))
			o.Set("loop", true)
			o.Get("playbackRate").Set("value", hz*32/ctx.Get("sampleRate").Float())
			peak *= 0.6
		case "organ":
			o = ctx.Call("createOscillator")
			o.Call("setPeriodicWave", k.organDrawbars(ctx))
			o.Get("frequency").Set("value", hz/2) // built on the 16′, an octave under the key
		default:
			o = ctx.Call("createOscillator")
			o.Set("type", s.Shape)
			o.Get("frequency").Set("value", hz)
			v.osc = o
		}
		amp := ctx.Call("createGain")
		envelope(amp.Get("gain"), peak, s.Atk, s.Sus, tau, t0)
		o.Call("connect", amp)
		amp.Call("connect", lp)
		o.Call("start", t0)
		add(o)
	}
	if s.Nse > 0 {
		h := ctx.Call("createBufferSource")
		h.Set("buffer", k.hammerNoise(ctx))
		bp := ctx.Call("createBiquadFilter")
		bp.Set("type", "bandpass")
		bp.Get("frequency").Set("value", math.Min(hz*s.Tone, nyq*0.9))
		bp.Get("Q").Set("value", 0.8)
		hg := ctx.Call("createGain")
		hgg := hg.Get("gain")
		hgg.Call("setValueAtTime", 0, t0)
		hgg.Call("linearRampToValueAtTime", s.Nse*0.5, t0+0.001)
		hgg.Call("setTargetAtTime", 0, t0+0.001, s.Ndec)
		h.Call("connect", bp)
		bp.Call("connect", hg)
		hg.Call("connect", lp)
		h.Call("start", t0)
		h.Call("stop", t0+s.NoiseStop()) // it ends itself
	}
	v.g.Get("gain").Call("setValueAtTime", 1, t0)
	return v
}

// synthSine starts a sine at hz into dst at t0 under the amp envelope, peak
// high, and returns it.
func synthSine(ctx, dst js.Value, hz, peak, atk, sus, tau, t0 float64) js.Value {
	o := ctx.Call("createOscillator")
	o.Get("frequency").Set("value", hz)
	g := ctx.Call("createGain")
	envelope(g.Get("gain"), peak, atk, sus, tau, t0)
	o.Call("connect", g)
	g.Call("connect", dst)
	o.Call("start", t0)
	return o
}

// organDrawbars is the organ's wave, made once: drawbars 16′ 8′ 5⅓′ 4′ and a
// little 2⅔′ — on the 16′, so they are its 1st, 2nd, 3rd, 4th and 6th
// harmonics.
func (k *keyboard) organDrawbars(ctx js.Value) js.Value {
	if !k.organWave.Truthy() {
		re := js.Global().Get("Float32Array").New(7)
		im := js.Global().Get("Float32Array").New(7)
		for h, a := range keysynth.Drawbars {
			im.SetIndex(h, a)
		}
		k.organWave = ctx.Call("createPeriodicWave", re, im)
	}
	return k.organWave
}

// hammerNoise is a buffer of white noise, made once: long enough for the
// slowest NDEC the noise layer allows.
func (k *keyboard) hammerNoise(ctx js.Value) js.Value {
	if k.hammerBuf.Truthy() {
		return k.hammerBuf
	}
	rate := ctx.Get("sampleRate").Int()
	noise := keysynth.HammerNoise(rate)
	buf := ctx.Call("createBuffer", 1, len(noise), rate)
	ch := buf.Call("getChannelData", 0)
	for i, x := range noise {
		ch.SetIndex(i, x)
	}
	k.hammerBuf = buf
	return buf
}

// keysSourcesMost is how many sources the notes sounding at once may run.
// Strain B of the Maple Leaf Rag on the piano preset (12 partials, 3.2 s
// decay) stacked enough tails to starve the audio thread: 108 ms dropouts
// and notes up to 485 ms late. A tail let go is the first to give way.
const keysSourcesMost = 120

// keysSounding is every note sounding or set to, held or not, oldest first.
var keysSounding []*keyVoice

// admit counts v, starting at audio time v.start, among the notes sounding,
// and while keysynth.MaxVoices sound then, or their sources pass
// keysSourcesMost, stops the one keysynth.StealIndex gives up of those, at
// v's start, as the native rack's Keys do. Notes set to start later, as a
// phrase scheduled whole is, do not count before they do.
func (k *keyboard) admit(v *keyVoice, now float64) {
	live := keysSounding[:0]
	for _, o := range keysSounding {
		if o.end > now {
			live = append(live, o)
		}
	}
	clear(keysSounding[len(live):])
	keysSounding = live
	for {
		var then []int // the notes sounding at v's start
		cost := max(v.cost, 1)
		for i, o := range keysSounding {
			if o.start <= v.start && o.end > v.start {
				then = append(then, i)
				cost += max(o.cost, 1)
			}
		}
		if len(then) == 0 || (len(then) < keysynth.MaxVoices && cost <= keysSourcesMost) {
			break
		}
		i := then[keysynth.StealIndex(len(then), func(j int) bool { return keysSounding[then[j]].released })]
		o := keysSounding[i]
		for m, h := range k.voices {
			if h == o {
				delete(k.voices, m)
				if el, ok := k.keyEls[m]; ok {
					el.Get("classList").Call("remove", "held")
				}
			}
		}
		at := max(v.start, now)
		o.steal(at)
		observeVoiceStolen(o.midi, at)
		keysSounding = append(keysSounding[:i], keysSounding[i+1:]...)
	}
	keysSounding = append(keysSounding, v)
}

// steal silences the note in five milliseconds from audio time t, quick
// enough to make room and slow enough not to click.
func (v *keyVoice) steal(t float64) {
	g := v.g.Get("gain")
	g.Call("cancelScheduledValues", t)
	g.Call("setValueAtTime", g.Get("value"), t)
	g.Call("linearRampToValueAtTime", 0, t+0.005)
	for _, s := range v.srcs {
		s.Call("stop", t+0.01)
	}
	v.released, v.end = true, t+0.01
}
