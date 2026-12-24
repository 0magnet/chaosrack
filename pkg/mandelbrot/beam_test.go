package mandelbrot

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for _, c := range []complex128{-0.17 + 0.69i, 0.3 + 0.6i, 0.6 + 1.2i, -2.1, -1.98, -2, 0, 0.26} {
		for _, solid := range []bool{false, true} {
			o := NewOrbit()
			o.X, o.Y, o.Solid = real(c), imag(c), solid
			o.Advance(1e-3)
			o.Beam(&path)
			if n := path.Len(); n < 2000 || n > 65535 {
				t.Errorf("%d places", n)
			}
			wide := 0.0
			for i := range path.Len() {
				v := path.Vertices[4*i:]
				wide = max(wide, math.Abs(float64(v[0])), math.Abs(float64(v[1])), math.Abs(float64(v[2])))
				if v[3] < 0 || v[3] > 1 {
					t.Fatalf("colored %v", v[3])
				}
			}
			if wide > 1.02*Extent || wide < 0.8*Extent {
				t.Errorf("%v: it reaches %v", c, wide)
			}
		}
	}
}

func peakOf(c beampath.Cycle) (out float64) {
	for _, p := range c.Places {
		out = max(out, math.Abs(p[0]), math.Abs(p[1]))
	}
	return out
}

// A loop of n places is a round of n steps, and lasts n times as long as one.
func TestTheSoundHasTheLoopsSteps(t *testing.T) {
	for _, bulb := range []int{2, 3, 5, 7} {
		o := NewOrbit()
		o.Bulb = bulb
		c := o.Cycle()
		if c.Hz != stepRate/float64(bulb) {
			t.Errorf("bulb %d is at %v Hz", bulb, c.Hz)
		}
		rests := 0
		for i, p := range c.Places {
			if p == c.Places[(i+1)%len(c.Places)] && p != c.Places[(i+len(c.Places)-1)%len(c.Places)] {
				rests++
			}
		}
		if rests != bulb {
			t.Errorf("bulb %d: the round has %d steps", bulb, rests)
		}
	}
	o := NewOrbit()
	o.Bulb = 1
	if c := o.Cycle(); len(c.Places) != 0 {
		t.Error("one place makes a sound")
	}
}

// The loudness goes from one c's to another's over a tenth of a second, also to
// silence and out of it.
func TestTheLoudnessHasNoJump(t *testing.T) {
	o := NewOrbit()
	o.Advance(1.0 / 60)
	was := peakOf(o.Cycle())
	for _, c := range []complex128{0.1, -1, 0.6 + 1.2i, -1.9, 0.6 + 0.2i, -0.17 + 0.69i, -0.75 + 0.3i} {
		o.X, o.Y = real(c), imag(c)
		for range 20 {
			o.Advance(1.0 / 60)
			now := peakOf(o.Cycle())
			if math.Abs(now-was) > 1.0/60/loudTime+1e-9 {
				t.Errorf("at %v it goes from %v to %v in a frame", c, was, now)
			}
			was = now
		}
		if math.Abs(was-o.loud) > 1e-9 {
			t.Errorf("at %v it stays at %v, want %v", c, was, o.loud)
		}
	}
}

// Far outside the set a runaway is silent, near it as loud as what is inside.
func TestRunawaysFade(t *testing.T) {
	loud := func(c complex128) float64 {
		o := NewOrbit()
		o.X, o.Y = real(c), imag(c)
		return peakOf(o.Cycle())
	}
	if l := loud(0.6 + 1.2i); l > 0.15 {
		t.Errorf("far out it is at %v", l)
	}
	in, out := loud(-0.12+0.83i), loud(-0.12+0.89i)
	if in < 0.5 || out < 0.6*in || out > 1.6*in {
		t.Errorf("inside the edge it is at %v and outside at %v", in, out)
	}
}

// Each note lights its own twelfth of the outline.
func TestNotesLightTheOutline(t *testing.T) {
	var path beampath.Path
	for _, key := range []int{60, 67} {
		o := NewOrbit()
		for range 30 {
			o.Press([]int{key}, nil)
			o.Advance(1.0 / 60)
		}
		o.Beam(&path)
		bright := 0
		for _, l := range path.Lights {
			if l > 2 {
				bright++
			}
		}
		if n := len(Outline()[key%12]); bright < n || bright > n+2 {
			t.Errorf("key %d: %d places are bright, its part has %d", key, bright, n)
		}
	}
}
