package drumkit

import "math"

// Render is one hit of note as p is set, sr samples a second, at full
// velocity and before the level: the samples from the strike until it has
// rung out. It is nil for a note the kit does not have.
func Render(note int, p Params, sr int) []float32 {
	h, ok := gm[note]
	if !ok || sr <= 0 {
		return nil
	}
	g := h.Group()
	k := math.Pow(2, p.Tune[g]/12)
	d := h.Decay * min(max(p.Decay[g], DecMin), DecMax)
	fs := float64(sr)
	tail := 0.02
	if h.Voice == Clap {
		tail = 0.05 // the claps before the tail
	}
	out := make([]float32, int((d+tail)*fs))
	v := newVoiceRender(h, k, d, fs)
	for i := range out {
		out[i] = float32(v.next(float64(i) / fs))
	}
	return out
}

// fall is a gain falling from peak to a thousandth of it over d seconds, t
// seconds after the strike, as Web Audio's exponential ramp to 0.001 falls.
func fall(peak, t, d float64) float64 {
	if t >= d {
		return 0
	}
	return peak * math.Pow(0.001, t/d)
}

// noise is a 15-bit shift register clocked once a sample, the Complex Sound
// Generator's noise and the Matrix's.
type noise struct{ lfsr uint32 }

func (n *noise) next() float64 {
	bit := (n.lfsr ^ (n.lfsr >> 1)) & 1
	n.lfsr = (n.lfsr >> 1) | (bit << 14)
	if n.lfsr&1 == 1 {
		return 1
	}
	return -1
}

// biquad is a second-order filter, its coefficients as the Audio EQ
// Cookbook (R. Bristow-Johnson) gives them, which Web Audio's
// BiquadFilterNode also uses.
type biquad struct {
	b0, b1, b2, a1, a2 float64
	x1, x2, y1, y2     float64
}

func (h *biquad) next(x float64) float64 {
	y := h.b0*x + h.b1*h.x1 + h.b2*h.x2 - h.a1*h.y1 - h.a2*h.y2
	h.x2, h.x1, h.y2, h.y1 = h.x1, x, h.y1, y
	return y
}

// highpass is a highpass at hz, at Web Audio's default Q of 1 dB.
func highpass(hz, fs float64) biquad {
	w := 2 * math.Pi * min(hz, fs*0.45) / fs
	cw, alpha := math.Cos(w), math.Sin(w)/(2*math.Pow(10, 1.0/20))
	a0 := 1 + alpha
	return biquad{b0: (1 + cw) / 2 / a0, b1: -(1 + cw) / a0, b2: (1 + cw) / 2 / a0,
		a1: -2 * cw / a0, a2: (1 - alpha) / a0}
}

// bandpass is a bandpass at hz of quality q.
func bandpass(hz, q, fs float64) biquad {
	w := 2 * math.Pi * min(hz, fs*0.45) / fs
	cw, alpha := math.Cos(w), math.Sin(w)/(2*q)
	a0 := 1 + alpha
	return biquad{b0: alpha / a0, b2: -alpha / a0, a1: -2 * cw / a0, a2: (1 - alpha) / a0}
}

// metalHz are the six square waves of the Roland TR-808's cymbal and hat,
// in hertz, which beat into a metal sound no single tone has.
var metalHz = [6]float64{205.3, 304.4, 369.6, 522.7, 540, 800}

// voiceRender makes one hit a sample at a time.
type voiceRender struct {
	h      Hit
	k, d   float64
	fs     float64
	nz     noise
	f1, f2 biquad
	ph     [6]float64
}

func newVoiceRender(h Hit, k, d, fs float64) *voiceRender {
	v := &voiceRender{h: h, k: k, d: d, fs: fs, nz: noise{lfsr: 0x4001}}
	hz := h.Hz * k
	switch h.Voice {
	case Snare:
		v.f1 = highpass(1200*k, fs)
	case Rim:
		v.f1 = bandpass(hz, 3, fs)
	case Clap:
		v.f1 = bandpass(hz, 1.5, fs)
	case Tom:
		v.f1 = bandpass(hz*4, 1, fs)
	case HatClosed, HatPedal, HatOpen, Crash, Splash, Tambourine, Shaker:
		v.f1 = highpass(hz, fs)
	case China:
		v.f1 = highpass(hz, fs)
		v.f2 = bandpass(hz*1.3, 2, fs)
	case Ride:
		v.f1 = highpass(hz, fs)
		v.f2 = highpass(hz*0.8, fs)
	case Bell:
		v.f1 = bandpass(hz, 2, fs)
	case Cowbell:
		v.f1 = bandpass(hz*2, 1.5, fs)
	}
	return v
}

