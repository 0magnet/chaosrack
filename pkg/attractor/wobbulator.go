package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The FVF harmonic wobbulator, one of the Effects bay's (effects.go): its
// knobs and its signal processing. It is a software analog of the
// Frequency→Voltage→Frequency converter with balanced modulator designed at
// bunkerofdoom.com, from the 0magnet/FVF prototype. The page's speakers have
// it in a worklet (fvf_js.go).
//
// Signal flow per sample: crude zero-crossing pitch track (f_in) → clamp(
// gain·f_in + offset, fmin, fmax) = carrier freq → carrier oscillator
// (pulse / square / ÷2 sub) → ring or AM modulation by the original audio.

const (
	fvfPitchFloor = 40.0
	fvfPitchCeil  = 3000.0
)

// Wobbulator is the FVF harmonic wobbulator's knobs and switches.
type Wobbulator struct {
	gain   float32 // f_out = gain·f_in + offset
	offset float32 // Hz floor / transposition
	fMin   float32 // Hz; carrier never stops (V/F can't do 0 Hz)
	fMax   float32 // Hz ceiling
	duty   float32 // pulse duty (brightness)
	mix    float32 // 0 = dry .. 1 = fully processed
	glide  float32 // pitch smoothing (low = snappy/glitchy = faithful)
	wave   int     // 0 square, 1 pulse, 2 sub (÷2)
	mod    int     // 0 ring, 1 AM
	bypass bool    // true = pass raw input through (FX switch off)
}

// NewWobbulator is a wobbulator at the page's defaults.
func NewWobbulator() *Wobbulator {
	return &Wobbulator{gain: 1, fMin: 30, fMax: 6000, duty: 0.12, mix: 1, glide: 0.25, wave: 1}
}

// wobbulatorKnobs are its knobs' names and ranges.
var wobbulatorKnobs = []ModelKnob{
	modelKnob("fvf-gain", "gain", 1, 0.01, 20, 0.01),
	modelKnob("fvf-offset", "offset", 0, 0, 4000, 10),
	modelKnob("fvf-fmin", "fmin", 30, 10, 2000, 10),
	modelKnob("fvf-fmax", "fmax", 6000, 500, 12000, 50),
	modelKnob("fvf-duty", "duty", 0.12, 0.01, 0.5, 0.01),
	modelKnob("fvf-mix", "mix", 1, 0, 1, 0.01),
	modelKnob("fvf-glide", "glide", 0.25, 0.01, 1, 0.01),
}

// WobbulatorParams are the knobs of it a route of the Mod matrix can turn.
func WobbulatorParams() (out []ModelParam) {
	for _, k := range wobbulatorKnobs {
		out = append(out, ModelParam{k.ID, k.Label})
	}
	return out
}

// WobbulatorKnobs are the wobbulator's knobs and selectors, by the page's ids.
var WobbulatorKnobs = []string{"fvf-gain", "fvf-offset", "fvf-fmin", "fvf-fmax", "fvf-duty", "fvf-mix", "fvf-glide", "fvf-wave", "fvf-mod"}

// knob is what knob id sets, or nil.
func (w *Wobbulator) knob(id string) *float32 {
	switch id {
	case "fvf-gain":
		return &w.gain
	case "fvf-offset":
		return &w.offset
	case "fvf-fmin":
		return &w.fMin
	case "fvf-fmax":
		return &w.fMax
	case "fvf-duty":
		return &w.duty
	case "fvf-mix":
		return &w.mix
	case "fvf-glide":
		return &w.glide
	}
	return nil
}

// Set turns knob id to v, reporting whether the wobbulator has it.
func (w *Wobbulator) Set(id string, v float32) bool {
	if k := w.knob(id); k != nil {
		*k = v
		return true
	}
	switch id {
	case "fvf-wave":
		w.wave = int(v + 0.5)
	case "fvf-mod":
		w.mod = int(v + 0.5)
	default:
		return false
	}
	return true
}

// Bypassed reports whether the FX switch is off: the input passes as it is.
func (w *Wobbulator) Bypassed() bool { return w.bypass }

// SetBypass throws the FX switch: off passes the input through.
func (w *Wobbulator) SetBypass(b bool) { w.bypass = b }

// FVFProcessor is one stream through the wobbulator: its pitch track and
// its carrier's phase. It reads the wobbulator's knobs each sample, so they
// adjust it in real time.
type FVFProcessor struct {
	w                 *Wobbulator
	sampleRate        float64
	lastPos           bool
	sinceCross        int
	fIn, phase, subPh float64
	// amount is MIX as it glides there, 0 while FX is off, and share how much
	// of the way a sample covers.
	amount keysynth.LevelGlide
	share  float64
}

// Processor is a fresh stream through w at sample rate sr.
func (w *Wobbulator) Processor(sr float64) *FVFProcessor {
	return &FVFProcessor{w: w, sampleRate: sr, share: keysynth.LevelGlideShare(sr, keysynth.LevelGlideSeconds)}
}

// Process is one sample through the wobbulator.
func (p *FVFProcessor) Process(x float32) float32 {
	w := p.w
	// With FX off the sound passes as it is, wherever MIX is.
	amount := float64(w.mix)
	if w.bypass {
		amount = 0
	}
	if amount = p.amount.Next(amount, p.share); amount == 0 && w.bypass {
		return x
	}
	xf := float64(x)

	// Limiter + F/V as a zero-crossing pitch tracker (deliberately crude —
	// the wobble and octave jumps are the character).
	pos := xf >= 0
	p.sinceCross++
	if pos && !p.lastPos && p.sinceCross > 1 {
		f := p.sampleRate / float64(p.sinceCross)
		if f >= fvfPitchFloor && f <= fvfPitchCeil {
			p.fIn += float64(w.glide) * (f - p.fIn)
		}
		p.sinceCross = 0
	}
	p.lastPos = pos

	// gain·f + offset, clamped so the carrier never dies.
	fOut := float64(w.gain)*p.fIn + float64(w.offset)
	if fOut < float64(w.fMin) {
		fOut = float64(w.fMin)
	}
	if fOut > float64(w.fMax) {
		fOut = float64(w.fMax)
	}

	p.phase += fOut / p.sampleRate
	if p.phase >= 1 {
		p.phase -= math.Floor(p.phase)
	}
	p.subPh += (fOut * 0.5) / p.sampleRate
	if p.subPh >= 1 {
		p.subPh -= math.Floor(p.subPh)
	}

	var carrier float64
	switch w.wave {
	case 1: // variable-duty pulse (bright, harmonic-rich)
		duty := float64(w.duty)
		if duty < 0.001 {
			duty = 0.001
		} else if duty > 0.5 {
			duty = 0.5
		}
		if p.phase < duty {
			carrier = 1
		} else {
			carrier = -1
		}
	case 2: // ÷2 sub-octave square
		if p.subPh < 0.5 {
			carrier = 1
		} else {
			carrier = -1
		}
	default: // 50% square
		if p.phase < 0.5 {
			carrier = 1
		} else {
			carrier = -1
		}
	}

	var wet float64
	if w.mod == 1 { // AM / balanced
		wet = xf * (1 + carrier) * 0.5
	} else { // ring (four-quadrant)
		wet = xf * carrier
	}
	return float32(xf + amount*(wet-xf)) // no louder than x
}
