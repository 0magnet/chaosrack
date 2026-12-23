package audiosrc

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// FuncGen is the rack's four signal generators, made in the tab: four
// independent oscillators (X, Y, Z, V: Gen 1 to 4 on the panel), each with
// its own waveform, frequency, amplitude and envelope. They work with no
// server, mic or network, so the scopes, the audio-reactive features and the
// spectrogram all have a signal on a static build (GitHub Pages) with nothing
// streaming in.
//
// Where each one goes is not its business: the Bus patches them to the rack's
// channels. Nor is whether it is heard: the speakers are a separate player
// (Web Audio, in the attractor package) driven from the same per-oscillator
// parameters.
type FuncGen struct {
	sr     int
	osc    [OscCount]osc // X, Y, Z, V
	shadow [OscCount]osc // each drawn alone for a scope (RenderOsc), its own phase
	solo   int           // the one oscillator heard, or -1 for all of them
}

type osc struct {
	wave  int     // a Wave* constant
	freq  float64 // Hz
	amp   float64 // 0..1
	off   bool    // switched off (SetOn): silent, and still keeping time
	phase float64 // running phase (radians)
	lfsr  uint32  // 15-bit shift register for the noise wave (SN76477-style)
	nz    float64 // held noise output between shift clocks
	stim  *testGen

	// Its envelope (EnvAt): on, the level repeats a rise over atk and a
	// fall over dcy seconds; envT is how far into it the oscillator is.
	envOn    bool
	atk, dcy float64
	envT     float64
	// slip is what the envelope was above where its knobs last put it, dying
	// away: a jump would click. heard is the solo, followed for the same reason.
	slip    float64
	started bool // it has made a sample, so there is something to click
	heard   keysynth.LevelGlide
	// was is the wave before, playing on under the new one until left, its
	// share, has run out; heardOn is the wave knob's OFF, followed the same way.
	was     *osc
	left    float64
	heardOn keysynth.LevelGlide
}

// genGlide is how much of the way to a new level a generator goes in a sample.
var genGlide = keysynth.LevelGlideShare(48000, keysynth.LevelGlideSeconds)

// Oscillator indices.
const (
	OscX = 0
	OscY = 1
	OscZ = 2
	OscV = 3

	// OscCount is how many oscillators the generator has.
	OscCount = 4
)

// NewFuncGen returns the generators X and Y in a 2:3 ratio, so the two drawn
// against each other are a Lissajous figure, and Z a third tone.
func NewFuncGen() *FuncGen {
	f := &FuncGen{sr: 48000, solo: -1}
	f.osc[OscX] = osc{freq: 196.00, amp: 0.8} // G3
	f.osc[OscY] = osc{freq: 293.66, amp: 0.8} // D4 (a fifth above X)
	f.osc[OscZ] = osc{freq: 146.83, amp: 0.8} // D3
	// V starts silent: another tone in the mix by default would change
	// the spectrogram and every audio feature of a rack nobody has touched.
	f.osc[OscV] = osc{freq: 246.94} // B3
	for i := range f.osc {
		// Seeded apart, so two generators on noise are two noises.
		f.osc[i].stim = newStimGen(0x12345678 + uint32(i)*0x9E3779B9) //nolint:gosec // i < OscCount
	}
	return f
}

// newStimGen is one generator's stimulus source, its noise seeded apart from
// every other generator's: two generators playing noise are then independent
// streams, which is what the widest image (one on L, one on R) needs.
func newStimGen(seed uint32) *testGen {
	g := newTestGen()
	g.rngL = seed
	return g
}

// SetWave sets oscillator i's waveform. The old wave fades into the new one:
// going over at once would click.
func (f *FuncGen) SetWave(i, w int) {
	o := &f.osc[i]
	if o.wave == w {
		return
	}
	if o.started && !o.off {
		was, stim := *o, *o.stim
		was.stim, was.was = &stim, nil
		o.was, o.left = &was, 1
	}
	o.wave = w
}

// SetFreq sets oscillator i's frequency in Hz.
func (f *FuncGen) SetFreq(i int, hz float64) { f.osc[i].freq = hz }

