package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// effectsTone is n samples of a sine of hz, from sample at.
func effectsTone(hz float64, at, n int) []float32 {
	const rate = 48000.0
	out := make([]float32, n)
	for i := range out {
		out[i] = float32(0.3 * math.Sin(2*math.Pi*hz*float64(at+i)/rate))
	}
	return out
}

// effectsLevel is how much of a sine of hz is in x.
func effectsLevel(x []float32, hz, rate float64) float64 {
	var c, s float64
	for i, v := range x {
		a := 2 * math.Pi * hz * float64(i) / rate
		c += float64(v) * math.Cos(a)
		s += float64(v) * math.Sin(a)
	}
	return 2 * math.Hypot(c, s) / float64(len(x))
}

// effectsUp are the effects, each up by itself.
var effectsUp = map[string]func(e *Effects){
	"wobbulator": func(e *Effects) { e.Wob.SetBypass(false) },
	"drive":      func(e *Effects) { e.Switch(true); e.Set("fx-driv", 0.7) },
	"fold":       func(e *Effects) { e.Switch(true); e.Set("fx-fold", 0.7) },
	"vowel":      func(e *Effects) { e.Switch(true); e.Set("fx-vowl", 1) },
	"echo":       func(e *Effects) { e.Switch(true); e.Set("fx-echo", 0.6); e.Set("fx-etim", 0.02) },
	"reverb":     func(e *Effects) { e.Switch(true); e.Set("fx-verb", 0.6) },
}

func TestAtRestTheEffectsChangeNothing(t *testing.T) {
	const rate = 48000.0
	for name, set := range map[string]func(e *Effects){
		"as it opens": func(*Effects) {},
		"off":         func(e *Effects) { e.Set("fx-driv", 1); e.Set("fx-echo", 1); e.Set("fx-verb", 1) },
		"dry":         func(e *Effects) { e.Switch(true); e.Set("fx-driv", 1); e.Wet = 0 },
	} {
		e, s := NewEffects(), NewEffectsSound(rate)
		set(e)
		l, r := effectsTone(300, 0, 4096), effectsTone(500, 0, 4096)
		wantL, wantR := effectsTone(300, 0, 4096), effectsTone(500, 0, 4096)
		s.Run(e, e.Heard(), l, r)
		for i := range l {
			if l[i] != wantL[i] || r[i] != wantR[i] {
				t.Fatalf("%s: sample %d is %g, %g, want %g, %g", name, i, l[i], r[i], wantL[i], wantR[i])
			}
		}
	}
}

// Each effect changes both sides, each from its own, and once it is off again
// the sound is as it was.
func TestEachEffectChangesBothSides(t *testing.T) {
	const rate, block = 48000.0, 512
	for name, up := range effectsUp {
		e, s := NewEffects(), NewEffectsSound(rate)
		run := func(from, to int) (last [2]float64) {
			for at := from; at < to; at += block {
				l, r := effectsTone(300, at, block), effectsTone(500, at, block)
				s.Run(e, e.Heard(), l, r)
				last = [2]float64{}
				for c, x := range [2][]float32{l, r} {
					for i, v := range effectsTone([2]float64{300, 500}[c], at, block) {
						last[c] = max(last[c], math.Abs(float64(x[i]-v)))
					}
				}
			}
			return last
		}
		up(e)
		if changed := run(0, 96*block); changed[0] < 0.01 || changed[1] < 0.01 {
			t.Errorf("%s changes left by %g and right by %g", name, changed[0], changed[1])
		}
		e.Switch(false)
		e.Wob.SetBypass(true)
		if changed := run(96*block, 160*block); changed != [2]float64{} {
			t.Errorf("%s is still in it by %v after it is off", name, changed)
		}
	}
}

// With WET full and MIX full the sound going in is gone: a ring modulator on a
// carrier of its own gives the sums and the differences alone.
func TestAtFullWetNoneOfTheDrySoundIsLeft(t *testing.T) {
	const rate, n = 48000.0, 48000
	e, s := NewEffects(), NewEffectsSound(rate)
	e.Wob.SetBypass(false)
	for id, v := range map[string]float32{"fvf-fmin": 1000, "fvf-fmax": 1000, "fvf-wave": 0} {
		e.Wob.Set(id, v)
	}
	l, r := effectsTone(300, 0, 2*n), effectsTone(300, 0, 2*n)
	s.Run(e, e.Heard(), l, r)
	if dry, sum := effectsLevel(l[n:], 300, rate), effectsLevel(l[n:], 1300, rate); dry > 1e-3 || sum < 0.1 {
		t.Errorf("300 Hz is still in it at %g, and 1300 Hz at %g", dry, sum)
	}
}

