package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/looper"
)

const loopBlock = 512 // the native rack's buffer, 10.67 ms

// loopSound is a sound with the Keys and the layers on both speakers.
func loopSound(t testing.TB) *sound {
	t.Helper()
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	s := r.sound
	for side := range 2 {
		clear(s.spk[side][:])
		for src := srcTM; src < nSources; src++ {
			s.spk[side][src] = 1
		}
	}
	return s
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
func loopHit(s *sound, midi int, dur float64) []float32 {
	s.keys.play(midi, 100, 0, int(dur*sampleRate))
	return loopRun(s, dur)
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
