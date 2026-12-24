package flatchord

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for _, count := range []int{CountMin, 13, 36, CountMax} {
		for beside := BesideNone; beside <= BesideShapiro; beside++ {
			for _, solid := range []bool{false, true} {
				c := NewChord()
				c.Count, c.Beside, c.Solid = count, beside, solid
				c.Advance(1e-3)
				c.Beam(&path)
				if n := path.Len(); n < 1000 || n > 65535 {
					t.Errorf("%d places", n)
				}
				wide := 0.0
				for i := range path.Len() {
					v := path.Vertices[4*i:]
					wide = max(wide, math.Abs(float64(v[0])), math.Abs(float64(v[1])))
					if !(v[3] >= 0 && v[3] <= 1) {
						t.Fatalf("colored %v", v[3])
					}
				}
				if wide > Extent || wide < 0.8*frameSide {
					t.Errorf("%d harmonics beside %s: it reaches %v", count, BesideNames[beside], wide)
				}
			}
		}
	}
}

// Both chords sound at one power, the plain one fills the scale and the flat one
// stays far under it.
func TestCyclesHaveOnePower(t *testing.T) {
	measure := func(other bool) (power, peak float64) {
		c := NewChord()
		c.Other = other
		places := c.Cycle().Places
		for _, p := range places {
			power += p[0] * p[0] / float64(len(places))
			peak = max(peak, math.Abs(p[0]))
		}
		return power, peak
	}
	flat, low := measure(false)
	plain, high := measure(true)
	if math.Abs(flat-plain) > 1e-9 {
		t.Errorf("the powers are %v and %v", flat, plain)
	}
	if high < 0.999 || high > 1.0001 || low > 0.32 {
		t.Errorf("the flat chord peaks at %v and the plain one at %v", low, high)
	}
	c := NewChord()
	if a, b := c.Peaks(); a > 1.4 || math.Abs(b-math.Sqrt(23)) > 1e-9 {
		t.Errorf("the readouts are %v and %v", a, b)
	}
}

// A note lights its twelfth of the cycle.
func TestNotesLightAMoment(t *testing.T) {
	c := NewChord()
	for range 30 {
		c.Press([]int{69}, nil) // A, the tenth
		c.Advance(1.0 / 60)
	}
	var path beampath.Path
	c.Beam(&path)
	for i, l := range path.Lights {
		hue := path.Vertices[4*i+3]
		if l > 1.5 && (hue < 0.04+0.8*9.0/12-0.01 || hue > 0.04+0.8*10.0/12+0.01) {
			t.Fatalf("it is lit at %v", hue)
		}
	}
}