// SetAmp sets oscillator i's amplitude.
func (f *FuncGen) SetAmp(i int, a float64) { f.osc[i].amp = a }

// SetOn switches oscillator i on or off: off, it plays silence, and keeps
// time, so it is in phase the moment it is switched back on.
func (f *FuncGen) SetOn(i int, on bool) { f.osc[i].off = !on }

// SetSampleRate sets the rate the generator synthesizes at.
func (f *FuncGen) SetSampleRate(sr int) { f.sr = sr }

// SetEnv sets oscillator i's envelope: on or off, and its attack and decay
// in seconds.
func (f *FuncGen) SetEnv(i int, on bool, atk, dcy float64) {
	o := &f.osc[i]
	was := o.envelope()
	o.envOn, o.atk, o.dcy = on, atk, dcy
	if o.started {
		o.slip += was - o.envelope()
	}
}

// SetSolo makes oscillator i the only one let through, or with −1 lets them
// all through again.
func (f *FuncGen) SetSolo(i int) {
	if i < 0 || i >= OscCount {
		i = -1
	}
	f.solo = i
}

// Solo is the soloed oscillator, or −1.
func (f *FuncGen) Solo() int { return f.solo }

// Audible reports whether oscillator i is let through by the solo.
func (f *FuncGen) Audible(i int) bool { return f.solo < 0 || f.solo == i }

// Wave is oscillator i's waveform.
func (f *FuncGen) Wave(i int) int { return f.osc[i].wave }

// Freq is oscillator i's frequency in Hz.
func (f *FuncGen) Freq(i int) float64 { return f.osc[i].freq }

// Amp is oscillator i's amplitude.
func (f *FuncGen) Amp(i int) float64 { return f.osc[i].amp }

// SampleRate is the rate the generator synthesizes at.
func (f *FuncGen) SampleRate() int { return f.sr }

// Waveform is a periodic generator wave kind at phase ph in radians, −1..1:
// the shape the rack's signal is made of, for a reader that evaluates a
// generator at a time of its own rather than running it (GenVoice).
func Waveform(kind int, ph float64) float64 {
	if ph < 0 || ph >= 2*math.Pi {
		// The oscillators keep their phase in a turn; math.Mod is slow in a
		// browser, where it is no instruction, and is only for the rest.
		ph = math.Mod(ph, 2*math.Pi)
		if ph < 0 {
			ph += 2 * math.Pi
		}
	}
	switch kind {
	case WaveTriangle:
		return 2 / math.Pi * math.Asin(math.Sin(ph))
	case WaveSquare:
		if math.Sin(ph) >= 0 {
			return 1
		}
		return -1
	case WaveSaw:
		return ph/math.Pi - 1
	default: // sine
		return math.Sin(ph)
	}
}

// envelope is the level the envelope's knobs give now, 1 while it is off.
func (o *osc) envelope() float64 {
	if !o.envOn {
		return 1
	}
	return EnvAt(o.envT, o.atk, o.dcy)
}

// step runs the oscillator forward one sample at rate sr, envelope and all,
// and returns its value.
func (o *osc) step(sr float64) float64 {
	o.started = true
	v := o.raw(sr)
	if o.was != nil {
		o.was.freq, o.was.amp = o.freq, o.amp
		v += (o.was.raw(sr) - v) * o.left
		if o.left *= 1 - genGlide; o.left < 1e-4 {
			o.was = nil
		}
	}
	playing := 1.0
	if o.off {
		playing = 0
	}
	v *= o.heardOn.Next(playing, genGlide)
	if o.envOn || o.slip != 0 {
		v *= o.envelope() + o.slip
		if o.slip *= 1 - genGlide; math.Abs(o.slip) < 1e-5 {
			o.slip = 0
		}
	}
	if o.envOn {
		o.envT += 1 / sr
		if p := o.atk + o.dcy; p > 0 && o.envT >= p {
			o.envT -= p
		}
	}
	return v
}

