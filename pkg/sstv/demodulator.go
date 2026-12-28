package sstv

import "math"

const (
	// carrier is what the tones are brought down by, the middle of them all.
	carrier = 1750
	// tonesWithin is how far from it a tone may be, at half its loudness.
	tonesWithin = 1200
	// filterLong is how much sound the filter looks at, in seconds.
	filterLong = 2.2 * ms
	// tonesRate is about how many tones a second are measured.
	tonesRate = 12000
	// tonesKept is how many of them are: four of the longest lines and more.
	tonesKept = 1 << 16
)

// demodulator measures the tone of a sound. It keeps the running sum of each sample
// turned back by the one before it, so that the mean tone between any two moments is
// the angle of a difference, weighted by how loud the sound was.
type demodulator struct {
	rate   int
	every  int // samples to a tone
	second float64

	taps             []float32
	heldRe, heldIm   []float32 // the last samples, twice over
	at, skip         int
	turnRe, turnIm   float64
	stepRe, stepIm   float64
	turned           int
	wasRe, wasIm     float64
	sumRe, sumIm     float64
	sumLoud          float64
	re, im, loudness []float64 // the sums, by the number of the tone in a ring
	count            int       // how many tones there have been
}

func newDemodulator(rate int) *demodulator {
	d := &demodulator{rate: rate, every: max(rate/tonesRate, 1), turnRe: 1}
	d.second = float64(rate) / float64(d.every)
	d.stepIm, d.stepRe = math.Sincos(-2 * math.Pi * carrier / float64(rate))
	n := max(int(filterLong*float64(rate)), 8)
	d.taps = make([]float32, n)
	sum := 0.0
	taps := make([]float64, n)
	for i := range taps {
		x := float64(i) - float64(n-1)/2
		w := 0.54 - 0.46*math.Cos(2*math.Pi*float64(i)/float64(n-1))
		cut := 2 * tonesWithin / float64(rate)
		taps[i] = cut * w
		if x != 0 {
			taps[i] = w * math.Sin(math.Pi*cut*x) / (math.Pi * x)
		}
		sum += taps[i]
	}
	for i := range taps {
		d.taps[i] = float32(taps[i] / sum)
	}
	d.heldRe, d.heldIm = make([]float32, 2*n), make([]float32, 2*n)
	d.re, d.im, d.loudness = make([]float64, tonesKept), make([]float64, tonesKept), make([]float64, tonesKept)
	return d
}

// hear takes sound, of its first samples as many as make room of tones, and says how
// many it took.
func (d *demodulator) hear(sound []float32, room int) int {
	n := len(d.taps)
	until := d.count + room
	for i, x := range sound {
		re, im := float32(d.turnRe)*x, float32(d.turnIm)*x
		d.heldRe[d.at], d.heldRe[d.at+n] = re, re
		d.heldIm[d.at], d.heldIm[d.at+n] = im, im
		d.at++
		if d.at == n {
			d.at = 0
		}
		d.turnRe, d.turnIm = d.turnRe*d.stepRe-d.turnIm*d.stepIm, d.turnRe*d.stepIm+d.turnIm*d.stepRe
		d.turned++
		if d.turned == 1024 {
			// It would grow or shrink in the long run.
			d.turned = 0
			k := 1 / math.Hypot(d.turnRe, d.turnIm)
			d.turnRe, d.turnIm = d.turnRe*k, d.turnIm*k
		}
		d.skip++
		if d.skip < d.every {
			continue
		}
		d.skip = 0
		d.tone()
		if d.count == until {
			return i + 1
		}
	}
	return len(sound)
}

// tone measures the tone at the newest sample.
func (d *demodulator) tone() {
	n := len(d.taps)
	heldRe, heldIm := d.heldRe[d.at:d.at+n], d.heldIm[d.at:d.at+n]
	var sumRe, sumIm float32
	for i, k := range d.taps {
		sumRe += k * heldRe[i]
		sumIm += k * heldIm[i]
	}
	re, im := float64(sumRe), float64(sumIm)
	d.sumRe += re*d.wasRe + im*d.wasIm
	d.sumIm += im*d.wasRe - re*d.wasIm
	d.sumLoud += re*re + im*im
	d.wasRe, d.wasIm = re, im
	d.count++
	i := d.count % tonesKept
	d.re[i], d.im[i], d.loudness[i] = d.sumRe, d.sumIm, d.sumLoud
}

// between is the mean tone from tone number from to number to, in Hz, how sure that
// is, 1 for a pure tone and about 0 for noise, and how loud it was.
func (d *demodulator) between(from, to float64) (frequency, sure, loud float64) {
	re, im, sum := d.difference(from, to)
	if sum <= 0 {
		return carrier, 0, 0
	}
	return carrier + math.Atan2(im, re)*d.second/(2*math.Pi), math.Hypot(re, im) / sum, sum / (to - from)
}

func (d *demodulator) difference(from, to float64) (re, im, loud float64) {
	a, b := math.Floor(from), math.Floor(to)
	i, j, k, l := int(a), int(b), from-a, to-b
	const mask = tonesKept - 1
	sum := func(s []float64) float64 {
		x, y := s[i&mask], s[j&mask]
		return y + l*(s[(j+1)&mask]-y) - x - k*(s[(i+1)&mask]-x)
	}
	return sum(d.re), sum(d.im), sum(d.loudness)
}
