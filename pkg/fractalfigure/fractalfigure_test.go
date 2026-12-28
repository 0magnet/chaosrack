package fractalfigure

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The parts of a pattern, each to the power of the dimension, are 1 together:
// Moran's rule. The dimensions are those of Wikipedia's list of fractals, and
// the pentadentrite's is on Larry Riddle's page of it.
func TestCurvesHaveThePublishedDimension(t *testing.T) {
	for _, k := range CurveKinds {
		if k.places != nil {
			continue
		}
		if len(k.pattern) != len(k.ways)+1 || k.pattern[0] != 0 || cmplx.Abs(k.pattern[len(k.ways)]-1) > 1e-12 {
			t.Fatalf("%s: the pattern does not go from 0 to 1 in %d parts", k.Name, len(k.ways))
		}
		sum := 0.0
		for i := range k.ways {
			sum += math.Pow(cmplx.Abs(k.pattern[i+1]-k.pattern[i]), k.Dimension)
		}
		if math.Abs(sum-1) > 2e-4 {
			t.Errorf("%s: its parts to the power of %v are %v together", k.Name, k.Dimension, sum)
		}
	}
}

// A curve that fills the plane goes no line twice, and Gosper's, the terdragon
// and Heighway's meet that; it tells a wrong turn in a pattern at once.
func TestFillingCurvesDoNotRetrace(t *testing.T) {
	for _, i := range []int{7, 8, 10, 11, 13, 16} {
		k := CurveKinds[i]
		seen := map[[2]int]bool{}
		line := k.Line(3*k.rounds, 1)
		size := cmplx.Abs(line[1] - line[0])
		for n := 1; n < len(line); n++ {
			mid := (line[n] + line[n-1]) / complex(2*size, 0)
			at := [2]int{int(math.Round(real(mid) * 100)), int(math.Round(imag(mid) * 100))}
			if seen[at] {
				t.Errorf("%s goes over its line %d again", k.Name, n)
				break
			}
			seen[at] = true
		}
	}
}

// The curves by places go to every cell of a square once, a cell a step for
// Moore's, which closes, and the Fibonacci word's has its published counts.
func TestCurvesByPlaces(t *testing.T) {
	for _, k := range CurveKinds {
		if k.places == nil {
			continue
		}
		line := k.Line(k.most, 1)
		if len(line) > linesMost+1 {
			t.Errorf("%s has %d places", k.Name, len(line))
		}
		seen := map[complex128]bool{}
		for i, p := range line {
			if seen[p] && !(k.Ring == "moor" && i == len(line)-1 && p == line[0]) {
				t.Fatalf("%s is at %v twice", k.Name, p)
			}
			seen[p] = true
			if step := math.Ldexp(1, -k.most); k.Ring == "moor" && i > 0 && math.Abs(cmplx.Abs(p-line[i-1])-step) > 1e-12 {
				t.Fatalf("%s makes a step of %v, want %v", k.Name, cmplx.Abs(p-line[i-1]), step)
			}
		}
	}
	line, turned := fibonacciPlaces(5), 0
	for i := 2; i < len(line); i++ {
		if line[i]-line[i-1] != line[i-1]-line[i-2] {
			turned++
		}
	}
	if len(line)-1 != 1597 || turned != 987 {
		t.Errorf("the Fibonacci word's curve has %d lines and %d corners, want 1597 and 987", len(line)-1, turned)
	}
	far := func(rounds int) float64 { p := fibonacciPlaces(rounds); return cmplx.Abs(p[len(p)-1]) }
	if grew := far(6) / far(5); math.Abs(grew-1-math.Sqrt2) > 0.02 {
		t.Errorf("it grows by %v in a round, want the silver ratio", grew)
	}
}

func TestUnbentCurvesAreTheirStart(t *testing.T) {
	for _, k := range CurveKinds {
		for _, p := range k.Line(3, 0) {
			near := math.Inf(1)
			if k.places != nil {
				near = math.Abs(imag(p))
			}
			for i := 1; i < len(k.start); i++ {
				a, way := k.start[i-1], k.start[i]-k.start[i-1]
				at := (p - a) / way
				near = min(near, math.Abs(imag(at)), 1)
			}
			if near > 1e-9 {
				t.Fatalf("%s: %v is off the straight sides", k.Name, p)
			}
		}
	}
}

