package soundfeature

import (
	"math"
	"strconv"
	"sync/atomic"
)

// BandCount is how many log-spaced bands a spectrum is split into.
const BandCount = 8

// BandEnergies sums FFT magnitudes into BandCount log-spaced frequency
// bands, about 30 Hz to Nyquist.
func BandEnergies(mags []float64, sr int) []float32 {
	out := make([]float32, BandCount)
	for i, b := range bandTable(len(mags), sr) {
		if b >= 0 {
			out[b] += float32(mags[i])
		}
	}
	return out
}

// bandOf is a spectrum's band for each of its bins, −1 below 30 Hz, worked
// out once for a spectrum's size and rate rather than with a logarithm per
// bin, twice a channel, every frame.
type bandOf struct {
	n, sr int
	band  []int8
}

var lastBands atomic.Pointer[bandOf]

func bandTable(n, sr int) []int8 {
	if t := lastBands.Load(); t != nil && t.n == n && t.sr == sr {
		return t.band
	}
	t := &bandOf{n: n, sr: sr, band: make([]int8, n)}
	nyq := float64(sr) / 2
	logMin, logMax := math.Log(30), math.Log(nyq)
	for i := range t.band {
		f := float64(i) / float64(n) * nyq
		if f < 30 || nyq <= 30 {
			t.band[i] = -1
			continue
		}
		b := int((math.Log(f) - logMin) / (logMax - logMin) * float64(BandCount))
		t.band[i] = int8(min(max(b, 0), BandCount-1)) //nolint:gosec // clamped to [0, BandCount) here
	}
	lastBands.Store(t)
	return t.band
}

// BandFollow is each channel's band energies as a route weighs them: each
// band divided by its own recent peak, so it reads the same at any level,
// and smoothed to rise fast and fall slowly.
type BandFollow struct {
	peak map[string]float32
	band map[string][]float32
	keys map[string][]string
}

// Store takes in channel ch's raw band energies, once a frame, k 60 Hz
// frames after the last (FollowFrames).
func (m *BandFollow) Store(ch string, raw []float32, k float32) {
	if m.band == nil {
		m.peak, m.band, m.keys = map[string]float32{}, map[string][]float32{}, map[string][]string{}
	}
	cur, keys := m.band[ch], m.keys[ch]
	if cur == nil {
		// The peaks' keys made once a channel, not a frame.
		cur, keys = make([]float32, BandCount), make([]string, BandCount)
		for i := range keys {
			keys[i] = "eq:" + ch + ":" + strconv.Itoa(i)
		}
		m.band[ch], m.keys[ch] = cur, keys
	}
	for i := range BandCount {
		p := m.peak[keys[i]]
		cur[i] = Smooth(cur[i], Norm(&p, raw[i], k), k)
		m.peak[keys[i]] = p
	}
}

// Value is the modulation signal, 0..1, of channel ch weighed by a route's
// band weights: their weighted average. With no band painted it follows the
// loudest band, so a channel and a depth alone give a strong, beat-following
// drive; averaging all eight diluted quiet music to near nothing.
func (m *BandFollow) Value(ch string, weights []float32) float32 {
	bands := m.band[ch]
	if ch == "" || len(bands) == 0 {
		return 0
	}
	var sum, wsum, maxb float32
	for i := range bands {
		var w float32
		if i < len(weights) {
			w = weights[i]
		}
		sum += w * bands[i]
		wsum += w
		maxb = max(maxb, bands[i])
	}
	v := maxb
	if wsum > 0 {
		v = sum / wsum
	}
	return min(max(v, 0), 1)
}

// SetBand puts channel ch's followed energies at band as they stand, and
// returns what they were: for a caller that measures them itself.
func (m *BandFollow) SetBand(ch string, band []float32) []float32 {
	if m.band == nil {
		m.Store(ch, make([]float32, BandCount), 1)
	}
	prev := m.band[ch]
	m.band[ch] = band
	return prev
}

// BandPowers sums the squared FFT magnitudes into the same BandCount bands
// as BandEnergies: each band's share of the spectrum's power.
func BandPowers(mags []float64, sr int) []float64 {
	out := make([]float64, BandCount)
	for i, b := range bandTable(len(mags), sr) {
		if b >= 0 {
			out[b] += mags[i] * mags[i]
		}
	}
	return out
}
