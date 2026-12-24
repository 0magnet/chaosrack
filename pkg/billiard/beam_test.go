package billiard

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for table := range TableCount {
		for _, bend := range []float64{0, 0.5, 1} {
			for _, start := range []float64{0, 0.5, 1} {
				for aim := 0.0; aim <= 360; aim += 22.5 {
					b := NewBall()
					b.Table, b.Bend, b.Start, b.Aim, b.Bounces = table, bend, start, aim, BouncesMax
					b.Advance(1e-3)
					b.Beam(&path)
					if n := path.Len(); n < 20 || n > 65535 {
						t.Errorf("%s: %d places", TableNames[table], n)
					}
					for i := range path.Len() {
						v := path.Vertices[4*i:]
						if r := max(math.Abs(float64(v[0])), math.Abs(float64(v[1]))); !(r < Extent) || !(v[3] >= 0 && v[3] <= 1) {
							t.Fatalf("%s %v %v %v: a place %v out", TableNames[table], bend, start, aim, r)
						}
					}
				}
			}
		}
	}
}

// The sound is the ball at an even pace, with no jump where it comes round, and
// straight across the circle and back is 440 Hz at SPD 0.
func TestCycleIsTheBall(t *testing.T) {
	b := NewBall()
	b.Bend, b.Start, b.Aim = 0, 0.5, 0
	if hz := b.Cycle().Hz; math.Abs(hz-440) > 1e-6 || b.Home() != 2 {
		t.Errorf("across and back is %v Hz, home after %d", hz, b.Home())
	}
	for table := range TableCount {
		for _, bounces := range []int{1, 7, BouncesMax} {
			b := NewBall()
			b.Table, b.Bounces, b.Aim = table, bounces, 33
			c := b.Cycle()
			for i, p := range c.Places {
				q := c.Places[(i+1)%len(c.Places)]
				if d := math.Hypot(p[0]-q[0], p[1]-q[1]); d > 0.06 {
					t.Fatalf("%s, %d bounces: a jump of %v at %d of %d", TableNames[table], bounces, d, i, len(c.Places))
				}
				if max(math.Abs(p[0]), math.Abs(p[1])) > 1.0001 {
					t.Fatalf("%s: a sample of %v", TableNames[table], p)
				}
			}
		}
	}
}

// A note lights every twelfth stretch, from its own place in the octave on.
func TestNotesLightStretches(t *testing.T) {
	b := NewBall()
	for range 30 {
		b.Press([]int{62}, nil) // D
		b.Advance(1.0 / 60)
	}
	var path beampath.Path
	b.Beam(&path)
	bright := 0
	for i := 1; i < path.Len(); i++ {
		if path.Lights[i] > 1.5 && path.Lights[i-1] > 1.5 && path.Vertices[4*i+3] < 0.85 && path.Vertices[4*i+3] != float32(wallHue) {
			bright++
		}
	}
	if want := (b.Bounces + 11 - 2) / 12; bright != want {
		t.Errorf("%d stretches are lit, want %d", bright, want)
	}
}
