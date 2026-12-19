package audiosrc

// GenVoice is one generator as its knobs set it, for a reader that evaluates
// it at times of its own instead of running it: the Graphic Artist draws a
// generator patched in place of one of its oscillators this way.
type GenVoice struct {
	Wave int     // a Wave* constant
	Freq float64 // Hz
	Amp  float64 // its level, 0..1
	On   bool    // switched on (SetOn)
	// EnvOn is whether its envelope repeats (SetEnv), Atk and Dcy the rise
	// and fall in seconds, and EnvT how far into it the generator is now.
	EnvOn          bool
	Atk, Dcy, EnvT float64
}

// Voice is oscillator i as its knobs set it now.
func (f *FuncGen) Voice(i int) GenVoice {
	o := &f.osc[i]
	return GenVoice{Wave: o.wave, Freq: o.freq, Amp: o.amp, On: !o.off, EnvOn: o.envOn, Atk: o.atk, Dcy: o.dcy, EnvT: o.envT}
}

// Periodic reports whether the voice's wave is a function of its phase. The
// noises and the stimuli are not, and At reads them as silence.
func (v GenVoice) Periodic() bool {
	return v.Wave == WaveSine || v.Wave == WaveTriangle || v.Wave == WaveSquare || v.Wave == WaveSaw
}

// At is the voice's value at phase ph in radians, t seconds from now: its
// wave at its level, shaped by its envelope.
func (v GenVoice) At(ph, t float64) float64 {
	if !v.On || !v.Periodic() {
		return 0
	}
	x := Waveform(v.Wave, ph) * v.Amp
	if v.EnvOn {
		x *= EnvAt(v.EnvT+t, v.Atk, v.Dcy)
	}
	return x
}
