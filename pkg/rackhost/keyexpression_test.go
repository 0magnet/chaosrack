package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// handBank is a bank playing plain sines.
func handBank(e keysynth.Expression) *keyBank {
	k := newKeyBank()
	k.p = keysynth.ParamsOfState("syn-str=0&syn-nse=0&syn-wave=1&syn-sus=1&syn-lfor=5")
	k.p.Expression, k.lvl = e, 1
	return &k
}

func handSamples(k *keyBank, n int) []float32 {
	out := make([]float32, n)
	for i := 0; i < n; i += 480 {
		k.render(out[i:i+480], 480)
	}
	return out
}

// crossingsHz is the pitch of a sine by the rises through 0 in x.
func crossingsHz(x []float32) float64 {
	first, last, n := -1.0, 0.0, 0
	for i := 1; i < len(x); i++ {
		if x[i-1] < 0 && x[i] >= 0 {
			last = float64(i) - float64(x[i])/float64(x[i]-x[i-1])
			n++
			if first < 0 {
				first = last
			}
		}
	}
	return float64(n-1) * sampleRate / (last - first)
}

func handPitch(t *testing.T, what string, x []float32, want float64) {
	t.Helper()
	if got := crossingsHz(x); math.Abs(1200*math.Log2(got/want)) > 3 {
		t.Errorf("%s: %.2f Hz, want %.2f", what, got, want)
	}
}

func TestBendAndGlideMoveThePitch(t *testing.T) {
	k := handBank(keysynth.Expression{Bend: 2})
	k.strike(69, 0, 1, -1)
	handSamples(k, 9600)
	handPitch(t, "bent up", handSamples(k, 9600), keysynth.Hz(71))
	k.p.Expression.Bend = 0
	handSamples(k, 9600)
	handPitch(t, "let go", handSamples(k, 9600), 440)

	k = handBank(keysynth.Expression{Glide: 1})
	k.strike(57, 0, 1, 4800)
	handSamples(k, 24000)
	k.strike(69, k.clock, 1, -1)
	handSamples(k, 21600)
	// Around the middle of the slide, half way in pitch.
	handPitch(t, "half way", handSamples(k, 4800), keysynth.Hz(63))
	handSamples(k, 24000)
	handPitch(t, "there", handSamples(k, 9600), 440)
}

// Pressing harder moves each thing it can, and held lightly the note is as it
// is without it.
func TestPressingMovesEachThingItCan(t *testing.T) {
	play := func(r keysynth.SwayRoute, press float64) []float32 {
		k := handBank(keysynth.Expression{Press: r})
		k.p.Str, k.p.FM, k.p.Brgt, k.p.Dark = 1, 0.5, 8, 8
		k.p.Wave, k.p.Shape = 0.5, keysynth.ShapeOutline
		k.lines.WaveSet(morphWave())
		k.touch.press = press
		k.strike(57, 0, 1, -1)
		return handSamples(k, 24000)
	}
	plain := play(keysynth.SwayRoute{}, 1)
	for _, dest := range keysynth.PressDests {
		r := keysynth.SwayRoute{Dest: dest, Depth: 0.6}
		if !sameSamples(plain, play(r, 0)) {
			t.Errorf("%s is moved by no pressure", dest)
		}
		if sameSamples(plain, play(r, 1)) {
			t.Errorf("%s is not moved", dest)
		}
	}
}

// A soft strike is duller with TCH up.
func TestTouchDullsASoftStrike(t *testing.T) {
	high := func(touch float64) float64 {
		k := handBank(keysynth.Expression{Touch: touch})
		k.p.Shape = "sawtooth"
		k.strike(57, 0, keysynth.VelocityGain(40), -1)
		x := handSamples(k, 24000)[4800:]
		var all, step float64
		for i := 1; i < len(x); i++ {
			all += float64(x[i]) * float64(x[i])
			d := float64(x[i] - x[i-1])
			step += d * d
		}
		return step / all
	}
	if a, b := high(0), high(1); b > a/2 {
		t.Errorf("the highs are %.4f with TCH at 0 and %.4f at 1", a, b)
	}
}
