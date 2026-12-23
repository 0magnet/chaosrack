package rackhost

import (
	"encoding/base64"
	"math"
	"reflect"
	"slices"

	"strconv"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/looper"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

const loopBlock = 512 // the native rack's buffer, 10.67 ms

// loopSound is the sound of a rack with the Keys and the layers on both speakers.
func loopSound(t testing.TB) *sound { return loopRackNew(t).sound }

func loopRackNew(t testing.TB) *Rack {
	t.Helper()
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	s := r.sound
	for side := range 2 {
		clear(s.spk[side][:])
		for src := srcTM; src < nSources; src++ {
			if src >= srcW && src < srcL1 {
				continue
			}
			s.spk[side][src] = 1
		}
	}
	return r
}

// loopRun renders sec seconds a block at a time and gives the left speaker.
func loopRun(s *sound, sec float64) []float32 {
	var out []float32
	l, r := make([]float32, loopBlock), make([]float32, loopBlock)
	for range int(math.Round(sec * sampleRate / loopBlock)) {
		clear(l)
		clear(r)
		s.render(l, r)
		out = append(out, l...)
	}
	return out
}

// loopHit strikes a key for dur seconds.
func loopHit(s *sound, midi int, dur float64) {
	s.keys.play(midi, 100, 0, int(dur*sampleRate))
	loopRun(s, dur)
}

func loopPeak(x []float32) float64 {
	p := 0.0
	for _, v := range x {
		p = max(p, math.Abs(float64(v)))
	}
	return p
}

// loopRecorded is a sound that repeats two seconds with one note in them.
func loopRecorded(t testing.TB) *sound {
	s := loopSound(t)
	s.loop.loop.Press(s.player.now())
	loopHit(s, 60, 0.3)
	loopRun(s, 1.7)
	s.loop.loop.Press(s.player.now())
	return s
}

func TestLooperPlaysAgain(t *testing.T) {
	s := loopRecorded(t)
	for round := range 3 {
		x := loopRun(s, 2)
		if on, off := loopPeak(x[:sampleRate/4]), loopPeak(x[sampleRate*3/2:sampleRate*7/4]); on < 0.01 || off > on/100 {
			t.Errorf("round %d: %.4f where the note is, %.6f where it is not", round, on, off)
		}
	}
	if n := len(s.keys.voices); n != 0 {
		t.Errorf("the Keys have %d voices, the loop's notes are its own", n)
	}
}

func TestLooperLayerKeepsItsSound(t *testing.T) {
	s := loopRecorded(t)
	was := s.keys.p.State()
	s.keys.p.Brgt /= 2
	loopRun(s, 1)
	if got := s.loop.layers[0].keys.p.State(); got != was {
		t.Errorf("the layer plays %q, it was begun with %q", got, was)
	}
}

func TestLooperStopAndClearLeaveNothing(t *testing.T) {
	for _, press := range []string{looper.ControlStop, looper.ControlClear, looper.ControlUndo} {
		s := loopRecorded(t)
		loopRun(s, 0.1) // inside the note
		if !s.loop.layers[0].keys.sounding() {
			t.Fatal("the layer is silent before the press")
		}
		s.loopPress(press)
		loopRun(s, 4)
		if s.loop.sounding() {
			t.Errorf("%s: the loop still sounds 4 s later", press)
		}
		if p := loopPeak(loopRun(s, 2)); p != 0 {
			t.Errorf("%s: %.6f is left over", press, p)
		}
	}
}

func TestLooperStopHasNoClick(t *testing.T) {
	s := loopRecorded(t)
	x := loopRun(s, 0.1)
	steady := loopStep(x[len(x)/2:])
	s.loopPress(looper.ControlStop)
	if got := loopStep(append(x[len(x)-1:], loopRun(s, 0.2)...)); got > 1.5*steady {
		t.Errorf("a step of %.4f at STOP, the note's own are %.4f", got, steady)
	}
}

// loopStep is the largest step from a sample to the next.
func loopStep(x []float32) float64 {
	m := 0.0
	for i := 1; i < len(x); i++ {
		m = max(m, math.Abs(float64(x[i]-x[i-1])))
	}
	return m
}

func TestLooperLimiterHolds(t *testing.T) {
	s := loopFull(t, 8)
	l, r := make([]float32, loopBlock), make([]float32, loopBlock)
	loud := 0.0
	for range 4 * sampleRate / loopBlock {
		clear(l)
		clear(r)
		s.render(l, r)
		loud = max(loud, loopPeak(l))
		s.limiter.Limit(l, r, sampleRate)
		if p := max(loopPeak(l), loopPeak(r)); p > 1 {
			t.Fatalf("%.3f past the limiter", p)
		}
	}
	if loud < 1 {
		t.Errorf("the layers reach %.2f, not enough to try the limiter", loud)
	}
}

// loopFull is a sound with four layers, each holding chords of notes keys.
func loopFull(t testing.TB, notes int) *sound {
	s := loopSound(t)
	for i := range looper.LayersMost {
		s.loopPress(looper.ControlPress)
		for range 4 {
			for k := range notes {
				s.keys.play(36+12*i+2*k, 127, 0, sampleRate/2)
			}
			loopRun(s, 0.5)
		}
		s.loopPress(looper.ControlPress)
	}
	if n := s.loop.loop.Layers(); n != looper.LayersMost {
		t.Fatalf("%d layers", n)
	}
	loopRun(s, 2)
	return s
}

func BenchmarkLooperBlock(b *testing.B) {
	for _, c := range []struct {
		name string
		make func() *sound
	}{
		{"silent", func() *sound { return loopSound(b) }},
		{"four layers of 1 note", func() *sound { return loopFull(b, 1) }},
		{"four layers of 4 notes", func() *sound { return loopFull(b, 4) }},
	} {
		b.Run(c.name, func(b *testing.B) {
			s := c.make()
			l, r := make([]float32, loopBlock), make([]float32, loopBlock)
			b.ResetTimer()
			for b.Loop() {
				s.render(l, r)
			}
		})
	}
}

// loopFigures plans the four cells of model key, one a layer.
func loopFigures(t *testing.T, r *Rack, key string) []cellPlan {
	t.Helper()
	s := r.sound
	set(t, r, "mode-select", key)
	set(t, r, "view-n", "2") // four cells
	ids, _ := attractor.GridSweepTargets(key, false)
	set(t, r, "sweep-p", strconv.Itoa(slices.Index(ids, attractor.SweepLoop)))
	var plans []cellPlan
	for range 6 { // the first look opens the layers' own hearing
		loopRun(s, 0.1)
		r.mu.Lock()
		plans = r.planCells(key, r.gridNow(800, 600))
		r.mu.Unlock()
	}
	return plans
}

func TestLooperLayersHaveFiguresOfTheirOwn(t *testing.T) {
	for _, key := range []string{"takens", "stereo", "polar", "quad", "soundtube"} {
		r := loopRackNew(t)
		s := r.sound
		s.loop.loop.Press(s.player.now())
		loopHit(s, 48, 1)
		s.loop.loop.Press(s.player.now()) // plays
		s.loop.loop.Press(s.player.now()) // the second layer
		loopHit(s, 67, 1)
		s.loop.loop.Press(s.player.now())
		plans := loopFigures(t, r, key)
		if len(plans) != 4 || plans[0].empty || plans[1].empty || !plans[2].empty || !plans[3].empty {
			t.Fatalf("%s: %d cells, or not the first two filled", key, len(plans))
		}
		// apart is how far two cells' figures are from one another.
		apart := func(i, j int) float64 {
			a, b, m := plans[i].fig.Points, plans[j].fig.Points, 0.0
			for k := range min(len(a), len(b)) {
				for axis := range 3 {
					m = max(m, math.Abs(float64(a[k][axis]-b[k][axis])))
				}
			}
			return m
		}
		if plans[0].fig.Surface != nil { // the sound is on it, not in the points
			same := func(i, j int) bool { return reflect.DeepEqual(plans[i].fig.Surface, plans[j].fig.Surface) }
			if same(0, 1) {
				t.Errorf("%s: layers 1 and 2 are the same", key)
			}
			continue
		}
		if a := apart(0, 1); a < 0.1 {
			t.Errorf("%s: layers 1 and 2 are %.4f apart", key, a)
		}
		for i, p := range plans[:2] {
			if p.gradient.Colors != 3 || p.gradient.Mid != attractor.LoopTints[i].Mid {
				t.Errorf("%s: cell %d is not in its layer's color", key, i)
			}
		}
	}
}

// The cell of the layer being played draws the Keys as they are played, not
// only from the next time round.
func TestLooperHandHasAFigure(t *testing.T) {
	r := loopRackNew(t)
	s := r.sound
	s.loopPress(looper.ControlPress)
	s.keys.play(60, 100, 0, sampleRate)
	plans := loopFigures(t, r, "takens") // while the first layer is recorded
	if plans[0].empty || !plans[1].empty || plans[0].gradient.Mid != attractor.LoopTints[0].Mid {
		t.Fatal("the first layer has not the only cell, in its color")
	}
	far := 0.0
	for _, p := range plans[0].fig.Points {
		far = max(far, math.Abs(p[0]))
	}
	if far < 0.05 {
		t.Errorf("what is played reaches %.4f in its cell", far)
	}
}

func TestLooperLinkLoadsStopped(t *testing.T) {
	s := loopRecorded(t)
	s.mu.Lock()
	link := "#lorenz&" + attractor.LinkLoop + "=" + base64.RawURLEncoding.EncodeToString(s.loop.loop.Encode())
	s.mu.Unlock()
	rack := loopRackNew(t)
	fresh := rack.sound
	if _, skipped, _, err := rack.LinkLoad(link, false); err != nil || len(skipped) > 0 {
		t.Fatalf("skipped %q: %v", skipped, err)
	}
	if st := fresh.loop.loop.State(); st != looper.Stopped {
		t.Fatalf("the link's loop is %v, not stopped", st)
	}
	if p := loopPeak(loopRun(fresh, 2)); p != 0 {
		t.Errorf("the link sounds by itself: %.4f", p)
	}
	fresh.loopPress(looper.ControlPress)
	if p := loopPeak(loopRun(fresh, 2)); p < 0.01 {
		t.Errorf("the link's loop plays %.4f", p)
	}
	// The same link again does not stop it.
	if _, _, _, err := rack.LinkLoad(link, false); err != nil {
		t.Fatal(err)
	}
	if st := fresh.loop.loop.State(); st != looper.Playing {
		t.Errorf("the same link again leaves the loop %v", st)
	}
}

// Overlaid, every layer's figure is drawn, in the layer's color, over the one
// before it.
func TestLooperLayersAreDrawnOverOneAnother(t *testing.T) {
	o, err := NewOffline(30)
	if err != nil {
		t.Fatal(err)
	}
	s := o.r.sound
	for i, midi := range []int{48, 67} {
		s.loop.loop.Press(s.player.now())
		loopHit(s, midi, 1)
		s.loop.loop.Press(s.player.now())
		if s.loop.loop.Layers() != i+1 {
			t.Fatalf("%d layers", s.loop.loop.Layers())
		}
	}
	ids, _ := attractor.GridSweepTargets("takens", false)
	set(t, o.r, "mode-select", "takens")
	set(t, o.r, "grid-ovl", "1")
	set(t, o.r, "view-n", "2")
	set(t, o.r, "sweep-p", strconv.Itoa(slices.Index(ids, attractor.SweepLoop)))
	var img *rackpic.Image
	for range 20 {
		if img, _, _, err = o.Frame(320, 180, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	green, orange := 0, 0
	for i := 0; i < len(img.Px); i += 3 {
		switch r, b := img.Px[i], img.Px[i+2]; {
		case r > 100 && b < 80:
			orange++
		case r < 60 && b > 40 && img.Px[i+1] > 100:
			green++
		}
	}
	if green < 20 || orange < 20 {
		t.Errorf("%d pixels in the first layer's color and %d in the second's", green, orange)
	}
}
