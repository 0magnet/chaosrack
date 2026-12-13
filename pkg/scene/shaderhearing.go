package scene

import (
	"math"
	"math/rand/v2"

	"github.com/0magnet/chaosrack/pkg/meters"
	"github.com/0magnet/chaosrack/pkg/shader"
)

// shaderWindow is the samples the spectrum rows are measured over: with
// the first 512 bins of it, the rows span 0 to about 11 kHz at 44.1 kHz,
// as Shadertoy's audio does.
const shaderWindow = 2048

// The time constants, in seconds, of the shader measures beside a scene's.
const (
	curvedSlow   = 1.0  // the level a rise in curved time is measured from
	fadeUp       = 2.0  // soundFade rising while there is sound
	fadeDown     = 4.0  // and falling in silence
	intensityUp  = 10.0 // soundIntensity building
	intensityDn  = 5.0  // and easing off
	beatEase     = 0.08 // beatToggle and beatRandom easing to a new value
	spectrumFall = 0.15 // the smooth row falling
	juicedFall   = 0.08 // the juiced row falling
	rawRange     = 70.0 // dB below the recent peak a bin reads 0 at
)

// ShaderHearing measures a sound for a shader's uniforms: a scene's
// measures (listener, beatTracker) grouped in Synesthesia's four bands,
// with the beat's and the song's slower measures and the spectrum and
// waveform as rows. The page and a native rack both hear through it, so
// a shader moves the same on both.
type ShaderHearing struct {
	rate   int
	ls     *listener
	bt     beatTracker
	mono   []float32
	snd    shader.Sound
	slow   float64
	peakDB float64
	toggle float64
	random float64
	last   float64 // the beat count last frame
}

// NewShaderHearing is a ShaderHearing for sound at rate.
func NewShaderHearing(rate int) *ShaderHearing {
	return &ShaderHearing{
		rate: rate, ls: newListener(rate, 0, 0), peakDB: -60,
		snd: shader.Sound{
			Raw: make([]float32, shader.SoundBins), Juiced: make([]float32, shader.SoundBins),
			Smooth: make([]float32, shader.SoundBins), Wave: make([]float32, shader.SoundBins),
		},
	}
}

// Hear takes in the newest dt seconds of the sound, l and r, and returns
// what the uniforms read. The Sound is the hearing's own, changed by the
// next call.
func (h *ShaderHearing) Hear(l, r []float32, dt float64) *shader.Sound {
	s := h.ls.hear(l, r, dt)
	b := h.bt.next(h.ls.takeOnsets(), dt)
	for i := range l {
		h.mono = append(h.mono, (l[i]+r[i])/2)
	}
	h.mono = h.mono[max(len(h.mono)-shaderWindow, 0):]
	o := &h.snd
	if len(s.Bands) < 8 || dt <= 0 {
		return o
	}
	o.Level, o.Hits, o.Time = s.Level, s.Hit, s.Clock
	o.Presence = follow(o.Presence, s.Level, dt, presenceUp, presenceDn)
	for i := range o.Bands {
		lo, hi := 2*i, 2*i+1
		bd := &o.Bands[i]
		bd.Level = max(s.Bands[lo], s.Bands[hi])
		bd.Hits = max(s.Hits[lo], s.Hits[hi])
		bd.Presence = max(s.Presence[lo], s.Presence[hi])
		bd.Time += dt * bd.Level
	}
	h.slow = follow(h.slow, s.Level, dt, curvedSlow, curvedSlow)
	o.CurvedTime += dt * (0.5*s.Level + 6*max(s.Level-h.slow, 0))
	sounding := 0.0
	if s.Level > 0.02 {
		sounding = 1
	}
	o.Fade = follow(o.Fade, sounding, dt, fadeUp, fadeDown)
	busy := min(o.Presence*(0.6+0.8*max(o.Hits, o.Bands[0].Hits)), 1)
	o.Intensity = follow(o.Intensity, busy, dt, intensityUp, intensityDn)

	o.BPM, o.BeatConfidence, o.BeatTime, o.BeatOn = b.BPM, b.Confidence, b.Count, b.On
	whole := math.Floor(b.Count)
	o.BeatTwitch = whole + smoothstep(0, 0.25, b.Count-whole)
	if whole != math.Floor(h.last) {
		h.toggle = 1 - h.toggle
		h.random = rand.Float64() //nolint:gosec // a look, not a secret
	}
	h.last = b.Count
	o.BeatToggle = follow(o.BeatToggle, h.toggle, dt, beatEase, beatEase)
	o.BeatRandom = follow(o.BeatRandom, h.random, dt, beatEase, beatEase)
	h.rows(dt)
	return o
}

func smoothstep(a, b, x float64) float64 {
	t := min(max((x-a)/(b-a), 0), 1)
	return t * t * (3 - 2*t)
}

// rows measures the spectrum and waveform rows.
func (h *ShaderHearing) rows(dt float64) {
	o := &h.snd
	n := shader.SoundBins
	if len(h.mono) < shaderWindow {
		return
	}
	m, _ := meters.ComputeFFTMagsPair(h.mono, h.mono)
	db := make([]float64, n)
	top := -200.0
	for i := range n {
		db[i] = 20 * math.Log10(m[i]+1e-9)
		top = max(top, db[i])
	}
	h.peakDB = max(top, h.peakDB-dt*6)
	fall := func(v float32, x float64, tau float64) float32 {
		if x >= float64(v) {
			return float32(x)
		}
		return float32(float64(v) + (x-float64(v))*(1-math.Exp(-dt/tau)))
	}
	for i := range n {
		raw := min(max((db[i]-(h.peakDB-rawRange))/rawRange, 0), 1)
		o.Raw[i] = float32(raw)
		o.Smooth[i] = fall(o.Smooth[i], raw, spectrumFall)
	}
	// Juiced: log frequency from 30 Hz to the window's top, each bin's
	// loudest, three bins averaged, highs lifted, falling slowly.
	nyq := float64(h.rate) / 2
	top2 := float64(n) / float64(shaderWindow/2) * nyq
	lo, hi := math.Log(30), math.Log(top2)
	for i := range n {
		f0 := math.Exp(lo + (hi-lo)*float64(i)/float64(n))
		f1 := math.Exp(lo + (hi-lo)*float64(i+1)/float64(n))
		a := int(f0 / top2 * float64(n))
		z := max(int(f1/top2*float64(n)), a+1)
		v := 0.0
		for k := max(a-1, 0); k <= min(z, n-1); k++ {
			v = max(v, float64(o.Raw[k]))
		}
		v = min(v*(0.8+0.5*float64(i)/float64(n)), 1)
		o.Juiced[i] = fall(o.Juiced[i], v, juicedFall)
	}
	for i := range n {
		o.Wave[i] = float32(min(max(0.5+0.5*float64(h.mono[shaderWindow-n+i]), 0), 1))
	}
}
