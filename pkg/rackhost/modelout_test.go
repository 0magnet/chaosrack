package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// modelOutIn renders n samples of model's Model Out: the first 2048 in one
// buffer, which sets where the scale starts, and the rest in buffers of size.
func modelOutIn(model string, n, size int) [3][]float32 {
	v := modelVoice{want: model, speed: math.Pow(2, -24.0/12), level: 0.6}
	var all [3][]float32
	var buf [3][]float32
	for done := 0; done < n; {
		k := min(size, n-done)
		if done == 0 {
			k = 2048
		}
		v.render(&buf, k)
		for c := range all {
			all[c] = append(all[c], buf[c][:k]...)
		}
		done += k
	}
	return all
}

// How the speakers split Model Out into buffers changes nothing in it, so no
// buffer starts with a step, once the first has set where the scale starts.
func TestModelOutIsTheSameInAnyBuffers(t *testing.T) {
	const n = sampleRate * 2
	for _, model := range []string{"lorenz", "duffing"} {
		whole := modelOutIn(model, n, n)
		for _, size := range []int{128, 441, 2048} {
			got := modelOutIn(model, n, size)
			for c := range got {
				for i := range got[c] {
					if d := math.Abs(float64(got[c][i] - whole[c][i])); d > 1e-6 {
						t.Fatalf("%s in buffers of %d: output %d differs by %.2g at sample %d", model, size, c, d, i)
					}
				}
			}
		}
	}
}

// Model Out plays the Duffing oscillator's displacement, not the ring it is
// drawn on: x crosses zero as the beam goes from well to well, about the
// wells at ±1, and does not carry the drive's tone.
func TestModelOutPlaysTheDuffingOscillator(t *testing.T) {
	defer func(g float32) { dynamics.DuffingGamma = g }(dynamics.DuffingGamma)
	dynamics.DuffingGamma = 0.37
	out := modelOutIn("duffing", sampleRate*4, 2048)
	x := out[0][sampleRate:]
	var pos, neg int
	for _, s := range x {
		if s > 0.1 {
			pos++
		} else if s < -0.1 {
			neg++
		}
	}
	if pos < len(x)/10 || neg < len(x)/10 {
		t.Errorf("x is above for %d and below for %d of %d samples: not both wells", pos, neg, len(x))
	}
}
