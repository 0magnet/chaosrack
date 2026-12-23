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

// A large jump of the echo's time keeps the echo's pitch: sliding there, it
// was a whoop.
func TestTheEchoKeepsItsPitchWhenItsTimeJumps(t *testing.T) {
	const sr, hz, block = 48000, 441, 480
	s := NewRoomSound(sr)
	n := 0
	for f := range 400 {
		r := Room{Echo: 1, Time: 0.1}
		if f >= 200 {
			r.Time = 1.5
		}
		buf := make([]float32, block)
		dry := make([]float32, block)
		for i := range buf {
			buf[i] = float32(0.3 * math.Sin(2*math.Pi*hz*float64(n)/sr))
			dry[i] = buf[i]
			n++
		}
		s.Add(r, buf)
		if f < 20 {
			continue
		}
		rises := 0
		for i := 1; i < block; i++ {
			if buf[i-1]-dry[i-1] < 0 && buf[i]-dry[i] >= 0 {
				rises++
			}
		}
		if rises < 3 || rises > 5 {
			t.Fatalf("block %d has %d waves of the echo, not about 4.4", f, rises)
		}
	}
}

// What rings on fades when its knob takes it away: it was cut.
func TestTheRoomsTailFades(t *testing.T) {
	const sr, block = 48000, 480
	loud := func(from, to Room) float64 {
		s := NewRoomSound(sr)
		sum := 0.0
		for f := range 40 {
			r := from
			if f >= 30 {
				r = to
			}
			buf := make([]float32, block)
			for i := range buf {
				if f < 20 {
					buf[i] = float32(0.3 * math.Sin(2*math.Pi*330*float64(f*block+i)/sr))
				}
			}
			s.Add(r, buf)
			if f >= 32 && f < 36 {
				for _, x := range buf {
					sum += float64(x) * float64(x)
				}
			}
		}
		return math.Sqrt(sum)
	}
	verb, echo := Room{Verb: 1, Size: 3}, Room{Echo: 1, Time: 0.05, Feedback: 0.95, Size: 1}
	for _, turned := range [][2]Room{
		{verb, {Verb: 1, Size: 1}},
		{verb, {Size: 3}},
		{echo, {Time: 0.05, Feedback: 0.95, Size: 1}},
	} {
		if was, now := loud(turned[0], turned[0]), loud(turned[0], turned[1]); now < 0.5*was {
			t.Errorf("from %+v to %+v: the tail falls from %.3f to %.3f within fifty milliseconds", turned[0], turned[1], was, now)
		}
	}
}
