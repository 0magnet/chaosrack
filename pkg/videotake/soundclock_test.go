//go:build !js

package videotake

import (
	"math"
	"testing"
	"time"
)

// A speaker whose clock runs two parts in a thousand fast, asking for its sound in
// uneven stretches, pulls the picture with it: after ten minutes a frame is still at the
// newest sample made.
func TestThePictureFollowsTheSpeakersClock(t *testing.T) {
	const rate, drift = 48000, 1.002
	start := time.Unix(1000, 0)
	c := soundClock{rate: rate, start: start}
	stretches := []int{2400, 480, 1200, 960, 480}
	played, next := 0.0, 0.1 // seconds of the speakers', and when they ask again
	worst := 0.0
	last := -1.0
	for frame := range 60 * 600 {
		now := float64(frame) / 60
		for next <= now {
			n := stretches[int(played*7)%len(stretches)]
			c.fill(n, start.Add(time.Duration(next*float64(time.Second))))
			played += float64(n) / rate
			next += float64(n) / rate / drift
		}
		at := c.at(start.Add(time.Duration(now * float64(time.Second))))
		if at < last {
			t.Fatalf("at %.2f s the picture went back from %.4f to %.4f", now, last, at)
		}
		last = at
		if now > 2 {
			worst = max(worst, math.Abs(at-float64(c.made)/rate))
		}
	}
	if worst > 0.055 { // a stretch is 50 ms at most
		t.Errorf("a picture is %.0f ms from the sound", worst*1000)
	}
}

// Speakers that stop, or that there are none of, leave silence and not a short sound.
func TestSilenceStandsInForSpeakersThatStop(t *testing.T) {
	start := time.Unix(1000, 0)
	at := func(s float64) time.Time { return start.Add(time.Duration(s * float64(time.Second))) }
	c := soundClock{rate: 1000, start: start}
	for s := 0.0; s < 5; s += 0.05 {
		c.silence(at(s))
	}
	if got := float64(c.made) / 1000; math.Abs(got-5) > silentAfter+0.1 {
		t.Errorf("%.2f s of silence after 5 s", got)
	}
	c.fill(100, at(5))
	if got := float64(c.made) / 1000; math.Abs(got-5) > 0.1 {
		t.Errorf("the speakers begin %.2f s in and not at 5", got)
	}
}
