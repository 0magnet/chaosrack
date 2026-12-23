package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/acoustics"
)

// Advancing the ballistics by k frames at once is k of the page's frames:
// the bars and peaks land where k single steps put them.
func TestRTAAdvanceIsFrameRateFree(t *testing.T) {
	one, three := NewRTA(), NewRTA()
	x := make([]float32, RTAFFT)
	for i := range x {
		x[i] = float32(0.5 * math.Sin(2*math.Pi*1000*float64(i)/48000))
	}
	for _, m := range []*RTA{one, three} {
		m.Analyze(x, 48000, 0)
	}
	for range 3 {
		one.Advance(1)
	}
	three.Advance(3)
	for i := range one.held {
		if math.Abs(one.held[i]-three.held[i]) > 1e-9 || math.Abs(one.peaks[i]-three.peaks[i]) > 1e-9 {
			t.Fatalf("band %d: three frames hold %.4f peak %.4f; one advance of three, %.4f and %.4f",
				i, one.held[i], one.peaks[i], three.held[i], three.peaks[i])
		}
	}
}

// A tone reads the same in its band whichever window measures it, at any
// width of band; and in a band measured with a short one it shows within that
// window's length, not the longest's.
func TestRTAShowsAToneSoonAndTrue(t *testing.T) {
	const sr = 48000
	for frac := range acoustics.RTAFractions {
		m := NewRTA()
		m.fracF, m.avgF = float32(frac), 0
		m.useBands()
		for i, band := range m.bands {
			n := rtaWindowOf(band, sr)
			if band.Hi > sr/2 {
				continue
			}
			x := make([]float32, RTAFFT)
			for k := range x {
				x[k] = float32(0.5 * math.Sin(2*math.Pi*band.Center*float64(k)/sr))
			}
			m.nextMs = 0
			m.Analyze(x, sr, 0)
			if want := 20 * math.Log10(0.5); n < RTAFFT && math.Abs(m.levels[i]-want) > 0.5 {
				t.Errorf("1/%d octave, %.0f Hz with %d samples: %.2f dB, want %.2f", m.fraction(), band.Center, n, m.levels[i], want)
			}
			clear(x[:RTAFFT-n])
			m.nextMs = 1e9
			m.Analyze(x, sr, 0)
			if want := 20 * math.Log10(0.5); n < RTAFFT && math.Abs(m.levels[i]-want) > 0.5 {
				t.Errorf("1/%d octave, %.0f Hz: %.2f dB %d samples in, want %.2f", m.fraction(), band.Center, m.levels[i], n, want)
			}
		}
	}
}
