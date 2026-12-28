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
//   - WAVE, two oscillators of one shape, the second DET2 cents from the
//     first: a generator waveform, the organ's drawbars, or the tuned
//     shift-register noise.
//   - NOISE, a burst of filtered noise at TONE times the note: a hammer, a
//     quill, a tine's click.
//
// AMP shapes every layer alike: an attack, then a fall towards SUS with
// time constant DEC, longer in the bass than the treble as far as KTRK says,
// and REL to let go. The filter opens at BRGT times the note and closes
// towards DARK times it over FDEC — a plucked string brightest at the pluck.

import (
	"math"
	"slices"
	"sync"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// keyVoice is one sounding note: what it is made of, and how it ends.
type keyVoice struct {
	g    js.Value   // its output, into the master chain: the release, and glide's re-attack
	srcs []js.Value // every source it started, stopped together
	rel  float64    // how long letting go takes, in seconds
	oscs []js.Value // the plain waveforms' oscillators, which the shape knob retypes live
	mods []swayWire // what moves it, let go of when it ends
	// released is whether it has been let go, and end when it stops sounding,
	// on the audio clock: what admit steals by.
	released bool
	end      float64
	// watched is the source whose end is the note's (endWatch).
	watched js.Value
	// start is when its oscillators start on the audio clock, and midi its
	// note.
	start float64
	midi  int
	// cost is how many sources it runs, what sourcesMost counts.
	cost int
	// What a strike again needs (restrike): every envelope it runs with the
	// param it drives, its attack, its filter, and its output's level and
	// when it was let go.
	layers []keyLayer
	atk    float64
	lp     js.Value
	level  float64
	relAt  float64
	// out is what it plays, and dealt its gain to each of SPREAD's buses,
	// made when it is first dealt (mixspread_js.go).
	out   js.Value
	dealt [keysynth.SpreadChannels]js.Value

	// tuning is its course through the Synth bay's tuning.
	tuning keysynth.TuningCourse

	// sway is what moves it, and shapes the curves of its that it uses.
	sway   *synthSway
	shapes *swayShapes
	// fanMoves is its places in the fan, the latest it is at and those to
	// come, and fanPlace the gain that has its panner there (keysstereo_js.go).
	fanMoves []keyFanMove
	fanPlace js.Value
	// sided is whether it has a left and a right of its own (keysoutline_js.go).
	sided bool
	// slide is its way from the note before it, in cents, bend the hand's, and
	// open how far its strike opens the filter (keysexpression_js.go).
	slide, bend js.Value
	open        float64
}

// keyLayer is one param a note runs an envelope on: a layer's gain, the FM
// index or the filter's cutoff.
type keyLayer struct {
	p   js.Value
	env keysynth.Envelope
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
	v.released, v.end, v.relAt = true, t+v.rel+0.05, t
	for _, s := range v.srcs {
		s.Call("stop", t+v.rel+0.05)
	}
}

// envelopeSchedule gives param p envelope e from e.At on, dropping what was
// scheduled from then.
func envelopeSchedule(p js.Value, e keysynth.Envelope) {
	p.Call("cancelScheduledValues", e.At)
	p.Call("setValueAtTime", e.From, e.At)
	if e.Atk > 0 {
		p.Call("linearRampToValueAtTime", e.Peak, e.At+e.Atk)
	} else if e.Peak != e.From {
		p.Call("setValueAtTime", e.Peak, e.At)
	}
	p.Call("setTargetAtTime", e.Peak*e.Sus, e.At+e.Atk, e.Tau)
}

// layer runs envelope e on param p, and keeps it for a strike again.
func (v *keyVoice) layer(p js.Value, e keysynth.Envelope) {
	envelopeSchedule(p, e)
	v.layers = append(v.layers, keyLayer{p, e})
}

// keysRestrikeHold is how far off a note struck again puts its sources'
// stop, which only the next release brings back: Web Audio has no way to
// take a stop back, and the last one given is the one that counts.
const keysRestrikeHold = 1e6

// voicePool is the notes of one instrument that plays the Synth bay: the
// Keys have one and the Matrix's synth pads another, so neither takes a
// voice from the other.
type voicePool struct {
	master js.Value // where its notes go: the instrument's level
	// sound is what its notes are set to and sway what moves them, the Synth bay's
	// own when nil.
	sound *keysynth.Params
	sway  *synthSway
	// sourcesMost is the pool's keysSourcesMost, and partialsMost how many
	// of the string's partials a note may have, 0 for all of them.
	sourcesMost, partialsMost int
	glide                     keysynth.GlideNote
	// notes is every note sounding or set to, held or not, oldest first,
	// and taken those that gave way since the owner last looked.
	notes []*keyVoice
	taken []voiceTaken
	// stopping is the notes that gave way and may still sound a moment.
	stopping []*keyVoice
}

// params is what the pool's notes are set to.
func (k *voicePool) params() *keysynth.Params {
	if k.sound != nil {
		return k.sound
	}
	return &synth
}

// swayOf is what moves the pool's notes.
func (k *voicePool) swayOf() *synthSway {
	if k.sway != nil {
		return k.sway
	}
	return &lfo
}

// strike sounds midi at audio time t0 at level, as the Synth bay's RSTK

// says when the key's last note still sounds (keysynth.RestrikeMode), and
// answers the voice that sounds it. The tuning's ratios are measured from
// the note chord, for this note and all those held then.
func (k *voicePool) strike(ctx js.Value, midi int, t0, level float64, chord int) *keyVoice {
	v := k.strikeUntuned(ctx, midi, t0, level)
	now, at := ctx.Get("currentTime").Float(), max(t0, v.start)
	for _, o := range k.notes {
		if o == v || o.heldAt(at) {
			o.tune(o.tuning.ChordSet(k.params().Tuning, chord, at, now))
		}
	}
	return v
}

// strikeUntuned is strike but for the tuning.
func (k *voicePool) strikeUntuned(ctx js.Value, midi int, t0, level float64) *keyVoice {
	now := ctx.Get("currentTime").Float()
	old := k.ringing(midi, t0, now)
	if old == nil {
		return k.startVoice(ctx, midi, t0, level)
	}
	mode := k.params().RestrikeMode()
	if old.sided && k.params().Shape != keysynth.ShapeOutline {
		mode = keysynth.RestrikeCut // its outline may be gone, and it silent
	}
	switch mode {
	case keysynth.RestrikePiano:
		k.restrike(ctx, old, t0, level)
		return old
	case keysynth.RestrikeStack:
		hz := keysynth.Hz(midi) * keysynth.CentsRatio(old.tuning.Cents(t0))
		t0 = keysynth.RestrikeStackStart(old.start, hz, k.params().Phas, t0)
	case keysynth.RestrikeCut:
		old.steal(max(t0, now))
	}
	return k.startVoice(ctx, midi, t0, level)
}

// ringing is the latest note of midi that has started by t and sounds
// long enough after it to be struck again, or nil.
func (k *voicePool) ringing(midi int, t, now float64) *keyVoice {
	for i := len(k.notes) - 1; i >= 0; i-- {
		o := k.notes[i]
		if o.midi == midi && o.start <= t && keysynth.RestrikeReusable(o.end, t, now) {
			return o
		}
	}
	return nil
}

// restrike strikes v again at audio time t0 at level, as a piano strikes the
// string already sounding: every envelope rises again from where it is, the
// filter opens, the FM index comes back, a fresh hammer, and the
// oscillators run on, so there is no second copy of the note to beat with.
func (k *voicePool) restrike(ctx js.Value, v *keyVoice, t0, level float64) {
	open := k.params().Expression.TouchBright(level)
	v.layers[0].env.Peak *= open / v.open // the filter
	v.open = open
	for i := range v.layers {
		l := &v.layers[i]
		l.env = l.env.Restrike(t0, v.atk)
		envelopeSchedule(l.p, l.env)
	}
	g := v.g.Get("gain")
	g.Call("cancelScheduledValues", t0)
	g.Call("setValueAtTime", keysynth.ReleaseValue(v.level, v.relAt, v.rel/4, t0), t0)
	g.Call("linearRampToValueAtTime", level, t0+v.atk)
	v.level, v.relAt = level, math.Inf(1)
	v.released, v.end = false, math.Inf(1)
	for _, s := range v.srcs {
		s.Call("stop", t0+keysRestrikeHold)
	}
	k.hammerStrike(ctx, v, t0)
	// The newest note again, the last a steal takes.
	for i, o := range k.notes {
		if o == v {
			k.notes = append(append(k.notes[:i:i], k.notes[i+1:]...), v)
			break
		}
	}
}

// startVoice starts one note at audio time t0 at level, as the Synth bay is
// set.
func (k *voicePool) startVoice(ctx js.Value, midi int, t0, level float64) *keyVoice {
	s := k.params()
	if s.Shape == keysynth.ShapeOutline {
		t0 = keysLines.strikeAt(ctx, t0)
	}
	hz := keysynth.Hz(midi)
	nyq := ctx.Get("sampleRate").Float() / 2
	v := &keyVoice{g: ctx.Call("createGain"), rel: s.Rel, end: math.Inf(1), start: t0, midi: midi,
		atk: max(s.Atk, 0.002), level: level, relAt: math.Inf(1), tuning: keysynth.TuningCourseOf(midi, t0)}
	sway := k.swayOf()
	v.sway = sway
	parts := s.Partials(midi, nyq)
	if k.partialsMost > 0 && len(parts) > k.partialsMost {
		parts = parts[:k.partialsMost]
	}
	v.cost = len(parts) + 2 // the partials, FM or a waveform
	if s.Wav2 > 0 {
		v.cost++
	}
	if s.RingPeak() > 0 {
		v.cost += 2
	}
	if s.Shape == keysynth.ShapeOutline {
		for _, w := range s.Waves(hz) {
			if w.Peak > 0 {
				v.cost += keysLines.extra()
			}
		}
	}
	k.admit(v, ctx.Get("currentTime").Float())
	out := v.g
	out, v.mods = sway.factor(ctx, keysynth.LFODestLevel, out)
	out.Call("connect", k.master)
	v.out = out

	lp := ctx.Call("createBiquadFilter")
	lp.Set("type", "lowpass")
	lp.Get("Q").Set("value", s.Reso)
	from, to := s.Cutoffs(hz, nyq)
	v.open = s.Expression.TouchBright(level)
	from, to = from*v.open, to*v.open
	v.layer(lp.Get("frequency"), keysynth.Envelope{From: from, At: t0, Peak: from, Sus: to / from, Tau: s.Fdec})
	lp.Call("connect", v.g)
	v.lp = lp
	v.mods = append(v.mods, sway.cents(ctx, keysynth.LFODestFilter, lp.Get("detune"))...)

	tau := s.Tau(midi)
	add := func(o js.Value) { v.srcs = append(v.srcs, o) }
	amp := func(peak, tau float64) keysynth.Envelope {
		return keysynth.Envelope{At: t0, Peak: peak, Atk: s.Atk, Sus: s.Sus, Tau: tau}
	}

	for _, p := range parts {
		add(v.synthSine(ctx, lp, p, amp(p.Amp, p.Tau)))
	}
	if s.FM > 0 {
		car := ctx.Call("createOscillator")
		car.Get("frequency").Set("value", hz)
		mod := ctx.Call("createOscillator")
		mod.Get("frequency").Set("value", hz*s.Rato)
		idx := ctx.Call("createGain") // deviation, in hertz: index times the modulator
		d := s.FMDepth(hz)
		v.layer(idx.Get("gain"), keysynth.Envelope{From: d, At: t0, Peak: d, Sus: keysynth.FMFloor, Tau: s.Idec})
		mod.Call("connect", idx)
		deviation, mods := sway.factor(ctx, keysynth.LFODestIndex, idx)
		deviation.Call("connect", car.Get("frequency"))
		v.mods = append(v.mods, mods...)
		v.mods = append(v.mods, sway.cents(ctx, keysynth.LFODestRatio, mod.Get("detune"))...)
		g := ctx.Call("createGain")
		v.layer(g.Get("gain"), amp(s.FM*0.9, tau))
		car.Call("connect", g)
		block := ctx.Call("createBiquadFilter")
		block.Set("type", "highpass")
		block.Get("frequency").Set("value", keysynth.FMBlockHz)
		block.Get("Q").Set("value", keysynth.FMBlockQ)
		g.Call("connect", block)
		block.Call("connect", lp)
		car.Call("start", t0)
		mod.Call("start", t0)
		add(car)
		add(mod)
	}
	for i, w := range s.Waves(hz) {
		if w.Peak <= 0 {
			continue
		}
		if s.Shape == keysynth.ShapeOutline {
			g := ctx.Call("createGain")
			v.layer(g.Get("gain"), amp(w.Peak, tau))
			keysLines.start(ctx, v, w.Hz, t0).Call("connect", g)
			g.Call("connect", lp)
			continue
		}
		var o js.Value
		switch s.Shape {
		case "noise":
			// The shift-register loop, tuned to the key by its playback rate.
			o = ctx.Call("createBufferSource")
			o.Set("buffer", gen.noiseBuffer(ctx))
			o.Set("loop", true)
			o.Get("playbackRate").Set("value", w.Hz*32/ctx.Get("sampleRate").Float())
		case keysynth.ShapeFrozen:
			buf := keysFrozen.bufferOf(ctx)
			if !buf.Truthy() {
				continue
			}
			o = ctx.Call("createBufferSource")
			o.Set("buffer", buf)
			o.Set("loop", true)
			o.Get("playbackRate").Set("value", w.Hz/keysFrozen.sound.Hz)
		case "organ":
			o = ctx.Call("createOscillator")
			o.Call("setPeriodicWave", keys.organDrawbars(ctx))
			o.Get("frequency").Set("value", w.Hz/2) // built on the 16′, an octave under the key
		default:
			if r := s.SyncRatio(); i == 1 && r > 0 {
				o = cycles.osc(ctx, s.Shape, w.Hz, r, 1)
				break
			}
			o = ctx.Call("createOscillator")
			o.Set("type", s.Shape)
			o.Get("frequency").Set("value", w.Hz)
			v.oscs = append(v.oscs, o)
		}
		g := ctx.Call("createGain")
		v.layer(g.Get("gain"), amp(w.Peak, tau))
		o.Call("connect", g)
		g.Call("connect", lp)
		o.Call("start", t0)
		add(o)
	}
	if peak := s.RingPeak(); peak > 0 {
		v.ringStart(ctx, s, hz, amp(peak, tau), lp)
	}
	if sway.moves(keysynth.LFODestPitch) {
		for _, o := range v.srcs {
			v.mods = append(v.mods, sway.cents(ctx, keysynth.LFODestPitch, o.Get("detune"))...)
		}
	}
	k.handStart(ctx, v)
	k.hammerStrike(ctx, v, t0)
	v.g.Get("gain").Call("setValueAtTime", level, t0)
	if len(v.srcs) > 0 {
		v.endWatch(v.srcs[0])
	}
	return v
}

// endWatch has the end of src, one of v's sources, be the note's own, and no
// longer that of the source before it.
func (v *keyVoice) endWatch(src js.Value) {
	if v.watched.Truthy() {
		v.watched.Set("onended", js.Null())
	}
	v.watched = src
	voiceEndCut().Invoke(src, v.lp, v.g)
}

// voiceEndCut takes a note's filter and its output off once the source given
// has stopped, which all of a note's do together. A filter left connected goes
// on being worked out until the browser collects it, and a loop's notes pile
// up faster than that.
var voiceEndCut = sync.OnceValue(func() js.Value {
	return js.Global().Get("Function").New("src", "lp", "g", "src.onended = () => { lp.disconnect(); g.disconnect(); };")

})

// hammerStrike sounds the noise layer's burst into v's filter at t0, as the
// Synth bay is set: the hammer, the quill, the tine's click. It ends itself.
func (k *voicePool) hammerStrike(ctx js.Value, v *keyVoice, t0 float64) {
	s := k.params()
	if s.Nse <= 0 {
		return
	}
	hz := keysynth.Hz(v.midi)
	nyq := ctx.Get("sampleRate").Float() / 2
	h := ctx.Call("createBufferSource")
	h.Set("buffer", keys.hammerNoise(ctx))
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
	hg.Call("connect", v.lp)
	h.Call("start", t0)
	h.Call("stop", t0+s.NoiseStop())
}

// synthSine starts partial p of the string into dst under envelope e, and
// returns it.
func (v *keyVoice) synthSine(ctx, dst js.Value, p keysynth.Partial, e keysynth.Envelope) js.Value {
	o := ctx.Call("createOscillator")
	o.Get("frequency").Set("value", p.Hz)
	g := ctx.Call("createGain")
	v.layer(g.Get("gain"), e)
	o.Call("connect", g)
	v.sway.partial(ctx, v, p.N, o, g).Call("connect", dst)
	o.Call("start", e.At)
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

// voiceTaken is a note that gave way to a newer one at audio time at.
type voiceTaken struct {
	v  *keyVoice
	at float64
}

// strike is voicePool's on the Keys: a note that gave way is one no key
// holds any more.
func (k *keyboard) strike(ctx js.Value, midi int, t0, level float64) *keyVoice {
	low, _ := k.tuningLowest(t0)
	v := k.voicePool.strike(ctx, midi, t0, level, min(low, midi))
	for _, o := range k.taken {
		for m, h := range k.voices {
			if h == o.v {
				delete(k.voices, m)
				if el, ok := k.keyEls[m]; ok {
					el.Get("classList").Call("remove", "held")
				}
			}
		}
		observeVoiceStolen(o.v.midi, o.at)
	}
	k.taken = k.taken[:0]
	k.fanDeal(ctx, max(t0, v.start))
	if mixSpread.on {
		mixSpreadBuild(ctx)
		k.deal(ctx, max(t0, v.start))
	}
	return v
}

// admit counts v, starting at audio time v.start, among the notes sounding,
// and while keysynth.MaxVoices sound then, or their sources pass
// sourcesMost, stops the one keysynth.StealIndex gives up of those, at v's
// start, as the native rack's Keys do. Notes set to start later, as a phrase
// scheduled whole is, do not count before they do.
func (k *voicePool) admit(v *keyVoice, now float64) {
	live := k.notes[:0]
	for _, o := range k.notes {
		if o.end > now {
			live = append(live, o)
			continue
		}
		o.swayLeave()
	}
	clear(k.notes[len(live):])
	k.notes = live
	k.stopping = slices.DeleteFunc(k.stopping, func(o *keyVoice) bool {
		if o.end > now {
			return false
		}
		o.swayLeave()
		return true
	})
	for {
		var then []int // the notes sounding at v's start
		cost := max(v.cost, 1)
		for i, o := range k.notes {
			if o.start <= v.start && o.end > v.start {
				then = append(then, i)
				cost += max(o.cost, 1)
			}
		}
		if len(then) == 0 || (len(then) < keysynth.MaxVoices && cost <= k.sourcesMost) {
			break
		}
		i := then[keysynth.StealIndex(len(then), func(j int) bool { return k.notes[then[j]].released })]
		o := k.notes[i]
		at := max(v.start, now)
		o.steal(at)
		k.taken = append(k.taken, voiceTaken{o, at})
		k.notes = append(k.notes[:i], k.notes[i+1:]...)
		k.stopping = append(k.stopping, o)
	}
	k.notes = append(k.notes, v)
}

// steal silences the note in five milliseconds from audio time t, quick
// enough to make room and slow enough not to click.
func (v *keyVoice) steal(t float64) {
	g := v.g.Get("gain")
	g.Call("cancelScheduledValues", t)
	g.Call("setValueAtTime", keysynth.ReleaseValue(v.level, v.relAt, v.rel/4, t), t)
	g.Call("linearRampToValueAtTime", 0, t+0.005)
	for _, s := range v.srcs {
		s.Call("stop", t+0.01)
	}
	v.released, v.end = true, t+0.01
}
