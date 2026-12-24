package keysynth

import (
	"math"
	"math/rand/v2"
	"testing"
)

const feedRate = 48000

// feedInputs are what a figure could put out, and worse.
func feedInputs(seed uint64) map[string]func(i int) float64 {
	rnd := rand.New(rand.NewPCG(seed, 1)) //nolint:gosec // a test's noise
	return map[string]func(i int) float64{
		"noise":  func(int) float64 { return 2*rnd.Float64() - 1 },
		"square": func(i int) float64 { return 1 - 2*float64(i/20%2) },
		"huge":   func(i int) float64 { return 1e30 * math.Sin(float64(i)*0.4) },
		"bursts": func(i int) float64 { return float64(i/9600%2) * math.Sin(float64(i)*0.31) * 4 },
		"spikes": func(i int) float64 {
			if i%4801 < 3 {
				return 1e9
			}
			return 0
		},
		"no numbers": func(i int) float64 {
			return [4]float64{math.NaN(), math.Inf(1), math.Inf(-1), 0.7}[i%4]
		},
		"growing": func(i int) float64 { return math.Exp(float64(i)/6000-10) * math.Sin(float64(i)*0.2) },
	}
}

// No setting of the knobs, turned as wildly as can be, and nothing a figure
// puts out passes the peak or the loudness: every sample is measured, and the
// mean square of every 400 ms, LUFS's momentary window.
func TestTheFeedIsNeverLouderThanItsGuard(t *testing.T) {
	const window, block = feedRate * 2 / 5, 240
	most := FeedPowerMost(window, feedRate)
	// K-weighting adds at most 4 dB, at the top.
	if lufs := -0.691 + 10*math.Log10(most) + 4; lufs > -16 {
		t.Fatalf("the bound itself is %.1f LUFS", lufs)
	}
	rnd := rand.New(rand.NewPCG(7, 7)) //nolint:gosec // a test's knobs
	corner := func() float64 { return [4]float64{0, 1, rnd.Float64(), rnd.Float64()}[rnd.IntN(4)] }
	loudest, highest := 0.0, 0.0
	for seed := range uint64(12) {
		for name, in := range feedInputs(seed) {
			f := NewFeedSound(feedRate)
			var sum float64
			var past [window]float64
			var p Voicing
			on, amount, n := true, 1.0, 0
			for range 400 {
				if rnd.IntN(8) == 0 {
					p = Voicing{Drive: corner(), Fold: corner(), Vowel: corner(), Mouth: corner()}
					on, amount = rnd.IntN(6) > 0, corner()
				}
				x, y := make([]float32, block), make([]float32, block)
				l, r := make([]float32, block), make([]float32, block)
				for i := range x {
					x[i], y[i] = float32(in(n+i)), float32(in(n+i+7))
				}
				f.Run(on, amount, p, x, y, l, r)
				for i := range l {
					a, b := float64(l[i]), float64(r[i])
					high := max(math.Abs(a), math.Abs(b))
					if !(high <= FeedPeak+1e-6) {
						t.Fatalf("%s, %+v: a sample of %v", name, p, high)
					}
					highest = max(highest, high)
					at := n % window
					sum += a*a + b*b - past[at]
					past[at] = a*a + b*b
					n++
					if sum/window > most {
						t.Fatalf("%s, %+v: a mean square of %.5f, over %.5f", name, p, sum/window, most)
					}
					loudest = max(loudest, sum/window)
				}
			}
		}
	}
	t.Logf("peak %.3f of %.3f, power %.1f dB of the %.1f allowed", highest, FeedPeak, 10*math.Log10(loudest), 10*math.Log10(most))
}

// Off is silence, for good, within FeedOff, whatever the knobs and the figure
// do then.
func TestTheFeedStopsAtOnce(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 3)) //nolint:gosec // a test's knobs
	gone := int(math.Ceil(FeedOff*feedRate)) + 1
	for name, in := range feedInputs(1) {
		for range 40 {
			f := NewFeedSound(feedRate)
			const block = 4800
			x, y, l, r := make([]float32, block), make([]float32, block), make([]float32, block), make([]float32, block)
			for i := range x {
				x[i], y[i] = float32(in(i)), float32(in(i+7))
			}
			p := Voicing{Drive: rnd.Float64(), Fold: rnd.Float64(), Vowel: rnd.Float64(), Mouth: rnd.Float64()}
			f.Run(true, 1, p, x, y, l, r)
			for range 3 {
				f.Run(false, rnd.Float64(), Voicing{Drive: rnd.Float64(), Fold: rnd.Float64(), Vowel: rnd.Float64()}, x, y, l, r)
				for i := gone; i < block; i++ {
					if l[i] != 0 || r[i] != 0 {
						t.Fatalf("%s: %v and %v %d samples after it is off", name, l[i], r[i], i)
					}
				}
				gone = 0
			}
			gone = int(math.Ceil(FeedOff*feedRate)) + 1
		}
	}
}
