package hearing

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/meters"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/soundfeature"
)

// window is how many samples a sound is measured over, the window the Mod
// matrix measures over (rackhost's colorFFT).
const window = 1024

const bands = soundfeature.BandCount

// The time constants, in seconds, of a sound's measures.
const (
	hitBase     = 0.10 // the level a rise is measured from
	hitFall     = 0.12 // how fast a hit dies away
	hitPeak     = 3.0  // how long a loud onset keeps quieter ones small
	hitRest     = 0.08 // how soon a band can hit again
	hitFloor    = 0.25 // the share of the peak onset that counts as a hit
	presenceUp  = 1.5
	presenceDn  = 4.0
	relativeAvg = 6.0
	spectrumPk  = 30.0
)

// Listener measures one sound, frame by frame.
type Listener struct {
	rate      int
	spectrum  int
	wave      int
	heard     [2][]float32
	bands     soundfeature.BandFollow
	levelPeak float32
	level     float32
	base      [bands]float64
	hitPk     [bands]float64
	hitPkAll  float64
	hits      [bands]float64
	hitAll    float64
	rest      [bands]float64
	restAll   float64
	baseAll   float64
	presence  [bands]float64
	avg       [bands]float64
	clock     float64
	clocks    [bands]float64
	specPeak  float64
	primed    bool // the onset baselines start from the first window heard
	// fluxTail is the newest samples, in mono, not yet measured for the beat;
	// fluxLog each band's log energy at the last hop; onsets the onset
	// strengths measured since the player last took them, one per fluxHop.
	fluxTail   []float32
	fluxLog    [bands]float64
	fluxPrimed bool
	onsets     []float64
}

// NewListener is a Listener for sound at rate that measures the spectrum
// and the waveform at spectrum and wave values, none at 0.
func NewListener(rate, spectrum, wave int) *Listener {
	return &Listener{rate: rate, spectrum: spectrum, wave: wave}
}

// Hear takes in the newest dt seconds of the sound, l and r, and returns
// what it is doing now.
func (ls *Listener) Hear(l, r []float32, dt float64) scenekit.Sound {
	for i, s := range [][]float32{l, r} {
		ls.heard[i] = append(ls.heard[i], s...)
		ls.heard[i] = ls.heard[i][max(len(ls.heard[i])-window, 0):]
	}
	ls.measureFlux(l, r)
	s := scenekit.Sound{
		Bands: make([]float64, bands), L: make([]float64, bands), R: make([]float64, bands),
		Hits: make([]float64, bands), Presence: make([]float64, bands),
		Relative: make([]float64, bands), Clocks: make([]float64, bands),
	}
	if len(ls.heard[0]) < window || dt <= 0 {
		return s
	}
	k := soundfeature.FollowFrames(dt)
	ml, mr := meters.ComputeFFTMagsPair(ls.heard[0], ls.heard[1])
	bl, br := soundfeature.BandEnergies(ml, ls.rate), soundfeature.BandEnergies(mr, ls.rate)
	raw := make([]float32, bands)
	var all float32
	for i := range raw {
		raw[i] = (bl[i] + br[i]) / 2
		all += raw[i]
	}
	ls.bands.Store("L", bl, k)
	ls.bands.Store("R", br, k)
	ls.bands.Store("mono", raw, k)
	ls.level = soundfeature.Smooth(ls.level, soundfeature.Norm(&ls.levelPeak, all, k), k)
	s.Level = float64(ls.level)
	if !ls.primed {
		// The first full window: rising from silence to it is not an onset,
		// and counting it would dwarf every real one for seconds.
		for b := range bands {
			ls.base[b] = math.Log1p(float64(raw[b]) * 1000)
		}
		ls.baseAll = math.Log1p(float64(all) * 1000)
		ls.primed = true
	}
	one := make([]float32, bands)
	for b := range bands {
		clear(one)
		one[b] = 1
		s.Bands[b] = float64(ls.bands.Value("mono", one))
		s.L[b] = float64(ls.bands.Value("L", one))
		s.R[b] = float64(ls.bands.Value("R", one))
		x := float64(raw[b])
		ls.hitBand(b, x, dt)
		s.Hits[b] = ls.hits[b]
		ls.presence[b] = follow(ls.presence[b], s.Bands[b], dt, presenceUp, presenceDn)
		s.Presence[b] = ls.presence[b]
		if ls.avg[b] == 0 {
			ls.avg[b] = x
		}
		ls.avg[b] = follow(ls.avg[b], x, dt, relativeAvg, relativeAvg)
		if ls.avg[b] > 1e-9 {
			s.Relative[b] = min(x/ls.avg[b], 4)
		}
		ls.clocks[b] += dt * s.Bands[b]
		s.Clocks[b] = ls.clocks[b]
	}
	s.Hit = ls.hitWhole(float64(all), dt)
	ls.clock += dt * s.Level
	s.Clock = ls.clock
	if ls.spectrum > 0 {
		s.Spectrum = ls.spectrumOf(ml, mr, dt)
	}
	if ls.wave > 0 {
		s.Wave = waveOf(ls.heard[0], ls.heard[1], ls.wave)
	}
	return s
}

