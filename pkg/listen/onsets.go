package listen

import (
	"math"
	"sort"
)

// The onset detector hears each band of the spectrum on its own: a hat's
// onset is plain in the top band while a held chord fills the middle, and
// the whole spectrum's flux, or its energy, would bury it there.

// onsetBand is a part of the spectrum onsets are looked for in.
type onsetBand struct {
	name   string
	lo, hi float64 // hertz
}

// onsetBands are the low (kick, bass), the middle (keys, the snare's
// body) and the top (hats, the snare's rattle, attacks).
var onsetBands = [...]onsetBand{{"low", 20, 200}, {"mid", 200, 3000}, {"high", 5000, 20000}}

// The onset detector's transform.
const (
	onsetFrame = 1024
	onsetHop   = 128
)

// onsetFlux is the spectral flux of x in each band, its rise in log
// magnitude summed over the band's bins, one value a hop; their sum; and the
// hop. Value i is the change into the frame starting at sample i*hop.
func onsetFlux(x []float64, rate int) ([len(onsetBands)][]float64, []float64, int) {
	var bands [len(onsetBands)][]float64
	n, hop := onsetFrame, onsetHop
	if rate < 32000 {
		n, hop = n/2, hop/2
	}
	win := hann(n)
	frames := (len(x)-n)/hop + 1
	if frames < 2 {
		return bands, nil, hop
	}
	var binLo, binHi [len(onsetBands)]int
	for b, ob := range onsetBands {
		binLo[b] = max(int(math.Ceil(ob.lo*float64(n)/float64(rate))), 1)
		binHi[b] = min(int(math.Floor(ob.hi*float64(n)/float64(rate))), n/2-1)
		bands[b] = make([]float64, frames)
	}
	all := make([]float64, frames)
	prev := make([]float64, n/2)
	cur := make([]float64, n/2)
	re, im := make([]float64, n), make([]float64, n)
	for f := range frames {
		for i := range n {
			re[i], im[i] = x[f*hop+i]*win[i], 0
		}
		fft(re, im)
		for k := 1; k < n/2; k++ {
			cur[k] = math.Log1p(1000 * math.Hypot(re[k], im[k]))
		}
		if f > 0 {
			for b := range onsetBands {
				var flux float64
				for k := binLo[b]; k <= binHi[b]; k++ {
					flux += max(cur[k]-prev[k], 0)
				}
				// Per bin, so a wide band does not outweigh a narrow one.
				flux /= float64(max(binHi[b]-binLo[b]+1, 1))
				bands[b][f] = flux
				all[f] += flux
			}
		}
		prev, cur = cur, prev
	}
	return bands, all, hop
}

// onsetsPicked finds the onsets of x: in each band the peaks of its flux
// over an adaptive threshold, each placed on the sample where the band's
// energy rises fastest near it; then those of every band within onsetGap
// of each other are one onset, at the earliest, as strong as the strongest.
func onsetsPicked(x []float64, rate int, start float64) ([]Onset, []float64, int) {
	bands, all, hop := onsetFlux(x, rate)
	type cand struct {
		at, strength float64
		band         string
	}
	var cands []cand
	for b, ob := range onsetBands {
		odf := bands[b]
		if len(odf) < 3 {
			continue
		}
		top := 0.0
		for _, v := range odf {
			top = max(top, v)
		}
		if top <= 0 {
			continue
		}
		xb := bandPassed(x, rate, ob.lo, ob.hi)
		w := max(int(0.1*float64(rate)/float64(hop)), 3)
		for i := 1; i < len(odf)-1; i++ {
			v := odf[i]
			if v < bandFloor*top || v < odf[i-1] || v < odf[i+1] {
				continue
			}
			lo, hi := max(i-w, 0), min(i+w, len(odf)-1)
			local := append([]float64(nil), odf[lo:hi+1]...)
			sort.Float64s(local)
			if v < local[len(local)/2]*1.5+0.02*top {
				continue
			}
			s, rise := onsetRefined(xb, i*hop, hop, onsetFrame, rate)
			if rise < onsetRise {
				continue
			}
			// A sound cut off splashes the spectrum as an onset does, but
			// leaves less behind it than before it.
			if energyAround(xb, s, rate/50, true) < 1.1*energyAround(xb, s, rate/50, false) {
				continue
			}
			// A sound cut off leaves the whole quieter after than before,
			// however its splash sounds in one band.
			if energyAround(x, s, rate/50, true) < 0.5*energyAround(x, s, rate/50, false) {
				continue
			}
			// Too quiet in its band to be heard over the whole.
			if energyAround(xb, s, rate/50, true) < bandAudible*energyAround(x, s, rate/50, true) {
				continue
			}
			cands = append(cands, cand{at: start + float64(s)/float64(rate), strength: v / top, band: ob.name})
		}
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].at < cands[b].at })
	out := []Onset{}
	from := 0.0 // where the group of the last onset began
	for _, c := range cands {
		if n := len(out); n > 0 && c.at-from < onsetGap {
			o := &out[n-1]
			if c.strength > o.Strength {
				o.At, o.Strength = c.at, c.strength
			}
			if !bandIn(o.Bands, c.band) {
				o.Bands = append(o.Bands, c.band)
			}
			continue
		}
		from = c.at
		out = append(out, Onset{At: c.at, Strength: c.strength, Bands: []string{c.band}})
	}
	return out, all, hop
}

// bandFloor is the least flux, of the strongest in its band, an onset has.
const bandFloor = 0.1

// bandAudible is the least share of the whole's energy a band's onset holds
// for it to count: about -40 dB.
const bandAudible = 1e-4

func bandIn(bs []string, b string) bool {
	for _, v := range bs {
		if v == b {
			return true
		}
	}
	return false
}

// bandPassed is x filtered to lo..hi hertz, each edge two second-order
// sections, an edge at or past the ends of the spectrum left open.
func bandPassed(x []float64, rate int, lo, hi float64) []float64 {
	out := append([]float64(nil), x...)
	nyq := float64(rate) / 2
	if lo > 25 {
		for range 2 {
			biquadRun(out, biquadOf(false, lo, float64(rate)))
		}
	}
	if hi < 0.9*nyq {
		for range 2 {
			biquadRun(out, biquadOf(true, hi, float64(rate)))
		}
	}
	return out
}

// biquad is a second-order section's coefficients, a0 divided out.
type biquad struct{ b0, b1, b2, a1, a2 float64 }

// biquadOf is a Butterworth low pass (or high pass) at f hertz (RBJ's
// cookbook, Q = 1/√2).
func biquadOf(low bool, f, rate float64) biquad {
	w := 2 * math.Pi * f / rate
	cw, alpha := math.Cos(w), math.Sin(w)/math.Sqrt2
	a0 := 1 + alpha
	if low {
		return biquad{(1 - cw) / 2 / a0, (1 - cw) / a0, (1 - cw) / 2 / a0, -2 * cw / a0, (1 - alpha) / a0}
	}
	return biquad{(1 + cw) / 2 / a0, -(1 + cw) / a0, (1 + cw) / 2 / a0, -2 * cw / a0, (1 - alpha) / a0}
}

// biquadRun filters x in place.
func biquadRun(x []float64, q biquad) {
	var x1, x2, y1, y2 float64
	for i, v := range x {
		y := q.b0*v + q.b1*x1 + q.b2*x2 - q.a1*y1 - q.a2*y2
		x2, x1, y2, y1 = x1, v, y1, y
		x[i] = y
	}
}
