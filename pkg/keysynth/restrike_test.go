package keysynth

import (
	"math"
	"testing"
)

const restrikeRate = 48000.0

// restrikeRMS renders middle C on the piano struck at 0 and again at d, from
// d for 0.2 s, and answers its RMS and each partial's amplitude there. With
// stacked, the second strike is a second note whose sines start at phase 0;
// otherwise the first note is struck again, its sines running on.
func restrikeRMS(d float64, stacked bool) (rms float64, amps []float64) {
	p := piano
	parts := p.Partials(60, restrikeRate/2)
	envs := make([]Envelope, len(parts))
	for i, pt := range parts {
		envs[i] = Envelope{At: 0, Peak: pt.Amp, Atk: p.Atk, Sus: p.Sus, Tau: pt.Tau}
	}
	again := make([]Envelope, len(parts))
	for i := range envs {
		if stacked {
			again[i] = envs[i]
			again[i].At = d
		} else {
			again[i] = envs[i].Restrike(d, p.Atk)
		}
	}
	n := int(0.2 * restrikeRate)
	sum := 0.0
	for j := range n {
		t := d + float64(j)/restrikeRate
		x := 0.0
		for i, pt := range parts {
			if stacked {
				x += envs[i].Value(t) * math.Sin(2*math.Pi*pt.Hz*t)
				x += again[i].Value(t) * math.Sin(2*math.Pi*pt.Hz*(t-d))
			} else {
				x += again[i].Value(t) * math.Sin(2*math.Pi*pt.Hz*t)
			}
		}
		sum += x * x
	}
	// Each partial's amplitude 10 ms after the strike: the phasor sum.
	t := d + 0.01
	for i, pt := range parts {
		if stacked {
			a, b := envs[i].Value(t), again[i].Value(t)
			ph := 2 * math.Pi * pt.Hz * d
			amps = append(amps, math.Hypot(a+b*math.Cos(ph), b*math.Sin(ph)))
		} else {
			amps = append(amps, again[i].Value(t))
		}
	}
	return math.Sqrt(sum / float64(n)), amps
}

// A second note over the ringing one is the random timbre: half a period
// more between the strikes, a tenth of a millisecond at middle C, changes
// how loud the strike is and which partials it has. Struck again instead,
// the note is the same however the strike lands.
func TestRestrikeStackedNotesInterfere(t *testing.T) {
	const d = 0.25
	half := 0.5 / Hz(60)
	r0, a0 := restrikeRMS(d, true)
	r1, a1 := restrikeRMS(d+half, true)
	if math.Abs(r0-r1)/math.Max(r0, r1) < 0.1 {
		t.Errorf("stacked: rms %.4f and %.4f, half a period apart, barely differ", r0, r1)
	}
	moved := 0
	for i := range a0 {
		if math.Abs(a0[i]-a1[i]) > 0.2*math.Max(a0[i], a1[i]) {
			moved++
		}
	}
	if moved < 3 {
		t.Errorf("stacked: only %d partials changed by a fifth: %v vs %v", moved, a0, a1)
	}
	t.Logf("stacked: rms %.4f at Δt=%.5f s, %.4f half a period later", r0, d, r1)

	p0, b0 := restrikeRMS(d, false)
	p1, b1 := restrikeRMS(d+half, false)
	if math.Abs(p0-p1)/math.Max(p0, p1) > 0.01 {
		t.Errorf("struck again: rms %.4f and %.4f, half a period apart, differ", p0, p1)
	}
	for i := range b0 {
		if math.Abs(b0[i]-b1[i]) > 0.01*math.Max(b0[i], 1e-9) {
			t.Errorf("struck again: partial %d is %.4f and %.4f", i, b0[i], b1[i])
		}
	}
	t.Logf("struck again: rms %.4f and %.4f", p0, p1)
}

func TestRestrikeStackStartIsOnThePhase(t *testing.T) {
	hz := Hz(57) // 220 Hz
	per := 1 / hz
	for _, c := range []struct{ old, phase, t float64 }{
		{1, 0, 1.5}, {1, 180, 1.5}, {1, 90, 1.5}, {1, 359, 2}, {1, 720, 1.25}, {1, -90, 1.3}, {2, 0, 1.5},
	} {
		s := RestrikeStackStart(c.old, hz, c.phase, c.t)
		if s < c.t || s > c.t+per+1e-12 {
			t.Errorf("%+v: starts at %v, not within a period after %v", c, s, c.t)
		}
		if c.old >= c.t {
			continue
		}
		cyc := (s - c.old) * hz
		got := (cyc - math.Floor(cyc)) * 360
		want := math.Mod(math.Mod(c.phase, 360)+360, 360)
		if d := math.Abs(got - want); d > 1e-6 && math.Abs(d-360) > 1e-6 {
			t.Errorf("%+v: the old note is at %.6f° when the new one starts, want %v°", c, got, want)
		}
	}
	if s := RestrikeStackStart(1, hz, 0, 1+3*per); math.Abs(s-(1+3*per)) > 1e-9 {
		t.Errorf("on the phase already: starts at %v, want %v", s, 1+3*per)
	}
}

func TestRestrikeModeDefaultsToPiano(t *testing.T) {
	for in, want := range map[string]string{"": "piano", "piano": "piano", "stack": "stack", "random": "random", "cut": "cut", "bogus": "piano"} {
		p := Params{Restrike: in}
		if got := p.RestrikeMode(); got != want {
			t.Errorf("Restrike %q: mode %q, want %q", in, got, want)
		}
	}
}

func TestRestrikeEnvelopeRisesFromWhereItIs(t *testing.T) {
	e := Envelope{At: 1, Peak: 0.8, Atk: 0.002, Sus: 0.1, Tau: 0.5}
	if v := e.Value(1.001); math.Abs(v-0.4) > 1e-9 {
		t.Errorf("halfway up the attack: %v, want 0.4", v)
	}
	mid := e.Value(2)
	r := e.Restrike(2, 0.004)
	if r.Value(2) != mid {
		t.Errorf("struck again it jumps: %v from %v", r.Value(2), mid)
	}
	if v := r.Value(2.004); math.Abs(v-0.8) > 1e-9 {
		t.Errorf("after the attack: %v, want the peak", v)
	}
	if v := r.Value(100); math.Abs(v-0.08) > 1e-6 {
		t.Errorf("long after: %v, want the sustain 0.08", v)
	}
	if v := ReleaseValue(0.5, 1, 0.1, 1.1); math.Abs(v-0.5/math.E) > 1e-9 {
		t.Errorf("a time constant into the release: %v", v)
	}
	if !RestrikeReusable(2, 1, 1) || RestrikeReusable(1.02, 1, 1) || RestrikeReusable(2, 1.99, 1) {
		t.Error("RestrikeReusable")
	}
}
