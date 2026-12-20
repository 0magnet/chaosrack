package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// restrikePiano is the Synth bay as it opens: every knob at its default.
var restrikePiano = keysynth.Params{
	Str: 1, Part: 12, Tilt: 1.15, Inhm: 2.5, Strk: 0.125, Uni: 0.6, Damp: 0.45,
	Rato: 1, Indx: 2.6, Idec: 0.3, Shape: "sine", Nse: 0.5, Tone: 4, Ndec: 0.008,
	Brgt: 48, Dark: 48, Fdec: 0.5, Reso: 0.7, Atk: 0.002, Dec: 3.2, Ktrk: 1, Rel: 0.25,
}

// restrikeStrikes plays middle C eight times, 120 ms apart and each 80 ms
// long, each strike late by jitter[i] samples, in mode at phase phas, and
// answers the RMS of the 40 ms after each strike but the first.
func restrikeStrikes(mode string, phas float64, jitter []int) []float64 {
	k := newKeyBank()
	k.lvl = 1
	k.p = restrikePiano
	k.p.Restrike, k.p.Phas = mode, phas
	const gap, dur, win = sampleRate * 120 / 1000, sampleRate * 80 / 1000, sampleRate * 40 / 1000
	out := make([]float32, sampleRate*2)
	var rms []float64
	for i, j := range jitter {
		k.play(60, 100, j, dur)
		k.render(out, gap)
		if i == 0 {
			continue
		}
		sum := 0.0
		for _, x := range out[j : j+win] {
			sum += float64(x) * float64(x)
		}
		rms = append(rms, math.Sqrt(sum/win))
	}
	return rms
}

// restrikeSpread is how far apart the runs put the same strike, of the
// loudest, at the strike where they are furthest apart. Strikes of one run
// differ by design: a held string's unison beats over seconds, and goes on
// beating through a strike again.
func restrikeSpread(runs ...[]float64) float64 {
	most := 0.0
	for i := range runs[0] {
		lo, hi := math.Inf(1), 0.0
		for _, r := range runs {
			lo, hi = min(lo, r[i]), max(hi, r[i])
		}
		most = max(most, (hi-lo)/hi)
	}
	return most
}

// A key struck again while it rings: the piano strikes the sounding note,
// the same however the strike lands; random stacks a second note wherever it
// lands, and changes; stack puts it on a phase, and repeats.
func TestRestrikeModesNative(t *testing.T) {
	// Up to a period of middle C late, in samples, as a busy page lands.
	jitters := [][]int{
		{0, 0, 0, 0, 0, 0, 0, 0},
		{0, 37, 91, 12, 150, 64, 120, 5},
		{0, 180, 3, 77, 41, 166, 22, 99},
	}
	run := func(mode string, phas float64) (all [][]float64) {
		for _, j := range jitters {
			all = append(all, restrikeStrikes(mode, phas, j))
		}
		return all
	}
	piano := run(keysynth.RestrikePiano, 0)
	random := run(keysynth.RestrikeRandom, 0)
	in := run(keysynth.RestrikeStack, 0)
	out := run(keysynth.RestrikeStack, 180)
	for name, r := range map[string][][]float64{"piano": piano, "random": random, "stack 0°": in, "stack 180°": out} {
		t.Logf("%-10s spread %5.1f%%  first run %.4f", name, 100*restrikeSpread(r...), r[0])
	}
	if s := restrikeSpread(piano...); s > 0.02 {
		t.Errorf("piano: strikes differ by %.1f%%", 100*s)
	}
	if s := restrikeSpread(random...); s < 0.1 {
		t.Errorf("random: strikes differ by only %.1f%%", 100*s)
	}
	// Stack fixes the fundamental; the stretched partials still move with
	// the time between strikes, up to a period of it.
	if s := restrikeSpread(in...); s > 0.1 {
		t.Errorf("stack 0°: strikes differ by %.1f%%", 100*s)
	}
	if s := restrikeSpread(out...); s > 0.1 {
		t.Errorf("stack 180°: strikes differ by %.1f%%", 100*s)
	}
	if a, b := in[0][0], out[0][0]; math.Abs(a-b)/max(a, b) < 0.1 {
		t.Errorf("stack 0° and 180° barely differ: %.4f and %.4f", a, b)
	}
}
