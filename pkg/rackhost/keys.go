package rackhost

import (
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// The Keys: the synthesizer the keyboard plays, as the page builds each note
// of Web Audio nodes (keysvoice_js.go), made here a sample at a time. A note
// is up to four layers — the string's partials, FM, one wave, a burst of
// noise — summed into a lowpass that closes as the note sounds, then the
// note's own gain, which lets it go. Every setting is a knob on the Synth bay
// (keysynth.Params), read off the controls as they turn.

// keysHeadroom is the master gain under the level knob: room for chords.
const keysHeadroom = 0.25

// cutEvery is how many samples the filter's cutoff holds between moves.
const cutEvery = 16

// fmBlock is what each FM layer goes through, tuned.
var fmBlock = newHighpassAt(keysynth.FMBlockHz, keysynth.FMBlockQ)

// hammer is the noise layer's burst, played once from the top every note.
var hammer = keysynth.HammerNoise(sampleRate)

// organTable is one period of the organ's wave, the drawbars summed and
// scaled to a peak of one, as a periodic wave is.
var organTable = func() []float64 {
	const n = 4096
	out := make([]float64, n)
	peak := 0.0
	for i := range out {
		x := float64(i) / n
		for h, a := range keysynth.Drawbars {
			out[i] += a * math.Sin(2*math.Pi*float64(h)*x)
		}
		peak = math.Max(peak, math.Abs(out[i]))
	}
	for i := range out {
		out[i] /= peak
	}
	return out
}()

// organAt is the organ's wave at phase ph (0..1), read between its samples.
func organAt(ph float64) float64 {
	p := ph * float64(len(organTable))
	i := int(p)
	f := p - float64(i)
	a, b := organTable[i%len(organTable)], organTable[(i+1)%len(organTable)]
	return a + (b-a)*f
}

// adEnv is the amp envelope one layer's gain follows: from nothing up to
// peak over the attack, then towards peak·sus with time constant tau.
type adEnv struct {
	peak, sus float64
	atk       float64 // the attack, in samples
	d, k      float64 // how far the fall has still to go, and its step
	// from is where the attack rises from, start the n it begins at, and
	// last what it gave last: a strike again rises from there.
	from, last float64
	start      int
}

func newEnv(peak, atk, sus, tau float64) adEnv {
	return adEnv{peak: peak, sus: sus, atk: atk * sampleRate, d: 1, k: math.Exp(-1 / (tau * sampleRate))}
}

// at is the envelope n samples into the note, n counting up by one a call.
func (e *adEnv) at(n int) float64 {
	if t := float64(n - e.start); t < e.atk {
		e.last = e.from + (e.peak-e.from)*t/e.atk
		return e.last
	}
	e.last = e.peak * (e.sus + (1-e.sus)*e.d)
	e.d *= e.k
	return e.last
}

// restrike starts the envelope again at n, rising over atk samples from
// where it is.
func (e *adEnv) restrike(n int, atk float64) {
	e.from, e.start, e.atk, e.d = e.last, n, atk, 1
}

// partial is one of the string's sines: a phasor turned a step a sample,
// which costs a few multiplies where a sine costs a call.
type partial struct {
	c, s, cw, sw float64
	w            float64 // its step, in radians
	// number is which partial it is, sway its own factor, and stretch its
	// pitch's (keysway.go).
	number  int
	sway    swayRamp
	stretch float64
	env     adEnv
}

// waveOsc is one of the wave layer's two oscillators.
type waveOsc struct {
	on  bool
	hz  float64
	env adEnv
	ph  float64 // where it is in its wave, in the noise's buffer, or how often it has gone round
	// read is its place in the outline (keyoutline.go).
	read  outline.Reader
	cycle []float32 // what it plays in place of the shape (keypair.go)
}

// keyVoice is one sounding note.
type keyVoice struct {
	midi int
	wait int // samples before it starts
	n    int // samples since it started
	hz   float64

	parts []partial

	fm               bool
	fmEnv            adEnv
	dev0, devD, devK float64 // the deviation's floor, how far above it, its fall
	rato             float64 // the modulator over the note
	carPh, modPh     float64
	fmBlock          biquad // takes off its offset (keysynth.FMBlockHz)

	waves [2]waveOsc
	ring  keyRing
	body  string // what its string layer is, for Wander and the LFO
	shape string
	plain int // a plain shape's wave, audiosrc's numbering

	// frozen is the frozen sound its waves play, nil for the other shapes.
	frozen *attractor.FrozenSound

	// lines is the outline its waves draw, nil for the shapes that are mono,
	// and side what it then has beside its middle, through a filter alike.
	lines  *outline.Sound
	side   float64
	lpSide biquad

	// bend, sweep and dip are what the LFO does to the note's pitch, its
	// cutoff and its level (lfoMove), each a factor and 1 at rest.
	bend, sweep, dip float64
	swayed           keySway

	nse         bool
	nseG, nseK  float64 // the burst's peak, then its gain as it falls, and its fall
	nseStop     int
	bp          biquad
	lp          biquad
	reso        float64
	cutTo, cutD float64 // where the cutoff falls to, how far above it
	cutK        float64 // its fall, a cutEvery block
	gain, relK  float64
	vel         float64 // the velocity's gain, one for a key pressed by hand
	releaseAt   int     // n at which it is let go, or -1
	releasedAt  int     // n at which it was, or -1
	stopAfter   int     // samples after the release that it stops

	// begin is the bank's sample it starts at, and strikes what is still to
	// come to it from keys struck again (keyBank.strike), soonest first.
	begin   int
	strikes []keyStrike
	// What a strike again needs: the attack, the deviation and cutoff to
	// come back to, the burst's peak and the n it starts at, and the gain's
	// rise back to one.
	atkAgain       float64
	devFull, cutUp float64
	nseFull        float64
	nseAt          int
	rise           float64
	riseLeft       int
	share          keyShare // where SPREAD has it (keyspread.go)
	fan            keyFan   // and where FAN has it (keystereo.go)

	// tuning is its course through the Synth bay's tuning, and cents where
	// that has it now.
	tuning keysynth.TuningCourse
	cents  float64
	slide  keysynth.Slide
	open   float64 // strength
}

// keyStrike is a key struck again on a note that sounds: at the bank's
// sample at, at velocity gain vel, let go dur samples later or held for
// dur -1; or, for cut, faded out then.
type keyStrike struct {
	at, dur int
	vel     float64
	cut     bool
	open    float64
}

// plainWave is a plain shape's wave, or -1 for the organ and the noise.
func plainWave(shape string) int {
	switch shape {
	case "sine":
		return audiosrc.WaveSine
	case "triangle":
		return audiosrc.WaveTriangle
	case "square":
		return audiosrc.WaveSquare
	case "sawtooth":
		return audiosrc.WaveSaw
	}
	return -1
}

// startKey is a note of midi as p is set, starting wait samples from now.
func startKey(p *keysynth.Params, midi, wait int, tables *keysynth.WaveTables) *keyVoice {
	const nyq = sampleRate / 2
	hz := keysynth.Hz(midi)
	tau := p.Tau(midi)
	v := &keyVoice{midi: midi, wait: wait, hz: hz, gain: 1, vel: 1, releaseAt: -1, releasedAt: -1, reso: p.Reso,
		bend: 1, sweep: 1, dip: 1, open: 1, swayed: newKeySway(), body: p.Body, shape: p.Shape, plain: plainWave(p.Shape)}
	from, to := p.Cutoffs(hz, nyq)
	v.cutTo, v.cutD, v.cutUp = to, from-to, from-to
	v.atkAgain = math.Max(p.Atk, 0.002) * sampleRate
	v.cutK = math.Exp(-cutEvery / (math.Max(p.Fdec, 1e-4) * sampleRate))
	v.lp.lowpass(from, p.Reso)
	rel := math.Max(p.Rel, 1e-3)
	v.relK = math.Exp(-1 / (rel / 4 * sampleRate))
	v.stopAfter = int((rel + 0.05) * sampleRate)

	for _, pt := range p.Partials(midi, nyq) {
		w := 2 * math.Pi * pt.Hz / sampleRate
		v.parts = append(v.parts, partial{c: 1, cw: math.Cos(w), sw: math.Sin(w), w: w,
			number: pt.N, sway: swayRamp{now: 1, to: 1}, stretch: 1,
			env: newEnv(pt.Amp, p.Atk, p.Sus, pt.Tau)})
	}
	v.lpSide = v.lp
	if p.FM > 0 {
		v.fm = true
		v.fmEnv = newEnv(p.FM*0.9, p.Atk, p.Sus, tau)
		d := p.FMDepth(hz)
		v.dev0, v.devD = d*keysynth.FMFloor, d*(1-keysynth.FMFloor)
		v.devFull = v.devD
		v.rato = p.Rato
		v.fmBlock = fmBlock
		v.devK = math.Exp(-1 / (math.Max(p.Idec, 1e-4) * sampleRate))
	}
	for i, w := range p.Waves(hz) {
		if w.Peak > 0 {
			v.waves[i] = waveOsc{on: true, hz: w.Hz, env: newEnv(w.Peak, p.Atk, p.Sus, tau)}
		}
	}
	v.pairSet(p, tables, tau)
	if p.Nse > 0 {
		v.nse = true
		v.nseG = p.Nse * 0.5
		v.nseFull = v.nseG
		v.nseK = math.Exp(-1 / (math.Max(p.Ndec, 1e-4) * sampleRate))
		v.nseStop = int(p.NoiseStop() * sampleRate)
		v.bp = newBandpass(math.Min(hz*p.Tone, nyq*0.9), 0.8)
	}
	return v
}

// release lets the note go now, or as soon as it starts.
func (v *keyVoice) release() {
	if v.releaseAt < 0 || v.releaseAt > v.n {
		v.releaseAt = v.n
	}
}

// next is the voice's next sample, sample j of the buffer being made, and
// false once it has stopped.
func (v *keyVoice) next(j int) (float64, bool) {
	v.side = 0
	if v.wait > 0 {
		v.wait--
		return 0, true
	}
	n := v.n
	v.n++
	for len(v.strikes) > 0 && v.begin+n >= v.strikes[0].at {
		v.strikeAgain(v.strikes[0], n)
		v.strikes = v.strikes[1:]
	}
	if v.riseLeft > 0 {
		v.gain += v.rise
		v.riseLeft--
	}
	if v.releasedAt < 0 && v.releaseAt >= 0 && n >= v.releaseAt {
		v.releasedAt = n
	}
	if v.releasedAt >= 0 {
		if n-v.releasedAt >= v.stopAfter {
			return 0, false
		}
		v.gain *= v.relK
	}

	x := 0.0
	for i := range v.parts {
		pt := &v.parts[i]
		y := pt.s * pt.env.at(n)
		if v.swayed.parts {
			y *= pt.sway.next()
		}
		x += y
		c, s := pt.c*pt.cw-pt.s*pt.sw, pt.s*pt.cw+pt.c*pt.sw
		k := 1.5 - 0.5*(c*c+s*s) // keeps the phasor on the circle
		pt.c, pt.s = c*k, s*k
	}
	if v.fm {
		x += v.fmBlock.next(v.fmEnv.at(n) * math.Sin(2*math.Pi*v.carPh))
		dev := (v.dev0 + v.devD) * v.swayed.index.next()
		v.devD *= v.devK
		f := v.hz + dev*math.Sin(2*math.Pi*v.modPh)
		v.carPh = frac(v.carPh + f*v.bend/sampleRate)
		v.modPh = frac(v.modPh + v.hz*v.rato*v.bend*v.swayed.ratio/sampleRate)
	}
	if v.ring.on {
		x += v.ringNext(n)
	}
	side := 0.0
	for i := range v.waves {
		switch {
		case !v.waves[i].on:
		case v.lines != nil:
			m, s := v.linesNext(&v.waves[i], n, j)
			x, side = x+m, side+s
		default:
			x += v.waveNext(&v.waves[i], n)
		}
	}
	if m := n - v.nseAt; v.nse && m < v.nseStop && m < len(hammer) {
		// Up in a millisecond, then falling away over NDEC.
		const rise = sampleRate / 1000
		g := v.nseG * float64(m) / rise
		if m >= rise {
			g = v.nseG
			v.nseG *= v.nseK
		}
		x += g * v.bp.next(float64(hammer[m]))
	}

	if n%cutEvery == 0 && n > 0 {
		v.cutD *= v.cutK
		v.lp.lowpass(min((v.cutTo+v.cutD)*v.sweep, sampleRate*0.499), v.reso)
		v.lpSide.tuneAs(&v.lp)
	}
	gain := v.gain * v.vel * v.dip * v.swayed.swell.next()
	if v.lines != nil {
		v.side = gain * v.lpSide.next(side)
	}
	return gain * v.lp.next(x), true
}

// waveNext is wave oscillator o's next sample, n into the note.
func (v *keyVoice) waveNext(o *waveOsc, n int) float64 {
	g, hz := o.env.at(n), o.hz*v.bend
	switch v.shape {
	case "noise":
		x := noiseAt(1, o.ph)
		o.ph = math.Mod(o.ph+hz*32/sampleRate, float64(len(noise)))
		return g * x
	case keysynth.ShapeFrozen:
		return g * v.frozenNext(o, hz)
	case "organ":
		// Built on the 16′, an octave under the key.
		x := organAt(o.ph)
		o.ph = frac(o.ph + hz/2/sampleRate)
		return g * x
	}
	if o.cycle != nil {
		return g * v.cycleNext(o)
	}
	dt := hz / sampleRate
	x := osc(v.plain, o.ph, dt)
	o.ph = frac(o.ph + dt)
	return g * x
}

// lfoMove has the LFO at x, its wave between -1 and 1, and Wander at w move the
// note.
func (v *keyVoice) lfoMove(p *keysynth.Params, x float64, w *[3]float64, press float64) {
	l := p.LFO
	bend, sweep, dip := 1.0, 1.0, 1.0
	switch {
	case l.Moves(keysynth.LFODestPitch):
		bend = keysynth.CentsRatio(l.Cents(x))
	case l.Moves(keysynth.LFODestFilter):
		sweep = keysynth.CentsRatio(l.Cents(x))
	case l.Moves(keysynth.LFODestLevel):
		dip = l.Gain(x)
	}
	b, s := v.sway(p, x, w, press)
	bend, sweep = bend*b*keysynth.CentsRatio(v.cents+p.PressVibratoCents(press, x)), sweep*s
	if bend != v.bend {
		for i := range v.parts {
			pt := &v.parts[i]
			pt.sw, pt.cw = math.Sincos(pt.w * bend * pt.stretch)
		}
	}
	v.bend, v.sweep, v.dip = bend, sweep, dip
}

func frac(x float64) float64 { return x - math.Floor(x) }

// restrikeCutFade is how long a cut takes to fade the ringing note, in
// samples.
const restrikeCutFade = keysynth.RestrikeCutFade * sampleRate

// strikeAgain is s reaching the note at n: struck again as a piano strikes
// the string already sounding, every envelope rising from where it is, the
// filter open and the FM bark back, a fresh hammer and the oscillators
// running on; or for a cut, faded out in RestrikeCutFade.
func (v *keyVoice) strikeAgain(s keyStrike, n int) {
	if s.cut {
		if v.releasedAt < 0 {
			v.releasedAt = n
		}
		v.relK = math.Exp(-4 / restrikeCutFade)
		v.stopAfter = n - v.releasedAt + 2*int(restrikeCutFade)
		v.riseLeft = 0
		return
	}
	for i := range v.parts {
		v.parts[i].env.restrike(n, v.atkAgain)
	}
	v.fmEnv.restrike(n, v.atkAgain)
	for i := range v.waves {
		v.waves[i].env.restrike(n, v.atkAgain)
	}
	v.ring.env.restrike(n, v.atkAgain)
	v.strength(s.open)
	v.devD, v.cutD = v.devFull, v.cutUp
	v.nseG, v.nseAt = v.nseFull, n
	// The same output, at the new velocity, rising to its full gain.
	v.gain *= v.vel / s.vel
	v.vel = s.vel
	v.riseLeft = max(int(v.atkAgain), 1)
	v.rise = (1 - v.gain) / float64(v.riseLeft)
	v.releasedAt, v.releaseAt = -1, -1
	if s.dur >= 0 {
		v.releaseAt = n + max(s.dur, 1)
	}
}

// stopsAt is the bank's sample the note stops at, as far as is known now,
// or MaxInt while it is held.
func (v *keyVoice) stopsAt() int {
	if k := len(v.strikes); k > 0 {
		s := v.strikes[k-1]
		switch {
		case s.cut:
			return s.at + 2*int(restrikeCutFade)
		case s.dur < 0:
			return math.MaxInt
		}
		return s.at + max(s.dur, 1) + v.stopAfter
	}
	switch {
	case v.releasedAt >= 0:
		return v.begin + v.releasedAt + v.stopAfter
	case v.releaseAt >= 0:
		return v.begin + v.releaseAt + v.stopAfter
	}
	return math.MaxInt
}

// keyBank is the keyboard's sound: the settings, the level, and every note
// sounding.
type keyBank struct {
	p       keysynth.Params
	lvl     float64
	level   keysynth.LevelGlide // lvl as it is followed
	gains   []float64           // and at each sample being made, with the headroom
	voices  []*keyVoice
	held    map[int]*keyVoice // the notes whose keys are down
	strikes attractor.StrikeLog
	edits   int // counts the keys going down and up, for the picture
	// stolen is the notes add took a voice from, since the player last
	// looked.
	stolen []int
	// clock is how many samples the bank has rendered.
	clock int
	arp   keyArp
	// beat is the Matrix's clock as the buffer being made begins.
	beat  keysynth.Clock
	keyed harmony.KeyChord // what a key plays, and the chords held (figurehand.go)
	hand  harmony.ChordHand
	touch keyHand
	// room is the echo and the reverb after the notes.
	room *keysynth.RoomSound
	// lfoPh is where the LFO is in its wave, and lfoXs its values through the
	// buffer being made, one every cutEvery samples.
	lfoPh float64
	lfoXs []float64
	// wander is Wander's voltages through the buffer being made, or nil
	// (wander.go).
	wander    *[3][]float32
	wanderNow [3]float64

	// struck and letGo hear every note struck, as strike takes it, and every
	// key let go, for the Looper. Nil in a bank it does not hear.
	struck func(midi, at int, vel float64, dur int)
	letGo  func(midi int)

	spread keySpread
	stereo keyStereo
	tables keysynth.WaveTables
	tone   *keysynth.ToneSound // the drive and the fold, once there have been any
	// frozen is what the frozen shape plays, nil for nothing (keyfrozen.go).
	frozen *attractor.FrozenSound
	// lines is the outline that the outline shape plays, as it turns, and morph
	// where between two it is.
	lines *outline.Sound
	morph keyMorph
}

// strike is voiceStrike with the note tuned to the chord held, and the chord
// dealt again with it under SPREAD and fanned out again.
func (k *keyBank) strike(midi, at int, vel float64, dur int) *keyVoice {
	if k.struck != nil {
		k.struck(midi, at, vel, dur)
	}
	v := k.strikeFrom(midi, at, vel, dur, k.tuningChord(midi, at))
	k.fanOut(max(at, v.begin))
	if k.spread.on {
		k.deal(max(at, v.begin))
	}
	return v
}

// strikeFrom is voiceStrike with the tuning's ratios measured from the note
// chord, for this note and all those held then.
func (k *keyBank) strikeFrom(midi, at int, vel float64, dur, chord int) *keyVoice {
	v := k.voiceStrike(midi, at, vel, dur)
	at = max(at, v.begin)
	for _, o := range k.voices {
		if o == v || o.heldAt(at) {
			o.tuning.ChordSet(k.p.Tuning, chord, k.seconds(at), k.seconds(k.clock))
		}
	}
	return v
}

// voiceStrike sounds midi from the bank's sample at, at velocity gain vel, for
// dur samples or held for -1, as RSTK says when the key's last note still
// sounds (keysynth.RestrikeMode), as the page's Keys do, and answers the
// note that sounds it.
func (k *keyBank) voiceStrike(midi, at int, vel float64, dur int) *keyVoice {
	if old := k.ringing(midi, at); old != nil {
		mode := k.p.RestrikeMode()
		if old.lines != nil && k.p.Shape != keysynth.ShapeOutline {
			mode = keysynth.RestrikeCut // its outline may be gone, and it silent
		}
		switch mode {
		case keysynth.RestrikePiano:
			old.strikes = append(old.strikes, keyStrike{at: at, dur: dur, vel: vel, open: k.p.Expression.TouchBright(vel)})
			for i, v := range k.voices {
				if v == old { // the newest note again, the last a steal takes
					k.voices = append(append(k.voices[:i:i], k.voices[i+1:]...), old)
					break
				}
			}
			k.edits++
			return old
		case keysynth.RestrikeStack:
			hz := keysynth.Hz(midi) * keysynth.CentsRatio(old.tuning.Cents(k.seconds(at)))
			t := keysynth.RestrikeStackStart(k.seconds(old.begin), hz, k.p.Phas, k.seconds(at))
			at = max(at, int(math.Ceil(t*sampleRate-1e-6)))
		case keysynth.RestrikeCut:
			old.strikes = append(old.strikes, keyStrike{at: at, cut: true})
		}
	}
	v := startKey(&k.p, midi, at-k.clock, &k.tables)
	if v.shape == keysynth.ShapeFrozen {
		v.frozen = k.frozen
	}
	if v.shape == keysynth.ShapeOutline {
		v.lines = k.lines
	}
	v.begin, v.vel = at, vel
	v.slide = k.touch.glide.Struck(midi, k.seconds(at), k.p.Expression.Glide)
	v.strength(k.p.Expression.TouchBright(vel))
	v.tuning = keysynth.TuningCourseOf(midi, k.seconds(at))
	if dur >= 0 {
		v.releaseAt = max(dur, 1)
	}
	k.add(v)
	k.edits++
	return v
}

// ringing is the latest note of midi that has started by the bank's sample
// at and sounds long enough after it to be struck again, or nil.
func (k *keyBank) ringing(midi, at int) *keyVoice {
	for i := len(k.voices) - 1; i >= 0; i-- {
		v := k.voices[i]
		if v.midi != midi || v.begin > at {
			continue
		}
		end := float64(v.stopsAt()) / sampleRate
		if v.stopsAt() == math.MaxInt {
			end = math.Inf(1)
		}
		if keysynth.RestrikeReusable(end, float64(at)/sampleRate, float64(k.clock)/sampleRate) {
			return v
		}
	}
	return nil
}

func newKeyBank() keyBank {
	return keyBank{held: map[int]*keyVoice{}, room: keysynth.NewRoomSound(sampleRate), stereo: newKeyStereo(), lines: outline.NewSound(sampleRate),
		arp: keyArp{held: map[int]bool{}, next: -1, bpm: 120}}
}

// sounding reports whether any note, its room or its chorus still sounds, or
// a key is held for the arpeggiator.
func (k *keyBank) sounding() bool {
	return len(k.voices) > 0 || len(k.arp.held) > 0 || k.room.Ringing(k.p.Room.On(k.beat)) || k.stereo.ringing(k.p.Room)
}

// add sounds v, in the place of the oldest note let go if there are too
// many (keysynth.StealIndex), as the page's Keys steal.
func (k *keyBank) add(v *keyVoice) {
	if len(k.voices) >= keysynth.MaxVoices {
		at := keysynth.StealIndex(len(k.voices), func(i int) bool { return k.voices[i].releaseAt >= 0 })
		if len(k.stolen) < keysynth.MaxVoices {
			k.stolen = append(k.stolen, k.voices[at].midi)
		}
		for m, h := range k.held {
			if h == k.voices[at] {
				delete(k.held, m)
			}
		}
		k.voices = append(k.voices[:at], k.voices[at+1:]...)
	}
	k.voices = append(k.voices, v)
}

// press sounds midi until lift at velocity gain vel, starting wait samples from
// now.
func (k *keyBank) press(midi, wait int, vel float64) {
	if _, ok := k.held[midi]; ok {
		return
	}
	if k.p.Arp.On() {
		k.arp.held[midi] = true
		k.edits++
		return
	}
	k.held[midi] = k.strike(midi, k.clock+wait, vel, -1)
	k.strikes.Add(midi)
}

// lift lets midi go.
func (k *keyBank) lift(midi int) {
	if k.letGo != nil {
		k.letGo(midi)
	}

	if k.arp.held[midi] {
		delete(k.arp.held, midi)
		k.edits++
	}
	v, ok := k.held[midi]
	if !ok {
		return
	}
	delete(k.held, midi)
	v.release()
	k.edits++
}

// pass sounds midi as a glissando passes it: from wait samples on, for dur, at
// velocity gain vel.
func (k *keyBank) pass(midi, wait, dur int, vel float64) {
	k.strike(midi, k.clock+wait, vel, dur)
	k.strikes.Add(midi)
}

// lit is every key sounding as if pressed: held, or passed and not yet let
// go.
func (k *keyBank) lit() map[int]bool {
	out := map[int]bool{}
	for _, v := range k.voices {
		if v.wait == 0 && v.releasedAt < 0 && (v.releaseAt < 0 || v.n < v.releaseAt) {
			out[v.midi] = true
		}
	}
	for m := range k.arp.held {
		out[m] = true
	}
	return out
}

// setShape is the wave shape knob: the next note's, and a held plain
// waveform's at once, as the page retypes its oscillator.
func (k *keyBank) setShape(shape string) {
	k.p.Shape = shape
	w := plainWave(shape)
	if w < 0 {
		return
	}
	for _, v := range k.voices {
		if (v.waves[0].on || v.waves[1].on) && v.plain >= 0 {
			v.shape, v.plain = shape, w
		}
	}
}

// render adds n samples of every note into out, at the level, and lets go
// of the notes that have stopped. What the Synth bay puts left and right is
// beside it, in k.stereo.side.
func (k *keyBank) render(out []float32, n int) {
	clear(out[:n])
	k.gains = grown(k.gains, n)
	for j := range k.gains {
		k.gains[j] = k.level.Next(k.lvl, levelShare) * keysHeadroom
	}
	k.arpRun(n)
	k.lfoRun(n)
	k.handRun(n)
	dealt := &k.spread.dealt
	if k.spread.on {
		for c := range dealt {
			dealt[c] = grown(dealt[c], n)
			clear(dealt[c])
		}
	}
	fanned := k.fanRun(n)
	sided := k.linesRun(n)
	if sided && !fanned {
		k.stereo.side = grown(k.stereo.side, n)
		clear(k.stereo.side)
	}
	live := k.voices[:0]
	for _, v := range k.voices {
		on := true
		for j := 0; j < n && on; j++ {
			var x float64
			if j%cutEvery == 0 {
				v.cents = v.tuning.Cents(k.seconds(k.clock+j)) + v.slide.Cents(float64(v.n)/sampleRate) + k.touch.bends[j/cutEvery]
				v.lfoMove(&k.p, k.lfoXs[j/cutEvery], k.wanderAt(j), k.touch.forces[j/cutEvery])
			}
			if j%cutEvery == 0 && v.lines != nil {
				v.linesAim()
			}
			x, on = v.next(j)
			g := k.gains[j]
			if fanned {
				if j%cutEvery == 0 {
					v.fan.next(k.clock+j, k.stereo.angle[j/cutEvery], min(cutEvery, n-j))
				}
				m, s := v.fan.gains()
				if v.lines == nil {
					// As it was before there was a side, to the last bit.
					out[j] += float32(g * x * m)
					k.stereo.side[j] += float32(g * x * s)
				} else {
					out[j] += float32(g * (x*m - v.side*s))
					k.stereo.side[j] += float32(g * (x*s + v.side*m))
				}
			} else {
				out[j] += float32(g * x)
				if v.lines != nil {
					k.stereo.side[j] += float32(g * v.side)
				}
			}
			if k.spread.on {
				v.share.next(k.clock + j)
				for c, share := range v.share.gain {
					dealt[c][j] += float32(g * x * share)
				}
			}
		}
		if !fanned {
			v.fan.rest(k.clock + n)
		}
		if on {
			live = append(live, v)
		}
	}
	clear(k.voices[len(live):])
	k.voices = live
	k.toneRun(out[:n], fanned || sided)
	k.room.Add(k.p.Room.On(k.beat), out[:n])
	k.stereo.run(&k.p, out[:n], fanned || sided)
	k.clock += n
}

// lfoRun moves the LFO on through the n samples about to be made, with the
// Matrix's clock if NOTE says so.
func (k *keyBank) lfoRun(n int) {
	k.lfoXs = k.lfoXs[:0]
	for j := 0; j < n; j += cutEvery {
		k.lfoXs = append(k.lfoXs, k.p.LFO.Wave(k.lfoPh))
		secs := float64(min(cutEvery, n-j)) / sampleRate
		if k.p.LFO.Follows() {
			c := k.beat
			c.Beats += float64(j) / sampleRate * c.BPM / 60
			hz := k.p.LFO.Hertz(c)
			k.lfoPh = frac(k.lfoPh + hz*secs + keysynth.CatchUp(k.p.LFO.Late(c, k.lfoPh), hz, secs))
			continue
		}
		k.lfoPh = frac(k.lfoPh + k.p.LFO.Rate*float64(min(cutEvery, n-j))/sampleRate)
	}
}

// isKeysControl reports whether id is one of the Synth bay's.
func isKeysControl(id string) bool { return strings.HasPrefix(id, "syn-") || id == "keys-lvl" }

// keysSet reads one of the Synth bay's controls into the keys, and says what
// other controls follow: a preset sets every knob, to its own value or the
// piano's, which is the knob's default. Called with r.mu and the sound's
// lock held.
func (r *Rack) keysSet(id string) (more [][2]string) {
	k := &r.sound.keys
	switch id {
	case "keys-lvl":
		k.lvl = r.number(id) / 100
	case attractor.OutlineShapeID:
		k.setShape(r.value(id))
	case attractor.OutlineFrozenID, attractor.OutlineFreezeID, attractor.OutlineFreezeToID:
		// The outline is looked at apart (keyoutline.go).
	case "syn-body":
		k.p.Body = r.value(id)
		keysynth.BodyReady(k.p.Body)
	case "syn-rstk":
		k.p.Restrike = r.value(id)
	case "syn-arp", "syn-arpr", "syn-arpo":
		a := k.p.Arp
		a.Mode, a.Rate, a.Octaves = r.value("syn-arp"), r.value("syn-arpr"), int(r.number("syn-arpo"))
		k.arpSet(a)
	case "syn-scal", "syn-root", "syn-tune":
		k.p.Tuning = keysynth.Tuning{Amount: r.number("syn-tune"), Scale: r.value("syn-scal"), Root: r.value("syn-root")}
		k.retune()
		r.sound.mat.synth.p.Tuning = k.p.Tuning
		r.sound.mat.synth.retune()
	case keysynth.FeedSwitch:
		r.sound.feed.on = r.value(id) == "1"
	case "syn-att":
		k.p.Expression.Press.Dest = r.value(id)
	case "syn-lfow":
		k.p.LFO.Shape = r.value(id)
	case "syn-lfon":
		k.p.LFO.Note = keysynth.ClockNoteOf(r.value(id))
	case "syn-enot":
		k.p.Room.Note = keysynth.ClockNoteOf(r.value(id))
	case "syn-lfot":
		k.p.LFO.Dest = r.value(id)
	case synthPresetSelector:
		if r.synthPresetQuiet {
			return nil
		}
		if user, ok := keysynth.UserPresetName(r.value(id)); ok {
			return r.synthPresetRecall(user)
		}
		p, ok := keysynth.PresetByName(r.value(id))
		if !ok {
			return nil
		}
		for _, c := range r.ctls {
			if k.p.Field(c.ID) == nil || !keysynth.PresetSets(c.ID) {
				continue
			}
			v, ok := p.Set[c.ID]
			if !ok {
				v = c.Def
			}
			if r.number(c.ID) != v {
				more = append(more, [2]string{c.ID, strconv.FormatFloat(v, 'f', -1, 64)})
			}
		}
		if r.value("syn-shape") != p.Shape {
			more = append(more, [2]string{"syn-shape", p.Shape})
		}
		if v := r.value("syn-body"); v != "" && v != keysynth.BodyString {
			more = append(more, [2]string{"syn-body", keysynth.BodyString})
		}
	default:
		if r.swayDestSet(&k.p, id) {
			return nil
		}
		if f := k.p.Field(id); f != nil {
			*f = r.number(id)
		}
	}
	return more
}

// play sounds midi at MIDI velocity vel from wait samples on, for dur
// samples: a note of a song or one an agent sent, not a key held.
func (k *keyBank) play(midi, vel, wait, dur int) {
	k.strike(midi, k.clock+wait, keysynth.VelocityGain(vel), max(dur, 1))
}
