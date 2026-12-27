package attractor

import (
	"math"
	"slices"
	"strings"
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
var effectsUp = map[string]func(b *effectsBay){
	"wobbulator": func(b *effectsBay) { b.set("fvf-wave", "1") },
	"drive":      func(b *effectsBay) { b.set("fx-driv", "0.7") },
	"fold":       func(b *effectsBay) { b.set("fx-fold", "0.7") },
	"vowel":      func(b *effectsBay) { b.set("fx-vowl", "1") },
	"echo":       func(b *effectsBay) { b.set("fx-etim", "0.02"); b.set("fx-echo", "0.6") },
	"reverb":     func(b *effectsBay) { b.set("fx-verb", "0.6") },
}

// effectsBay is the bay with its panel, and a sound going through it.
type effectsBay struct {
	*Effects
	panel *EffectPanel
	sound *EffectsSound
	at    int     // samples so far
	now   float64 // the panel's seconds
	last  float32
}

func newEffectsBay() *effectsBay {
	return &effectsBay{Effects: NewEffects(), panel: NewEffectPanel(), sound: NewEffectsSound(48000)}
}

// set turns control id to v, ten seconds after the last.
func (b *effectsBay) set(id, v string) {
	b.now += 10
	b.Take(id, v)
	b.sets(b.panel.Turn(id, v, b.now))
}

func (b *effectsBay) sets(sets []EffectSet) {
	for _, s := range sets {
		b.Take(s.ID, s.Value)
	}
}

// run is blocks blocks of tones through it: the largest step between two samples
// on the left, and by how much each side is not as it went in at the most.
func (b *effectsBay) run(blocks int, hzL, hzR float64) (step float64, changed [2]float64) {
	const block = 512
	for range blocks {
		l, r := effectsTone(hzL, b.at, block), effectsTone(hzR, b.at, block)
		wantL, wantR := effectsTone(hzL, b.at, block), effectsTone(hzR, b.at, block)
		for c := range b.sound.Sides.Model {
			b.sound.Sides.Model[c] = effectsTone([]float64{61, 83, 47}[c], b.at, block)
		}
		b.at += block
		b.sound.Run(b.Effects, b.Heard(), l, r)
		for i := range l {
			step = max(step, math.Abs(float64(l[i]-b.last)))
			b.last = l[i]
			changed[0] = max(changed[0], math.Abs(float64(l[i]-wantL[i])))
			changed[1] = max(changed[1], math.Abs(float64(r[i]-wantR[i])))
		}
	}
	return step, changed
}

func TestAtRestTheEffectsChangeNothing(t *testing.T) {
	for name, sets := range map[string][]string{
		"as it opens":     nil,
		"source off":      {"fx-driv", "1", "fx-echo", "1", "fx-verb", "1", "fx-phs-dpth", "1", "fvf-wave", "0"},
		"nothing up":      {EffectsSourceID, EffectsAll, EffectsLevelID, "2"},
		"dry":             {EffectsSourceID, EffectsAll, "fx-driv", "1", EffectsWetID, "0"},
		"switched as was": {EffectsSwitch, "0", "fx-tap-on", "0", "fx-tap-stop", "1"},
	} {
		b := newEffectsBay()
		for i := 0; i < len(sets); i += 2 {
			b.set(sets[i], sets[i+1])
		}
		if _, changed := b.run(8, 300, 500); changed != [2]float64{} {
			t.Errorf("%s: the sound is changed by %v", name, changed)
		}
		if b.sound.tone != nil {
			t.Errorf("%s: it is worked out all the same", name)
		}
	}
}

// Each effect changes both sides, each from its own, and once it is off again
// the sound is as it was.
func TestEachEffectChangesBothSides(t *testing.T) {
	for name, up := range effectsUp {
		b := newEffectsBay()
		b.set(EffectsSourceID, EffectsAll)
		up(b)
		if _, changed := b.run(96, 300, 500); changed[0] < 0.01 || changed[1] < 0.01 {
			t.Errorf("%s changes left by %g and right by %g", name, changed[0], changed[1])
		}
		for _, id := range append(slices.Clone(effectsOwnLeads), "fvf-wave") {
			b.set(id, leadControl(id).Off)
		}
		b.run(200, 300, 500)
		if _, changed := b.run(8, 300, 500); changed != [2]float64{} {
			t.Errorf("%s is still in it by %v after it is off", name, changed)
		}
	}
}

// Every effect goes on and off by its knob and by its old name without a click,
// and off it is bit for bit the sound that went in.
func TestEveryLeadGoesOnAndOffWithoutAClick(t *testing.T) {
	for id := range effectLeadIDs {
		if strings.HasPrefix(id, PictureEffectControls) {
			continue
		}
		b := newEffectsBay()
		b.set(EffectsSourceID, EffectsAll)
		if id == EffectsSourceID {
			b.set("fx-driv", "0.5")
		}
		plain, _ := b.run(8, 100, 100)
		stood := plain
		for range 3 {
			b.now += 10
			b.sets(b.panel.Toggle(id))
			turning, _ := b.run(6, 100, 100)
			stands, _ := b.run(90, 100, 100)
			if turning > 1.6*max(stood, stands) {
				t.Errorf("%s: a step of %.4f as it goes to %s, %.4f before and %.4f after", id, turning, b.panel.Value(id), stood, stands)
			}
			stood = stands
		}
		if b.panel.On(id) {
			b.sets(b.panel.Toggle(id))
			if turning, _ := b.run(6, 100, 100); turning > 1.6*max(plain, stood) {
				t.Errorf("%s: a step of %.4f as it goes off", id, turning)
			}
		}
		b.run(200, 100, 100)
		if _, changed := b.run(8, 100, 100); changed != [2]float64{} {
			t.Errorf("%s: off, the sound is changed by %v", id, changed)
		}
	}
}

// With WET full and MIX full the sound going in is gone: a ring modulator on a
// carrier of its own gives the sums and the differences alone.
func TestAtFullWetNoneOfTheDrySoundIsLeft(t *testing.T) {
	const rate, n = 48000.0, 48000
	e, s := NewEffects(), NewEffectsSound(rate)
	e.Wob.SetBypass(false)
	e.Source = EffectsAll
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
// as it is turned than while each setting stands.
func TestTurningTheEffectsDoesNotClick(t *testing.T) {
	b := newEffectsBay()
	b.set(EffectsSwitch, "1")
	stood, _ := b.run(20, 100, 100)
	for _, do := range [][2]string{
		{"fx-driv", "0.5"}, {EffectsSwitch, "0"}, {EffectsSwitch, "1"}, {EffectsWetID, "0.3"}, {"fx-vowl", "0.5"}, {"fx-driv", "0"},
		{"fx-echo", "0.5"}, {EffectsLevelID, "0.4"}, {"fx-echo", "0"}, {"fx-vowl", "0"}, {EffectsLevelID, "1"},
	} {
		b.set(do[0], do[1])
		turning, _ := b.run(4, 100, 100)
		stands, _ := b.run(60, 100, 100)
		if turning > 1.5*max(stood, stands) {
			t.Errorf("a step of %g as %s goes to %s, %g before and %g after", turning, do[0], do[1], stood, stands)
		}
		stood = stands
	}
}

// LEVEL is how loud the effects are, and leaves what WET lets by as it is.
func TestLevelIsTheEffectsOwn(t *testing.T) {
	loud := func(level, wet string) float64 {
		b := newEffectsBay()
		for _, s := range [][2]string{{EffectsSourceID, EffectsAll}, {EffectsLevelID, level}, {EffectsWetID, wet}, {"fvf-mix", "0"}, {"fvf-wave", "0"}} {
			b.set(s[0], s[1])
		}
		b.run(100, 300, 300)
		l, r := effectsTone(300, b.at, 9600), effectsTone(300, b.at, 9600)
		b.sound.Sides.Model = [3][]float32{}
		b.sound.Run(b.Effects, b.Heard(), l, r)
		return effectsLevel(l, 300, 48000)
	}
	if got := loud("2", "1"); math.Abs(got-0.6) > 0.01 {
		t.Errorf("at 2 a sound of 0.3 is %g", got)
	}
	if got := loud("0", "0.5"); math.Abs(got-0.15) > 0.005 {
		t.Errorf("at 0 and half wet a sound of 0.3 is %g", got)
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
	e.Source = EffectsAll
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
		e.Source = EffectsAll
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
