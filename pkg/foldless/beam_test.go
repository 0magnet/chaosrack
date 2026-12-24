package foldless

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The slanting that puts the three points on one line changes no volume and is
// undone exactly, so what is drawn is still a map that never folds.
func TestSlantingChangesNothing(t *testing.T) {
	for i := range 100 {
		g := Point{math.Sin(float64(i)), math.Sin(1.7 * float64(i)), 0.3 * math.Cos(2.3*float64(i))}
		back := straightened(slanted(g))
		for k := range g {
			if math.Abs(back[k]-g[k]) > 1e-12 {
				t.Fatalf("%v comes back as %v", g, back)
			}
		}
		// The slopes of the slanting: x, z and y in turn. Its determinant is -1.
		x := g[0]
		if d := Determinant([3]Point{{1, 0, 0}, {-1.5, 0, 1}, {13.5 * x, 1, 0}}); d != -1 {
			t.Fatalf("the slanting has the determinant %v", d)
		}
	}
	for i, p := range Together {
		if g := straightened(p); g[1] != 0 || g[2] != 0 {
			t.Errorf("point %d is at %v, off the middle line", i, g)
		}
	}
}

// The three marks are apart on the plain grid and one on the bent grid.
func TestMarksLandTogether(t *testing.T) {
	apart := func(bend float64) float64 {
		g, far := NewGrid(), 0.0
		g.Bend = bend
		for i := range Together {
			a, b := g.place(straightened(Together[i])), g.place(straightened(Together[(i+1)%3]))
			far = max(far, math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2]))
		}
		return far
	}
	if d := apart(0); d < 3 {
		t.Errorf("the marks are only %v apart on the plain grid", d)
	}
	if d := apart(1); d > 1e-12 {
		t.Errorf("the marks are %v apart on the bent grid", d)
	}
}

// The determinant is the same wherever the drawn grid is, so no little box of
// it is crushed flat, and each grows as much.
func TestNothingDrawnFolds(t *testing.T) {
	for i := range squaresAcross + 1 {
		for j := range squaresUp + 1 {
			at := slanted(Point{WideMax * (2*float64(i)/squaresAcross - 1), gridUp * (2*float64(j)/squaresUp - 1), 0})
			if d := Determinant(Slopes(at)); math.Abs(d+2) > 1e-9 {
				t.Fatalf("at %v it is %v", at, d)
			}
		}
	}
}

func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for _, bend := range []float64{0, 0.3, 0.7, 1} {
		for sheets := 1; sheets <= SheetsMax; sheets++ {
			for _, wide := range []float64{WideMin, 1, WideMax} {
				g := NewGrid()
				g.Bend, g.Sheets, g.Wide = bend, sheets, wide
				g.Beam(&path)
				if n := path.Len(); n < 1000 || n > 65535 {
					t.Errorf("%d places", n)
				}
				far := 0.0
				for i := range path.Len() {
					v := path.Vertices[4*i:]
					far = max(far, math.Hypot(math.Hypot(float64(v[0]), float64(v[1])), float64(v[2])))
					if !(v[3] >= 0 && v[3] <= 1) {
						t.Fatalf("colored %v", v[3])
					}
				}
				if far > 1.35*Extent {
					t.Errorf("bend %v, sheets %d, wide %v: it reaches %v", bend, sheets, wide, far)
				}
			}
		}
	}
}

// A note lights a line across, and another note another one.
func TestNotesLightLines(t *testing.T) {
	lights := func(key int) []float32 {
		g := NewGrid()
		for range 30 {
			g.Press([]int{key}, nil)
			g.Advance(1.0 / 60)
		}
		var path beampath.Path
		g.Beam(&path)
		return path.Lights
	}
	first := func(lights []float32) int {
		for i, l := range lights {
			if l > 1.5 {
				return i
			}
		}
		return -1
	}
	c, d := first(lights(60)), first(lights(62))
	if c < 0 || d <= c {
		t.Errorf("C lights from %d and D from %d", c, d)
	}
}
