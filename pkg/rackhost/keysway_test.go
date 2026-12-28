package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// swayBank is a bank with one note of p struck, Wander at w for as long as it
// is rendered.
func swayBank(p keysynth.Params, w [3]float64) []float32 {
	k := newKeyBank()
	k.p, k.lvl = p, 1
	k.lines.WaveSet(morphWave())
	var volts [3][]float32
	for c := range volts {
		volts[c] = make([]float32, 480)
		for i := range volts[c] {
			volts[c][i] = float32(w[c])
		}
	}
	k.wander = &volts
	k.strike(57, 0, 1, -1)
	var out []float32
	buf := make([]float32, 480)
	for range 100 {
		k.render(buf, 480)
		out = append(out, buf...)
	}
	return out
}

func sameSamples(a, b []float32) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestWanderMovesEachThingItCan wants every destination to change the note, and
// a voltage of 0, a depth of 0 and nothing at all to be the same to the bit.
func TestWanderMovesEachThingItCan(t *testing.T) {
	p := keysynth.ParamsOfState("syn-fm=0.6&syn-indx=2&syn-wave=0.5&syn-shape=outline&syn-mrph=0.4")
	plain := swayBank(p, [3]float64{})
	if !sameSamples(plain, swayBank(p, [3]float64{1, -1, 0.5})) {
		t.Error("a voltage routed nowhere moves the note")
	}
	for _, dest := range keysynth.LFODests {
		p.Sway[1] = keysynth.SwayRoute{Dest: dest, Depth: 0.5}
		if sameSamples(plain, swayBank(p, [3]float64{0, -0.8, 0})) {
			t.Errorf("%s is not moved", dest)
		}
		if dest != keysynth.LFODestLevel && !sameSamples(plain, swayBank(p, [3]float64{})) {
			t.Errorf("%s is moved by no voltage", dest)
		}
	}
}

// TestTheLFODoesWhatAVoltageDoes routes a square LFO, which stands at 1 for
// its first half, and a voltage of 1.
func TestTheLFODoesWhatAVoltageDoes(t *testing.T) {
	for _, dest := range keysynth.LFODests {
		a := keysynth.ParamsOfState("syn-fm=0.6&syn-indx=2&syn-wave=0.5&syn-shape=outline&syn-mrph=0.4")
		b := a
		a.LFO = keysynth.LFO{Rate: 0.05, Depth: 0.4, Shape: "square", Dest: dest}
		b.Sway[0] = keysynth.SwayRoute{Dest: dest, Depth: 0.4}
		x, y := swayBank(a, [3]float64{}), swayBank(b, [3]float64{1})
		for i := range x {
			if math.Abs(float64(x[i]-y[i])) > 1e-4 {
				t.Errorf("%s: sample %d is %v by the LFO and %v by Wander", dest, i, x[i], y[i])
				break
			}
		}
	}
}

// TestSwayedLevelsGoOverSmoothly moves the levels at an audible rate, and
// wants what it adds above the notes to be quiet.
func TestSwayedLevelsGoOverSmoothly(t *testing.T) {
	r := newKeySway().swell
	last, most := 1.0, 0.0
	for i := range 4800 {
		if i%cutEvery == 0 {
			r.aim(0.5+0.5*math.Cos(2*math.Pi*20*float64(i)/sampleRate), i == 0)
		}
		x := r.next()
		most = max(most, math.Abs(x-last))
		last = x
	}
	if most > 0.0014 { // the sine's own steepest is 0.00131
		t.Errorf("a step of %v", most)
	}
}
