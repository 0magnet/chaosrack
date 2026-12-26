package polychora

import (
	"math"
	"testing"
)

// The counts are Coxeter's (Regular Polytopes, table I(ii)).
func TestTheCounts(t *testing.T) {
	for form, want := range [NumForms]struct{ corners, edges, atCorner, faceSides int }{
		Cells5:    {5, 10, 4, 3},
		Tesseract: {16, 32, 4, 4},
		Cells16:   {8, 24, 6, 3},
		Cells24:   {24, 96, 8, 3},
		Cells120:  {600, 1200, 4, 5},
		Cells600:  {120, 720, 12, 3},
	} {
		of, is := Of(form), solids[form]
		if len(of.Corners) != want.corners || len(of.Edges) != want.edges {
			t.Errorf("%s: %d corners and %d edges, want %d and %d", FormNames[form], len(of.Corners), len(of.Edges), want.corners, want.edges)
		}
		if got := len(of.Corners) - len(of.Edges) + is.faces - is.cells; got != 0 {
			t.Errorf("%s: Euler's sum is %d, want 0", FormNames[form], got)
		}
		meet := make([]int, len(of.Corners))
		for _, e := range of.Edges {
			meet[e[0]]++
			meet[e[1]]++
		}
		for i, p := range of.Corners {
			if math.Abs(dot(p, p)-1) > 1e-12 {
				t.Errorf("%s: corner %d is %.3f out", FormNames[form], i, math.Sqrt(dot(p, p)))
			}
			if meet[i] != want.atCorner {
				t.Errorf("%s: %d edges meet at corner %d, want %d", FormNames[form], meet[i], i, want.atCorner)
			}
		}
		if got := facesOf(of, want.faceSides); got != is.faces {
			t.Errorf("%s: %d faces of %d sides, want %d", FormNames[form], got, want.faceSides, is.faces)
		}
	}
}

// facesOf counts the rings of so many edges, each of which is a flat regular face
// when no shorter way joins two of its corners.
func facesOf(of Polychoron, sides int) int {
	next := make([][]int, len(of.Corners))
	near := map[[2]int]bool{}
	for _, e := range of.Edges {
		next[e[0]], next[e[1]] = append(next[e[0]], e[1]), append(next[e[1]], e[0])
		near[e], near[[2]int{e[1], e[0]}] = true, true
	}
	flat := func(ring []int) bool {
		// A flat ring's corners lie in one plane about their middle.
		var mid, a, b Point
		for _, i := range ring {
			for k := range mid {
				mid[k] += of.Corners[i][k] / float64(len(ring))
			}
		}
		for k := range mid {
			a[k], b[k] = of.Corners[ring[0]][k]-mid[k], of.Corners[ring[1]][k]-mid[k]
		}
		aa, ab, bb := dot(a, a), dot(a, b), dot(b, b)
		for _, i := range ring[2:] {
			var c Point
			for k := range c {
				c[k] = of.Corners[i][k] - mid[k]
			}
			x, y := dot(c, a), dot(c, b)
			s := (x*bb - y*ab) / (aa*bb - ab*ab)
			r := (y*aa - x*ab) / (aa*bb - ab*ab)
			for k := range c {
				if math.Abs(c[k]-s*a[k]-r*b[k]) > 1e-9 {
					return false
				}
			}
		}
		return true
	}
	rings := 0
	var walk func(ring []int)
	walk = func(ring []int) {
		last := ring[len(ring)-1]
		if len(ring) == sides {
			if near[[2]int{last, ring[0]}] && ring[1] < last && flat(ring) {
				rings++
			}
			return
		}
		for _, i := range next[last] {
			if i > ring[0] && (len(ring) < 2 || i != ring[len(ring)-2]) {
				walk(append(ring[:len(ring):len(ring)], i))
			}
		}
	}
	for i := range of.Corners {
		walk([]int{i})
	}
	return rings
}

func TestNoCornerIsSeenFartherThanOne(t *testing.T) {
	for form := range NumForms {
		for _, view := range []float64{0, 0.5, ViewMax} {
			for _, turn := range [][3]float64{{}, {45, 0, 0}, {30, 100, 200}, {359, 12, 71}} {
				s := Shape{Form: form, Turn: turn, View: view}
				for _, p := range Of(form).Corners {
					if q := s.Project(p); q[0]*q[0]+q[1]*q[1]+q[2]*q[2] > 1+1e-9 {
						t.Fatalf("%s at %v is seen at %v", FormNames[form], turn, q)
					}
				}
			}
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	Of(Cells120)
	for b.Loop() {
		Draw(Shape{Form: Cells120, Turn: [3]float64{10, 20, 30}, View: 0.6})
	}
}
