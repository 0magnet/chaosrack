package attractor

import (
	"math"
	"testing"
)

func squareOutline() Figure {
	return Figure{
		Kind: FigureLines, Edges: []uint16{0, 1, 1, 2, 2, 3, 3, 0},
		Points: [][3]float64{{-1, -1, 0}, {1, -1, 0}, {1, 1, 0}, {-1, 1, 0}},
	}
}

// A frame's beam is the stretch it crossed, framed as the whole figure, and the
// next goes on from where it stood.
func TestTheBeamTraceRunsRoundAFigure(t *testing.T) {
	var b BeamTrace
	b.FigureSet(squareOutline())
	b.ModelFrame([3]float64{}, 1)
	if hz := b.Hz(16); hz != 2 {
		t.Errorf("round 8 at 16 a second is %v a second", hz)
	}
	lit := func(f Figure) (length float64) {
		for i := 1; i < len(f.Points); i++ {
			if f.Lights[i-1] > 0 && f.Lights[i] > 0 {
				p, q := f.Points[i-1], f.Points[i]
				length += math.Hypot(p[0]-q[0], p[1]-q[1])
			}
			if f.Lights[i-1] != f.Lights[i] && f.Points[i-1] != f.Points[i] {
				t.Errorf("the way from %v to %v is drawn", f.Points[i-1], f.Points[i])
			}
		}
		return length
	}
	for i, want := range []float64{3, 3, 3} {
		f := b.Drawn(want)
		if got := lit(f); math.Abs(got-want) > 1e-6 {
			t.Errorf("frame %d draws %v of %v", i, got, want)
		}
		if mid := BoundsMid(f.Points); mid != [3]float64{} {
			t.Errorf("frame %d is about %v", i, mid)
		}
	}
	if got := lit(b.Drawn(80)); math.Abs(got-8) > 1e-6 {
		t.Errorf("ten rounds draw %v", got)
	}
}

// The camera's frame is what the picture shows: a square face-on fills its share
// of the half-height, and edge-on it is seen from its side.
func TestTheBeamIsHeardAsTheCameraSeesIt(t *testing.T) {
	var b BeamTrace
	b.FigureSet(squareOutline())
	o := DrawOptions{Width: 200, Height: 100}
	o.View.Scale = 0.5
	b.CameraFrame(o)
	c, changed := b.Circuit()
	if side := c.places[1][0] - c.places[0][0]; !changed || math.Abs(side-math.Sqrt2/2) > 1e-6 {
		t.Errorf("a side is %v half-heights, changed %v", side, changed)
	}
	if _, changed = b.Circuit(); changed {
		t.Error("an unchanged circuit has changed")
	}
	o.View.AngleY = math.Pi / 2
	b.CameraFrame(o)
	if c, changed = b.Circuit(); !changed || math.Abs(c.places[1][0]-c.places[0][0]) > 1e-6 || math.Abs(c.places[1][2]-c.places[0][2]) < 0.5 {
		t.Errorf("edge-on the side runs %v to %v, changed %v", c.places[0], c.places[1], changed)
	}
}
