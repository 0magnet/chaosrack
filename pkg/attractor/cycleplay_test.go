package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// A figure's waveform is no louder than the loudest flow. One that is not is
// played as it is, however strong the part of it too low to hear.
func TestCyclePlayIsNoLouderThanAFlow(t *testing.T) {
	wave := func(hz, high float64) beampath.Cycle {
		c := beampath.Cycle{Hz: hz, Places: make([]beampath.Point, 1000)}
		for i := range c.Places {
			v := high * math.Sin(2*math.Pi*float64(i)/1000)
			c.Places[i] = beampath.Point{v, v, 0}
		}
		return c
	}
	for _, w := range []struct {
		name    string
		c       beampath.Cycle
		lowered bool
	}{
		{"loud", wave(4000, 1), true},
		{"quiet", wave(4000, 0.2), false},
		{"too low to hear", wave(20, 1), false},
	} {
		level := cycleLevel(w.c)
		if (level < 1) != w.lowered || level <= 0 {
			t.Errorf("%s is played at %v", w.name, level)
		}
		if got := cycleLoudness(w.c) + 20*math.Log10(level); got > cycleLoudest+0.01 {
			t.Errorf("%s has %v LUFS, more than %v", w.name, got, cycleLoudest)
		}
		var out [3][]float32
		for k := range out {
			out[k] = make([]float32, 9600)
		}
		CyclePlay(&out, w.c, 0, 1, 1, 48000)
		peak := 0.0
		for _, v := range out[0] {
			peak = math.Max(peak, float64(v))
		}
		if want := w.c.Places[250][0] * level; math.Abs(peak-want) > 0.01 {
			t.Errorf("%s peaks at %v, want %v", w.name, peak, want)
		}
	}
}
