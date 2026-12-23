package keysynth

import (
	"math"
	"testing"
)

func TestALevelGlidesAndLands(t *testing.T) {
	var g LevelGlide
	share := LevelGlideShare(48000, LevelGlideSeconds)
	if got := g.Next(0.8, share); got != 0.8 {
		t.Fatalf("it starts at %v, not where the knob is", got)
	}
	was := 0.8
	for range 48000 / 5 {
		at := g.Next(0, share)
		if math.Abs(at-was) > 0.8*share*1.001 {
			t.Fatalf("a step of %v", was-at)
		}
		was = at
	}
	if g.At() != 0 {
		t.Errorf("it is at %v after a fifth of a second", g.At())
	}
}

// Turning the echo or the reverb of a sounding room makes no click.
func TestTurningTheRoomDoesNotClick(t *testing.T) {
	const sr = 48000
	at := func(k float64) Room {
		return Room{Echo: 0.8 * k, Time: 0.1 + 0.3*k, Feedback: 0.6 * k, Verb: 0.8 * k, Size: 1}
	}
	for _, turned := range [][2]Room{{at(0.2), at(1)}, {at(1), at(0.2)}, {at(1), {Time: 0.4, Size: 1}}, {at(1), {Echo: 0.8, Time: 0.4, Feedback: 0.6, Verb: 0.8, Size: 3}}} {
		s := NewRoomSound(sr)
		n, worst, w1, w2, w3 := 0, 0.0, 0.0, 0.0, 0.0
		for f := range 60 {
			r := turned[0]
			if f >= 40 {
				r = turned[1]
			}
			buf := make([]float32, sr/50)
			for i := range buf {
				buf[i] = float32(0.3 * math.Sin(2*math.Pi*220*float64(n)/sr))
				n++
			}
			s.Add(r, buf)
			for _, x := range buf {
				y := float64(x)
				if n > 30*sr/50 {
					worst = max(worst, math.Abs(y-3*w1+3*w2-w3))
				}
				w1, w2, w3 = y, w1, w2
			}
		}
		if worst > 0.05 {
			t.Errorf("from %+v to %+v: a click of %.3f", turned[0], turned[1], worst)
		}
	}
}
