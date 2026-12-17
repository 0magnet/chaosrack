package listen

import (
	"math"
	"sort"
)

// Loudness as ITU-R BS.1770-4 measures it: the K-weighting filters, the
// mean square over 400 ms blocks a 100 ms step apart, gated at -70 LUFS and
// then 10 LU under the mean (BS.1770-4 section 2 and annex 1). The filters'
// coefficients for any rate are libebur128's derivation of the 48 kHz ones.

// The K-weighting filters' settings.
const (
	kShelfHz   = 1681.974450955533
	kShelfDB   = 3.999843853973347
	kShelfQ    = 0.7071752369554196
	kHighHz    = 38.13547087602444
	kHighQ     = 0.5003270373238773
	lufsOffset = -0.691
	lufsBlock  = 0.4
	lufsStep   = 0.1
	lufsAbs    = -70
	lufsRel    = -10
)

// kWeighted is x through the K-weighting filters.
func kWeighted(x []float64, rate int) []float64 {
	out := append([]float64(nil), x...)
	k := math.Tan(math.Pi * kShelfHz / float64(rate))
	vh := math.Pow(10, kShelfDB/20)
	vb := math.Pow(vh, 0.4996667741545416)
	a0 := 1 + k/kShelfQ + k*k
	biquadRun(out, biquad{(vh + vb*k/kShelfQ + k*k) / a0, 2 * (k*k - vh) / a0, (vh - vb*k/kShelfQ + k*k) / a0, 2 * (k*k - 1) / a0, (1 - k/kShelfQ + k*k) / a0})
	k = math.Tan(math.Pi * kHighHz / float64(rate))
	a0 = 1 + k/kHighQ + k*k
	biquadRun(out, biquad{1, -2, 1, 2 * (k*k - 1) / a0, (1 - k/kHighQ + k*k) / a0})
	return out
}

// lufsBlocks is the loudness of each 400 ms block of the K-weighted
// channels, a step apart; the whole as one block when shorter.
func lufsBlocks(chans [][]float64, rate int) []float64 {
	if len(chans) == 0 || len(chans[0]) == 0 {
		return nil
	}
	n := len(chans[0])
	block, step := int(lufsBlock*float64(rate)), int(lufsStep*float64(rate))
	if n < block {
		block = n
	}
	var out []float64
	for i := 0; i+block <= n; i += step {
		var sum float64
		for _, c := range chans {
			var ms float64
			for _, v := range c[i : i+block] {
				ms += v * v
			}
			sum += ms / float64(block)
		}
		out = append(out, lufsOffset+10*math.Log10(sum+1e-20))
	}
	return out
}

// lufsGated is the integrated loudness of blocks, gated as BS.1770-4 says,
// and the blocks the gates kept; -inf when none is over the absolute gate.
func lufsGated(blocks []float64) (float64, []float64) {
	mean := func(bs []float64) float64 {
		var s float64
		for _, l := range bs {
			s += math.Pow(10, (l-lufsOffset)/10)
		}
		return lufsOffset + 10*math.Log10(s/float64(len(bs)))
	}
	var kept []float64
	for _, l := range blocks {
		if l > lufsAbs {
			kept = append(kept, l)
		}
	}
	if len(kept) == 0 {
		return math.Inf(-1), nil
	}
	rel := mean(kept) + lufsRel
	var out []float64
	for _, l := range kept {
		if l > rel {
			out = append(out, l)
		}
	}
	if len(out) == 0 {
		return math.Inf(-1), nil
	}
	return mean(out), out
}

// Loudness is c's integrated loudness in LUFS, and the range of its gated
// blocks' loudness, the 10th to the 95th percentile, in LU.
func Loudness(c Capture) (lufs, rangeLU float64) {
	l, r := make([]float64, len(c.L)), make([]float64, len(c.L))
	for i, v := range c.L {
		l[i], r[i] = float64(v), float64(v)
		if i < len(c.R) {
			r[i] = float64(c.R[i])
		}
	}
	return loudnessOf([][]float64{l, r}, c.Rate)
}

func loudnessOf(chans [][]float64, rate int) (float64, float64) {
	if rate <= 0 || len(chans) == 0 || len(chans[0]) == 0 {
		return math.Inf(-1), 0
	}
	kw := make([][]float64, len(chans))
	for i, ch := range chans {
		kw[i] = kWeighted(ch, rate)
	}
	lufs, kept := lufsGated(lufsBlocks(kw, rate))
	if len(kept) < 2 {
		return lufs, 0
	}
	s := append([]float64(nil), kept...)
	sort.Float64s(s)
	at := func(p float64) float64 { return s[min(int(p*float64(len(s)-1)+0.5), len(s)-1)] }
	return lufs, at(0.95) - at(0.10)
}

// dB is v as decibels, a floor of -120 for nothing.
func dB(v float64) float64 {
	if v <= 1e-6 {
		return -120
	}
	return 20 * math.Log10(v)
}