// tone turns oscillator i at hz and is its phase, 0..1.
func (v *voiceRender) tone(i int, hz float64) float64 {
	p := v.ph[i]
	v.ph[i] = math.Mod(p+hz/v.fs, 1)
	return p
}

func sine(p float64) float64 { return math.Sin(2 * math.Pi * p) }

func square(p float64) float64 {
	if p < 0.5 {
		return 1
	}
	return -1
}

func triangle(p float64) float64 { return 1 - 4*math.Abs(p-0.5) }

// metal is the six squares at k times their pitch, summed.
func (v *voiceRender) metal(k float64) float64 {
	s := 0.0
	for i, hz := range metalHz {
		s += square(v.tone(i, hz*k))
	}
	return s / 6
}

// sweep is a pitch gliding exponentially from a to b over dur seconds.
func sweep(t, a, b, dur float64) float64 {
	if t >= dur {
		return b
	}
	return a * math.Pow(b/a, t/dur)
}

// next is the hit's sample t seconds after the strike.
func (v *voiceRender) next(t float64) float64 {
	h, k, d := v.h, v.k, v.d
	hz := h.Hz * k
	switch h.Voice {
	case Kick:
		// The sweep is the drum: held at one pitch this is an organ note.
		s := sine(v.tone(0, sweep(t, hz, hz*0.3, 0.05)))
		click := 0.0
		if t < 0.002 {
			click = 0.3 * v.nz.next()
		}
		return fall(0.9, t, d)*s + click
	case Snare:
		head := 0.4 * triangle(v.tone(0, hz))
		return fall(0.7, t, d) * (v.f1.next(v.nz.next()) + head)
	case Rim:
		s := 1.4*v.f1.next(v.nz.next()) + 0.5*triangle(v.tone(0, hz*0.28))
		return fall(0.6, t, d) * s
	case Clap:
		// Three hands a hundredth of a second apart, then the room.
		g := 0.0
		for _, at := range []float64{0, 0.011, 0.022} {
			if t >= at && t < at+0.03 {
				g = max(g, 0.9*math.Exp(-(t-at)/0.006))
			}
		}
		if t >= 0.03 {
			g = max(g, fall(0.5, t-0.03, d))
		}
		return 2 * g * v.f1.next(v.nz.next())
	case Tom:
		s := sine(v.tone(0, sweep(t, hz*1.5, hz, 0.06)))
		skin := fall(0.6, t, 0.03) * v.f1.next(v.nz.next())
		return fall(0.85, t, d)*s + skin
	case HatClosed:
		return fall(0.35, t, d) * v.f1.next(v.nz.next())
	case HatPedal, HatOpen:
		return fall(0.3, t, d) * v.f1.next(v.nz.next())
	case Crash:
		return fall(0.25, t, d) * v.f1.next(v.nz.next())
	case Splash:
		return fall(0.3, t, d) * v.f1.next(v.nz.next())
	case China:
		n := v.nz.next()
		return fall(0.3, t, d) * (0.6*v.f1.next(n) + 1.5*v.f2.next(n))
	case Ride:
		return fall(0.22, t, d) * (v.f1.next(v.metal(k)) + 0.25*v.f2.next(v.nz.next()))
	case Bell:
		return fall(0.5, t, d) * v.f1.next(v.metal(k*2))
	case Cowbell:
		s := 0.5*square(v.tone(0, hz)) + 0.5*square(v.tone(1, hz*1.48))
		g := fall(0.5, t, d)
		if t < 0.015 {
			g = 0.9 - (0.9-g)*t/0.015
		}
		return g * v.f1.next(s)
	case Tambourine:
		// The jingles: the noise struck again every 14 ms as they settle.
		j := 0.5 + 0.5*math.Exp(-math.Mod(t, 0.014)/0.004)
		return fall(0.35, t, d) * j * v.f1.next(v.nz.next())
	case Shaker:
		g := fall(0.3, t, d)
		if t < 0.01 {
			g *= t / 0.01
		}
		return g * v.f1.next(v.nz.next())
	case Clave:
		return fall(0.7, t, d) * sine(v.tone(0, hz))
	case Triangle:
		s := 0.5*sine(v.tone(0, hz)) + 0.3*sine(v.tone(1, hz*2.76)) + 0.2*sine(v.tone(2, hz*5.4))
		return fall(0.45, t, d) * s
	}
	return 0
}
