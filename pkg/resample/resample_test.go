package resample

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestResamplerKeepsAPassbandTone(t *testing.T) {
	for _, rates := range [][2]int{{48000, 24000}, {44100, 24000}, {24000, 48000}, {96000, 24000}} {
		in, out := rates[0], rates[1]
		got := New(in, out, 1).Push(sine(1000, in, in/2))
		if want := in / 2 * out / in; abs(len(got)-want) > 2*halfTaps {
			t.Errorf("%d to %d: %d samples, want about %d", in, out, len(got), want)
		}
		// The first outputs mix in the silence ahead of the stream.
		worst := 0.0
		for k := 2 * halfTaps; k < len(got); k++ {
			ideal := math.Sin(2 * math.Pi * 1000 * float64(k) / float64(out))
			worst = math.Max(worst, math.Abs(float64(got[k])-ideal))
		}
		if worst > 2e-3 {
			t.Errorf("%d to %d: 1 kHz off by up to %g", in, out, worst)
		}
	}
}

func TestResamplerStopsATonePastNyquist(t *testing.T) {
	// 18 kHz is past 24 kHz's Nyquist rate. Let through, it would fold back to
	// 6 kHz and draw a tone that was never playing.
	got := New(48000, 24000, 1).Push(sine(18000, 48000, 24000))
	if r := rms(got[2*halfTaps:]); r > 0.005 {
		t.Errorf("18 kHz through a 48 to 24 kHz resample: rms %g, want under 0.005", r)
	}
}

func TestResamplerChunkingDoesNotChangeTheOutput(t *testing.T) {
	var stereo []float32
	for _, v := range sine(440, 48000, 9000) {
		stereo = append(stereo, v, v)
	}
	for i := 1; i < len(stereo); i += 2 {
		stereo[i] *= -0.5
	}
	whole := New(48000, 22050, 2).Push(stereo)

	r := New(48000, 22050, 2)
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // chunk sizes, not a secret
	var pieces []float32
	for rest := stereo; len(rest) > 0; {
		n := min(2*rng.IntN(300), len(rest))
		pieces = append(pieces, r.Push(rest[:n])...)
		rest = rest[n:]
	}
	if !slices.Equal(whole, pieces) {
		t.Fatalf("chunked output differs: %d samples whole, %d in pieces", len(whole), len(pieces))
	}
}

func sine(freq float64, rate, n int) []float32 {
	p := make([]float32, n)
	for i := range p {
		p[i] = float32(math.Sin(2 * math.Pi * freq * float64(i) / float64(rate)))
	}
	return p
}

func rms(p []float32) float64 {
	sum := 0.0
	for _, v := range p {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(p)))
}

func abs(n int) int { return max(n, -n) }
