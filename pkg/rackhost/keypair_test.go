package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// pairSamples is midi 57, 220 Hz, as the state has it, once it has settled.
func pairSamples(state string) []float32 {
	k := handBank(keysynth.Expression{})
	k.p = keysynth.ParamsOfState("syn-str=0&syn-nse=0&syn-sus=1&syn-brgt=48&syn-dark=48&" + state)
	k.strike(57, 0, 1, -1)
	return handSamples(k, sampleRate*3/2)[sampleRate/2:]
}

// toneAt is the level of the tone at hz in x.
func toneAt(x []float32, hz float64) float64 {
	var c, s float64
	for i, v := range x {
		sin, cos := math.Sincos(2 * math.Pi * hz * float64(i) / sampleRate)
		c, s = c+float64(v)*cos, s+float64(v)*sin
	}
	return 2 * math.Hypot(c, s) / float64(len(x))
}

// Two sines multiplied are their sum and their difference and nothing else.
func TestTheRingIsTheSumAndTheDifference(t *testing.T) {
	x := pairSamples("syn-shape=sine&syn-ring=1&syn-det2=700")
	second := 220 * keysynth.CentsRatio(700)
	sum, difference := toneAt(x, second+220), toneAt(x, second-220)
	if math.Abs(sum/difference-1) > 0.05 {
		t.Errorf("the sum is %.4f and the difference %.4f", sum, difference)
	}
	if a, b := toneAt(x, 220), toneAt(x, second); a > sum/100 || b > sum/100 { // a second of a tone leaks that far
		t.Errorf("the waves themselves are there, %.6f and %.6f beside %.4f", a, b, sum)
	}
}

// strayOf is how much of x, a second, is not at a multiple of hz, in decibels.
func strayOf(x []float32, hz int) float64 {
	all, tones := 0.0, 0.0
	for _, v := range x {
		all += float64(v) * float64(v) / float64(len(x))
	}
	for k := hz; k < sampleRate/2; k += hz {
		a := toneAt(x, float64(k))
		tones += a * a / 2
	}
	mean := toneAt(x, 0) / 2
	return 10 * math.Log10(max(all-tones-mean*mean, all*1e-12)/all)
}

// The synced wave stays at the note's pitch, and neither it nor the ring of two
// bright waves folds back as the plain sawtooth does.
func TestSyncAndRingFoldBackLessThanTheSawtooth(t *testing.T) {
	saw := strayOf(pairSamples("syn-shape=sawtooth&syn-wave=1"), 220)
	for _, state := range []string{"syn-wav2=1&syn-sync=17", "syn-ring=1&syn-det2=0", "syn-ring=1&syn-sync=17"} {
		got := strayOf(pairSamples("syn-shape=sawtooth&"+state), 220)
		t.Logf("%s: %.1f dB, the sawtooth %.1f dB", state, got, saw)
		if got > saw {
			t.Errorf("%s folds back %.1f dB, the sawtooth %.1f dB", state, got, saw)
		}
	}
}

func BenchmarkKeysChord(b *testing.B) {
	for _, c := range []struct{ name, state string }{
		{"piano", ""}, {"sync and ring", "syn-wav2=1&syn-sync=17&syn-ring=1"},
		{"drive and fold", "syn-driv=0.5&syn-fold=0.5"}, {"all", "syn-wav2=1&syn-sync=17&syn-ring=1&syn-driv=0.5&syn-fold=0.5"},
	} {
		b.Run(c.name, func(b *testing.B) {
			k := handBank(keysynth.Expression{})
			k.p = keysynth.ParamsOfState("syn-shape=sawtooth&" + c.state)
			for i := range 10 {
				k.strike(40+4*i, 0, 1, -1)
			}
			for b.Loop() { // a second of sound
				handSamples(k, sampleRate)
			}
		})
	}
}
