package effectchain

import "math"

const (
	vocoderBands      = 16
	vocoderLow        = 110.0  // the lowest band's hertz
	vocoderHigh       = 7600.0 // the highest band's
	vocoderSharpness  = 5.0    // a band's hertz over its width
	vocoderFadeIn     = 0.02   // seconds the Keys take to stand in for the chord
	vocoderKeysLeast  = 1e-4   // the loudness under which the Keys are silent
	vocoderKeysHeld   = 0.3    // seconds they are remembered
	vocoderCarrierRMS = 0.25   // what the carrier is brought to
)

// vocoder says the sound with the Keys: how loud the sound is in each of its
// bands is how loud the Keys are there. While the Keys are silent the chord
// last held stands in for them, as sawtooths.
type vocoder struct {
	heard, left, right [vocoderBands]band
	loud               [vocoderBands]float64
	saws               [ChordSize]float64
	keysFall           float64
	keysPeak, keysIn   float64
	power              float64
	step               float64
}

// band is two bandpass filters in a row, for one side.
type band struct {
	in, pole1, pole2 float64
	x1, x2, y1, y2   float64
	z1, z2           float64
}

func newVocoder(rate float64) *vocoder {
	v := &vocoder{keysFall: math.Exp(-1 / (vocoderKeysHeld * rate)), step: 1 / (vocoderFadeIn * rate)}
	top := min(vocoderHigh, 0.4*rate)
	for i := range vocoderBands {
		hz := vocoderLow * math.Pow(top/vocoderLow, float64(i)/(vocoderBands-1))
		v.heard[i].tune(hz, rate)
		v.left[i].tune(hz, rate)
		v.right[i].tune(hz, rate)
	}
	return v
}

// tune puts the band at hz (the constant peak bandpass of Robert
// Bristow-Johnson, Cookbook formulae for audio EQ biquad filter coefficients).
func (f *band) tune(hz, rate float64) {
	w := turn * hz / rate
	alpha := math.Sin(w) / (2 * vocoderSharpness)
	f.in = alpha / (1 + alpha)
	f.pole1 = 2 * math.Cos(w) / (1 + alpha)
	f.pole2 = -(1 - alpha) / (1 + alpha)
}

func (f *band) clear() {
	f.x1 = 0
	f.x2 = 0
	f.y1 = 0
	f.y2 = 0
	f.z1 = 0
	f.z2 = 0
}

func (f *band) next(x float64) float64 {
	y := f.in*(x-f.x2) + f.pole1*f.y1 + f.pole2*f.y2
	f.x2 = f.x1
	f.x1 = x
	z := f.in*(y-f.y2) + f.pole1*f.z1 + f.pole2*f.z2
	f.y2 = f.y1
	f.y1 = y
	f.z2 = f.z1
	f.z1 = z
	return z
}

func (v *vocoder) start(_ *block) {
	for i := range vocoderBands {
		v.heard[i].clear()
		v.left[i].clear()
		v.right[i].clear()
	}
	clear(v.loud[:])
	v.keysPeak = 0
	v.keysIn = 0
	v.power = 0
}

func (v *vocoder) run(b *block) {
	share := 1 - math.Exp(-1/(max(b.now[VocoderResponse], 0.001)*b.rate))
	for i := range b.n {
		x := (b.l[i] + b.r[i]) / 2
		saw := v.sawNext(b)
		kl := b.keys[0][i]
		kr := b.keys[1][i]
		v.keysPeak = max(math.Abs(kl), math.Abs(kr), v.keysPeak*v.keysFall)
		if v.keysPeak > vocoderKeysLeast {
			v.keysIn = min(1, v.keysIn+v.step)
		} else {
			v.keysIn = max(0, v.keysIn-v.step)
		}
		keys := v.keysIn / max(v.keysPeak, vocoderKeysLeast)
		kl = kl*keys + saw*(1-v.keysIn)
		kr = kr*keys + saw*(1-v.keysIn)
		v.power += ((kl*kl+kr*kr)/2 - v.power) * v.step
		gain := vocoderCarrierRMS / math.Sqrt(v.power+1e-4)
		kl *= gain
		kr *= gain
		formant := b.at(VocoderFormant, i)
		l := 0.0
		r := 0.0
		// The bands run from the top down, for the higher ones to be brought up.
		tilt := 1.0
		for k := range vocoderBands {
			v.loud[k] += (math.Abs(v.heard[k].next(x)) - v.loud[k]) * share
			g := v.loudAt(float64(k)-formant) * tilt
			l += v.left[k].next(kl) * g
			r += v.right[k].next(kr) * g
			tilt *= 1.13
		}
		mix := b.at(VocoderMix, i)
		b.l[i] += mix * (14*l - b.l[i])
		b.r[i] += mix * (14*r - b.r[i])
	}
}

// loudAt is how loud the sound is at band k, or between two.
func (v *vocoder) loudAt(k float64) float64 {
	if k <= -1 || k >= vocoderBands {
		return 0
	}
	low := int(math.Floor(k))
	f := k - float64(low)
	y := 0.0
	if low >= 0 {
		y = (1 - f) * v.loud[low]
	}
	if low+1 < vocoderBands {
		y += f * v.loud[low+1]
	}
	return y
}

// sawNext is a sample of the chord as sawtooths, their steps rounded off
// (polyBLEP: Välimäki and Huovilainen, Antialiasing oscillators, 2007).
func (v *vocoder) sawNext(b *block) float64 {
	y := 0.0
	for k := range v.saws {
		step := b.chord[k] / b.rate
		if step <= 0 {
			continue
		}
		p := v.saws[k] + step
		p -= math.Floor(p)
		v.saws[k] = p
		s := 2*p - 1
		if p < step {
			t := p / step
			s -= 2*t - t*t - 1
		} else if p > 1-step {
			t := (p - 1) / step
			s -= t*t + 2*t + 1
		}
		y += s
	}
	return y / ChordSize
}
