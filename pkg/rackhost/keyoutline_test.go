package rackhost

import (
	"math"

	"strings"
	"testing"
	"time"

	"github.com/0magnet/go-dsp/fft"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// outlineRack is a rack on model, seen as it is, whose Keys play an outline
// and are all that the speakers and the rack's signal have.
func outlineRack(t *testing.T, model string, kv ...string) *Rack {
	t.Helper()
	r := newRack(t)
	set(t, r, "mix-rl-ky", "1", "mix-rr-ky", "1", "mix-rl-cl", "0", "mix-rr-cr", "0", "auto-rotate", "0")
	if err := r.ModelSelect(model); err != nil {
		t.Fatal(err)
	}
	set(t, r, kv...)
	set(t, r, "syn-preset", keysynth.ShapeOutline)
	return r
}

// outlinePlay is n samples of midi held on r, left and right at the speakers.
func outlinePlay(r *Rack, n int, midis ...int) (l, rt []float32) {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range midis {
		s.keys.down(m, 0)
	}
	l, rt = make([]float32, n), make([]float32, n)
	for i := 0; i < n; i += 480 {
		s.render(l[i:min(i+480, n)], rt[i:min(i+480, n)])
	}
	return l, rt
}

// outlineAway is how far l against r is from c turned by turn, of c's reach,
// a note at hz sounding: at the size and the lateness that suit it best, the
// filter having held it up a little.
func outlineAway(c *outline.Cycle, turn [3][3]float64, l, r []float32, hz float64) float64 {
	loud := c.Loudness()
	m := loud.Mix(turn)
	best := math.Inf(1)
	n := int(4 * sampleRate / hz)
	from := len(l) - n
	for late := 0.0; late < 30; late += 0.25 {
		var xy, xx, reach float64
		at := make([][2]float64, n)
		for i := range at {
			x, y := m.Of(c.At((float64(from+i) - late) * hz / sampleRate / float64(max(c.Note, 1))))
			at[i] = [2]float64{x, y}
			xy += x*float64(l[from+i]) + y*float64(r[from+i])
			xx += x*x + y*y
			reach = max(reach, math.Hypot(x, y))
		}
		worst := 0.0
		for i, p := range at {
			worst = max(worst, math.Hypot(float64(l[from+i])*xx/xy-p[0], float64(r[from+i])*xx/xy-p[1]))
		}
		best = min(best, worst/reach)
	}
	return best
}

func TestTheKeysDrawTheModelsOutline(t *testing.T) {
	for _, k := range []struct {
		model string
		kv    []string
	}{
		{"lissajou", nil},
		{"polyhedron", []string{"polyhedron-dim", "2", "polyhedron-p", "4"}},
		{"polyhedron", []string{"polyhedron-p", "4", "polyhedron-q", "3"}},
	} {
		r := outlineRack(t, k.model, k.kv...)
		r.viewAngle = [3]float64{0.5, 0.3, 0.2}
		r.outlineLook()
		if err := r.SoundErr(); err != nil {
			t.Fatal(err)
		}
		l, rt := outlinePlay(r, sampleRate/2, 48)
		turn := rotX(0.5).mul(rotY(0.3)).mul(rotZ(0.2))
		away := outlineAway(r.outline.Cycle, turn, l, rt, keysynth.Hz(48))
		t.Logf("%s %v: %.3f off", k.model, k.kv, away)
		if away > 0.05 {
			t.Errorf("%s %v: left against right is %.3f off the outline", k.model, k.kv, away)
		}
	}
}

// outlineNotes is the strongest three frequencies of l and r together, in
// order of pitch.
func outlineNotes(l, r []float32) (hz [3]float64) {
	n := 1 << 17
	s := make([]float64, n/2)
	for _, x := range [][]float32{l, r} {
		windowed := make([]float64, n)
		for i := range min(n, len(x)) {
			windowed[i] = float64(x[i]) * (0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(min(n, len(x)))))
		}
		for b, h := range fft.FFTReal(windowed)[:n/2] {
			s[b] += real(h)*real(h) + imag(h)*imag(h)
		}
	}
	for k := range hz {
		top := 0
		for b := range s {
			if s[b] > s[top] {
				top = b
			}
		}
		hz[k] = float64(top) * sampleRate / float64(n)
		for b := max(top-60, 0); b < min(top+60, len(s)); b++ {
			s[b] = 0
		}
	}
	for range hz {
		for i := range 2 {
			if hz[i] > hz[i+1] {
				hz[i], hz[i+1] = hz[i+1], hz[i]
			}
		}
	}
	return hz
}