// Nothing the bay does steps: no two samples of a slow sine are further apart
// as it is switched than while each setting stands.
func TestSwitchingTheEffectsDoesNotClick(t *testing.T) {
	const rate, block = 48000.0, 512
	e, s := NewEffects(), NewEffectsSound(rate)
	last, step, at := float32(0), 0.0, 0
	run := func(blocks int) float64 {
		step = 0
		for range blocks {
			l, r := effectsTone(100, at, block), effectsTone(100, at, block)
			at += block
			s.Run(e, e.Heard(), l, r)
			for _, v := range l {
				step = max(step, math.Abs(float64(v-last)))
				last = v
			}
		}
		return step
	}
	e.Switch(true)
	run(20)
	for _, do := range []func(){
		func() { e.Set("fx-driv", 0.5) }, func() { e.Switch(false) }, func() { e.Switch(true) },
		func() { e.Wet = 0.3 }, func() { e.Set("fx-vowl", 0.5) }, func() { e.Set("fx-driv", 0) },
		func() { e.Set("fx-echo", 0.5) }, func() { e.Set("fx-echo", 0) }, func() { e.Set("fx-vowl", 0) },
	} {
		before := step
		do()
		switching := run(4)
		if after := run(60); switching > 1.5*max(before, after) {
			t.Errorf("a step of %g while switching, %g before and %g after", switching, before, after)
		}
	}
}

// The two modules are on or off each by itself.
func TestEachEffectsModuleHasItsOwnSwitch(t *testing.T) {
	e := NewEffects()
	e.Set("fx-driv", 1)
	e.Wob.SetBypass(false)
	if !e.Up() || e.Sound.Voicing.Shapes() {
		t.Error("the wobbulator's switch does not work alone")
	}
	e.Wob.SetBypass(true)
	e.Switch(true)
	if !e.Up() || e.Sound.Voicing.Drive != 1 {
		t.Error("DRIVE turned up while off is not there once on")
	}
}

// MIX and the switch glide in the wobbulator itself.
func TestTheWobbulatorsSwitchGlides(t *testing.T) {
	w := NewWobbulator()
	w.SetBypass(true)
	p := w.Processor(48000)
	p.Process(1)
	w.SetBypass(false)
	if got := p.Process(-1); math.Abs(float64(got)+1) > 0.01 {
		t.Errorf("a sample after it is on the sound is %g, want nearly -1", got)
	}
}

func TestEveryEffectsControlIsTheBays(t *testing.T) {
	e := NewEffects()
	e.Switch(true)
	for _, m := range []*RackModule{&moduleEffects, &moduleWobbulator} {
		for d := range m.Controls {
			if d.ID != EffectsSourceID && !e.Set(d.ID, 1) {
				t.Errorf("%s sets nothing of the bay's", d.ID)
			}
		}
	}
	if e.Sound.Voicing.Shapes() != true || e.Sound.Room == (keysynth.Room{}) {
		t.Error("the knobs set nothing")
	}
}

// One sample that is no sound, from a capture or a file, is gone a moment later.
func TestASampleThatIsNoSoundDoesNotStayInTheEffects(t *testing.T) {
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1e30} {
		e, s := NewEffects(), NewEffectsSound(48000)
		e.Switch(true)
		e.Wob.SetBypass(false)
		l, r := make([]float32, 480), make([]float32, 480)
		for block := range 1000 {
			clear(l)
			clear(r)
			if block == 0 {
				l[100], r[200] = float32(bad), float32(bad)
			}
			s.Run(e, 1, l, r)
		}
		for i := range l {
			if !(math.Abs(float64(l[i])) < 0.01 && math.Abs(float64(r[i])) < 0.01) {
				t.Fatalf("ten seconds after %g the effects give %g and %g", bad, l[i], r[i])
			}
		}
	}
}