// hitBand follows band b's onsets, x its energy now: how far its log
// energy rose above its recent level.
func (ls *Listener) hitBand(b int, x, dt float64) {
	o := onsetOf(&ls.base[b], x, dt)
	ls.hits[b], ls.hitPk[b], ls.rest[b] = hitFrom(ls.hits[b], ls.hitPk[b], ls.rest[b], o, dt)
}

func (ls *Listener) hitWhole(x, dt float64) float64 {
	o := onsetOf(&ls.baseAll, x, dt)
	ls.hitAll, ls.hitPkAll, ls.restAll = hitFrom(ls.hitAll, ls.hitPkAll, ls.restAll, o, dt)
	return ls.hitAll
}

// onsetOf is how far x's log rose above base, which then follows it.
func onsetOf(base *float64, x, dt float64) float64 {
	lx := math.Log1p(x * 1000)
	o := max(lx-*base, 0)
	*base = follow(*base, lx, dt, hitBase, hitBase)
	return o
}

// hitFrom moves a hit on by an onset o: a hit jumps to the onset's share of
// the recent peak onset when it is a clear one and the band has rested,
// and dies away otherwise.
func hitFrom(hit, peak, rest, o, dt float64) (float64, float64, float64) {
	peak = max(o, peak*math.Exp(-dt/hitPeak))
	hit *= math.Exp(-dt / hitFall)
	rest = max(rest-dt, 0)
	if peak > 1e-6 && rest == 0 {
		if v := o / peak; v > hitFloor && v > hit {
			hit, rest = v, hitRest
		}
	}
	return hit, peak, rest
}

// follow moves v toward x over dt, with time constant up when rising and
// down when falling.
func follow(v, x, dt, up, down float64) float64 {
	tau := down
	if x > v {
		tau = up
	}
	return v + (x-v)*(1-math.Exp(-dt/tau))
}

// spectrumOf is the spectrum in n log spaced bins from 30 Hz, each its
// loudest bin, against the recent peak.
func (ls *Listener) spectrumOf(ml, mr []float64, dt float64) []float64 {
	n := ls.spectrum
	out := make([]float64, n)
	nyq := float64(ls.rate) / 2
	lo, hi := math.Log(30), math.Log(nyq)
	for i := range ml {
		f := float64(i) / float64(len(ml)) * nyq
		if f < 30 {
			continue
		}
		b := min(int((math.Log(f)-lo)/(hi-lo)*float64(n)), n-1)
		out[b] = max(out[b], (ml[i]+mr[i])/2)
	}
	top := 0.0
	for _, v := range out {
		top = max(top, v)
	}
	ls.specPeak = max(top, ls.specPeak*math.Exp(-dt/spectrumPk))
	if ls.specPeak > 1e-9 {
		for i := range out {
			out[i] /= ls.specPeak
		}
	}
	return out
}

// waveOf is the window's mono waveform in n points.
func waveOf(l, r []float32, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		j := i * len(l) / n
		out[i] = float64(l[j]+r[j]) / 2
	}
	return out
}

// measureFlux takes in a frame's samples and measures the beat's onset
// strength every fluxHop samples, whatever the frame rate: the rise of each
// band's log energy since the last hop, summed. A frame rate's 33 ms or a
// live page's uneven frames would otherwise blur where each onset is.
func (ls *Listener) measureFlux(l, r []float32) {
	for i := range l {
		ls.fluxTail = append(ls.fluxTail, (l[i]+r[i])/2)
	}
	hop := ls.rate / beatRate
	for len(ls.fluxTail) >= window {
		m, _ := meters.ComputeFFTMagsPair(ls.fluxTail[:window], ls.fluxTail[:window])
		var flux float64
		for b, e := range soundfeature.BandEnergies(m, ls.rate) {
			lg := math.Log1p(float64(e) * 1000)
			if ls.fluxPrimed {
				flux += max(lg-ls.fluxLog[b], 0)
			}
			ls.fluxLog[b] = lg
		}
		ls.fluxPrimed = true
		ls.onsets = append(ls.onsets, flux)
		ls.fluxTail = ls.fluxTail[hop:]
	}
}

// TakeOnsets are the onset strengths measured since the last take.
func (ls *Listener) TakeOnsets() []float64 {
	o := ls.onsets
	ls.onsets = nil
	return o
}

// Level is the whole sound's level as last heard, 0 to 1.
func (ls *Listener) Level() float64 { return float64(ls.level) }