// raw is the oscillator's next sample before its envelope.
func (o *osc) raw(sr float64) float64 {
	if sig, ok := WaveStim(o.wave); ok {
		// A stimulus runs at its own rate; the frequency knob is not its pitch.
		return o.stim.stimMono(sig, sr) * o.amp
	}
	if o.wave == WaveLFSR {
		// Shift-register noise, the Complex Sound Generator way: a 15-bit
		// LFSR clocked at 32× the frequency knob and HELD between clocks, so
		// the knob audibly tunes the noise from rumble to hiss.
		if o.lfsr == 0 {
			o.lfsr = 0x4001
		}
		o.phase += 2 * math.Pi * o.freq * 32 / sr
		for o.phase >= 2*math.Pi {
			o.phase -= 2 * math.Pi
			bit := (o.lfsr ^ (o.lfsr >> 1)) & 1
			o.lfsr = (o.lfsr >> 1) | (bit << 14)
			if o.lfsr&1 == 1 {
				o.nz = 1
			} else {
				o.nz = -1
			}
		}
		return o.nz * o.amp
	}
	v := Waveform(o.wave, o.phase) * o.amp
	o.phase += 2 * math.Pi * o.freq / sr
	if o.phase > 2*math.Pi {
		o.phase -= 2 * math.Pi
	}
	return v
}

// RenderOsc fills dst with oscillator i alone, as its own knobs set it and
// before its out ring: what a probe on that generator's output would show,
// routed anywhere or nowhere. It is drawn from a shadow of the oscillator
// with its own phase, so a scope watching a generator does not move the one
// the rack's signal is made of.
func (f *FuncGen) RenderOsc(i int, dst []float32) {
	o, s := &f.osc[i], &f.shadow[i]
	if s.stim == nil {
		s.stim = newStimGen(0x2545F491 + uint32(i)*0x9E3779B9) //nolint:gosec // i < OscCount
	}
	if s.wave != o.wave {
		s.phase, s.envT = 0, 0
	}
	s.wave, s.freq, s.amp, s.off = o.wave, o.freq, o.amp, o.off
	s.envOn, s.atk, s.dcy = o.envOn, o.atk, o.dcy
	sr := float64(f.sr)
	for k := range dst {
		dst[k] = float32(s.step(sr))
	}
}

// Next runs every oscillator forward one sample, as the bus does for the
// rack's signal, and puts each one's value in out: 0 for one a solo
// silences, which still keeps time.
func (f *FuncGen) Next(out *[OscCount]float64) {
	sr := float64(f.sr)
	for i := range f.osc {
		v := f.osc[i].step(sr)
		audible := 0.0
		if f.Audible(i) {
			audible = 1
		}
		out[i] = v * f.osc[i].heard.Next(audible, genGlide)
	}
}

// SweepPosition reports how far through one pass of the log sweep the first
// oscillator playing it is, 0..1, of those feeds says reach the measurement
// and the solo lets through — what an impulse-response measurement needs to
// know which frequency it is looking at, and when a pass has come round. 0
// when none is: a position that never wraps, which the measurement reads as
// no sweep of ours running.
func (f *FuncGen) SweepPosition(feeds func(i int) bool) float64 {
	for i := range OscCount {
		o := &f.osc[i]
		if feeds(i) && o.wave == WaveSweep && o.amp > 0 && !o.off && f.Audible(i) {
			return o.stim.SweepPosition()
		}
	}
	return 0
}

// Seek puts oscillator i where it would be e samples after its speaker's
// node started: a stimulus at that point of its loop (StimLoop), a periodic
// wave at that phase at its frequency now. The noises have no place to be
// put and carry on. The bus seeks a generator when its node starts, so the
// rack's signal is the one heard (Bus.Restart).
func (f *FuncGen) Seek(i int, e int64) {
	o := &f.osc[i]
	sr := float64(f.sr)
	e = max(e, 0)
	if sig, ok := WaveStim(o.wave); ok {
		o.stim.seek(sig, e, sr)
		return
	}
	if o.wave == WaveLFSR {
		return
	}
	o.phase = math.Mod(2*math.Pi*o.freq*float64(e)/sr, 2*math.Pi)
}