// Takagi's function is 2/3 high at most, at 1/3, and Cantor's is a half from
// 1/3 to 2/3. Weierstrass's at 0 is the sum of its parts.
func TestWavesAreThePublishedOnes(t *testing.T) {
	near := func(what string, got, want, by float64) {
		if math.Abs(got-want) > by {
			t.Errorf("%s is %v, want %v", what, got, want)
		}
	}
	near("Takagi's at 1/3", waveHeight(waveMade{1, 2, 10, 0.5}, 1.0/3), 2.0/3, 1e-3)
	near("Weierstrass's at 0", waveHeight(waveMade{0, 3, 6, 0.5}, 0), 2-math.Pow(2, -5), 1e-9)
	for x, want := range map[float64]float64{0: 0, 0.25: 1.0 / 3, 0.4: 0.5, 0.6: 0.5, 0.75: 2.0 / 3, 1: 1} {
		near("Cantor's staircase", staircase(x, 2, 10, 1.0/3), want, 1e-3)
	}
}

// Circles touch: the gasket with a first circle of half the size has whole
// curvatures, 2, 2, 3 and 3 and then 6, 6, 6, 6, 11.
func TestCirclesTouch(t *testing.T) {
	want := []float64{-1, 2, 2, 3, 3, 6, 6, 6, 6, 11}
	for i, c := range circles(0, 10, 0.5) {
		if math.Abs(c.curve-want[i]) > 1e-9 {
			t.Errorf("circle %d has the curvature %v, want %v", i, c.curve, want[i])
		}
	}
	for kind := range PackingKinds {
		for _, size := range []float64{0.1, 0.37, 0.6667, 0.9} {
			all := circles(kind, 60, size)
			if len(all) != 60 {
				t.Errorf("%d circles, want 60", len(all))
			}
			for i, a := range all[1:] {
				if cmplx.Abs(a.middle())+a.radius() > 1+1e-6 {
					t.Fatalf("%s, %v: circle %d is outside", PackingKinds[kind], size, i+1)
				}
				for _, b := range all[i+2:] {
					if cmplx.Abs(a.middle()-b.middle()) < a.radius()+b.radius()-1e-6 {
						t.Fatalf("%s, %v: two circles overlap", PackingKinds[kind], size)
					}
				}
			}
		}
	}
}

// Every figure at the ends of its knobs is in the picture and has a sound.
func TestFiguresAreInThePicture(t *testing.T) {
	check := func(what string, d *Drawing) {
		var path beampath.Path
		d.Beam(&path)
		most := 0.0
		for i := 0; i < len(path.Vertices); i += 4 {
			most = max(most, math.Hypot(float64(path.Vertices[i]), float64(path.Vertices[i+1])))
		}
		if !(most <= Extent && most > 0.5*Extent) || len(d.ends) > 40000 {
			t.Errorf("%s reaches %v of %v with %d lines", what, most, Extent, len(d.ends))
		}
		if n := len(d.Cycle().Places); n < 2 || n > soundPlaces {
			t.Errorf("%s: its sound has %d places", what, n)
		}
	}
	c, w, tr, p := NewCurve(), NewWave(), NewTree(), NewPacking()
	for c.Kind = range CurveKinds {
		for _, c.Order = range []int{0, 1, OrderMax} {
			for _, c.Bend = range []float64{0, 0.5, 1} {
				check(CurveKinds[c.Kind].Name, &c.Drawing)
			}
		}
	}
	for w.Kind = range WaveKinds {
		for _, w.Rough = range []float64{0, 0.6, 0.95} {
			for _, w.Times = range []int{TimesMin, TimesMax} {
				check(WaveKinds[w.Kind], &w.Drawing)
			}
		}
	}
	for tr.Kind = range TreeKinds {
		for _, tr.Levels = range []int{1, LevelsMax} {
			for _, tr.Angle = range []float64{0, 90, 180} {
				check(TreeKinds[tr.Kind], &tr.Drawing)
			}
		}
	}
	for p.Kind = range PackingKinds {
		for _, p.Size = range []float64{0.1, 0.9} {
			for _, p.Count = range []int{CirclesMin, CirclesMax} {
				check(PackingKinds[p.Kind], &p.Drawing)
			}
		}
	}
}

func TestANoteLightsItsTwelfth(t *testing.T) {
	c := NewCurve()
	c.Press([]int{63}, []int{63})
	for range 60 {
		c.Advance(1.0 / 60)
	}
	var path beampath.Path
	c.Beam(&path)
	for i, l := range path.Lights {
		if part := i * 12 / (len(path.Lights) - 1); (l > 1) != (part == 3) {
			t.Fatalf("place %d of %d has the light %v", i, len(path.Lights), l)
		}
	}
}