// A C major held on the piano in front of each model that draws a sound is
// frozen, and C alone then sounds the three notes. The link and a saved preset
// bring it back.
func TestAFrozenCMajorPlaysItsThreeNotes(t *testing.T) {
	for _, model := range []string{"quad", "soundtube", "takens"} {
		r := outlineRack(t, model)
		r.StoreSet(mapStore{})
		set(t, r, "syn-preset", "piano")
		set(t, r, attractor.OutlineFreezeID, "1")
		if err := r.SoundErr(); err == nil || !strings.Contains(err.Error(), "hold a chord") {
			t.Errorf("%s: with nothing sounding FREEZE says %v", model, err)
		}
		outlinePlay(r, sampleRate/2, 48, 52, 55)
		for range 20 {
			outlinePlay(r, sampleRate/60)
			if model != "takens" {
				r.mu.Lock()
				r.soundFigure(model)
				r.mu.Unlock()
			}
		}
		set(t, r, attractor.OutlineFreezeID, "1")
		if err := r.SoundErr(); err != nil {
			t.Fatalf("%s: %v", model, err)
		}
		code := r.value(attractor.OutlineFrozenID)
		if !strings.HasPrefix(code, "4-5-6") || r.value(attractor.OutlineFreezeID) != "1" || r.value("syn-preset") != keysynth.ShapeOutline {
			t.Fatalf("%s: froze %q, FREEZE %s, PRST %s", model, code, r.value(attractor.OutlineFreezeID), r.value("syn-preset"))
		}
		if _, skipped, _, err := r.LinkLoad("#xy&yz=outline&yol="+code, false); err != nil || len(skipped) > 0 {
			t.Fatal(skipped, err)
		}
		if got := r.value(attractor.OutlineFrozenID); got != code {
			t.Errorf("%s: the link brings back %q", model, got)
		}
		r2 := outlineRack(t, "xy", attractor.OutlineFrozenID, code)
		l, rt := outlinePlay(r2, 3*sampleRate, 48)

		c := keysynth.Hz(48)
		for i, hz := range outlineNotes(l, rt) {
			if want := c * float64(4+i) / 4; math.Abs(hz-want) > 0.6 {
				t.Errorf("%s: note %d is at %.1f Hz, want %.1f", model, i, hz, want)
			}
		}
	}
}

func TestTheOutlineInPresetsAndResets(t *testing.T) {
	r := outlineRack(t, "polyhedron")
	r.StoreSet(mapStore{})
	set(t, r, attractor.OutlineFreezeID, "1")
	code := r.value(attractor.OutlineFrozenID)
	if code == "" {
		t.Fatal("nothing frozen")
	}
	set(t, r, synthPresetField, "cube")
	r.mu.Lock()
	if !r.press("btn " + synthPresetSaveID) {
		t.Fatal("not saved")
	}
	r.mu.Unlock()
	set(t, r, attractor.OutlineFreezeID, "0", "syn-preset", "piano")
	if got := r.value(attractor.OutlineFrozenID); got != "" {
		t.Errorf("let go, %q is frozen", got)
	}
	set(t, r, "syn-preset", keysynth.UserPresetOption("cube"))
	if got := r.value(attractor.OutlineFrozenID); got != code || r.value(attractor.OutlineFreezeID) != "1" {
		t.Errorf("the preset brings back %q, FREEZE %s", got, r.value(attractor.OutlineFreezeID))
	}
	if _, _, _, err := r.LinkLoad("#polyhedron", false); err != nil {
		t.Fatal(err)
	}
	if got := r.value(attractor.OutlineFrozenID); got != "" || r.value(attractor.OutlineShapeID) != "sine" {
		t.Errorf("a link without it leaves %q", got)
	}
}

// A model with no closed curve says why, and one played before it goes on
// being played.
func TestTheOutlineOfAModelWithNone(t *testing.T) {
	r := outlineRack(t, "lorenz")
	r.outlineLook()
	if err := r.SoundErr(); err == nil || !strings.Contains(err.Error(), "never closes") {
		t.Errorf("the Lorenz says %v", err)
	}
	if l, _ := outlinePlay(r, sampleRate/10, 60); outlineLevel(l) != 0 {
		t.Error("the Lorenz sounds")
	}
	r = outlineRack(t, "polyhedron")
	r.outlineLook()
	if err := r.ModelSelect("lorenz"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond) // it is not looked at more often
	r.outlineLook()
	if r.value(attractor.OutlineFrozenID) == "" || r.SoundErr() != nil {
		t.Errorf("the polyhedron is not held: %v", r.SoundErr())
	}
	if l, _ := outlinePlay(r, sampleRate/10, 60); outlineLevel(l) == 0 {
		t.Error("the polyhedron no longer sounds")
	}
}

func outlineLevel(x []float32) float64 {
	sum := 0.0
	for _, y := range x {
		sum += float64(y) * float64(y)
	}
	return math.Sqrt(sum / float64(len(x)))
}

// With the fan open a note's figure is turned and keeps its shape, and with
// the pan it is turned as it goes: neither changes how far any point of it is
// from the middle.
func TestTheFanTurnsTheFigure(t *testing.T) {
	far := func(kv ...string) []float64 {
		r := outlineRack(t, "polyhedron", kv...)
		r.outlineLook()
		l, rt := outlinePlay(r, sampleRate/2, 48, 60)
		out := make([]float64, 4800)
		for i := range out {
			j := len(l) - len(out) + i
			out[i] = math.Hypot(float64(l[j]), float64(rt[j]))
		}
		return out
	}
	still, panned := far(), far("syn-pan", "1", "syn-prat", "1")
	for i := range still {
		if math.Abs(still[i]-panned[i]) > 1e-3 {
			t.Fatalf("point %d is %v from the middle, panned %v", i, still[i], panned[i])
		}
	}
}

// A key still down from the outline sounds the new shape when struck again.
func TestAKeyOfTheOutlineStruckAgainTakesTheNewShape(t *testing.T) {
	r := outlineRack(t, "polyhedron")
	r.outlineLook()
	outlinePlay(r, sampleRate/10, 48)
	set(t, r, "syn-preset", "sine")
	r.sound.mu.Lock()
	r.sound.keys.play(48, 127, 0, sampleRate)
	r.sound.mu.Unlock()
	outlinePlay(r, sampleRate/10)
	if v := r.sound.keys.voices; len(v) != 1 || v[0].lines != nil {
		t.Errorf("%d notes sound, and the last is still the outline", len(v))
	}
}
