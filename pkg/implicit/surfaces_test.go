package implicit

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/equation"
	"github.com/0magnet/chaosrack/pkg/geom"
)

func atPoint(f func(x, y, z *coord) float64) Field {
	c := func(v float64) *coord { c := coordOf(v, 1); return &c }
	return func(x, y, z float64) float64 { return f(c(x), c(y), c(z)) }
}

// sample walks points that no symmetry of the surfaces lines up with.
func sample(n int, half float64, f func(x, y, z float64)) {
	for i := range n {
		// The additive recurrence of the plastic ratio's generalization to
		// three dimensions, which fills a cube evenly.
		const g = 1.2207440846057596
		p := func(k float64) float64 { v := 0.5 + float64(i)/math.Pow(g, k); return (v - math.Floor(v)) * 2 * half }
		f(p(1)-half, p(2)-half, p(3)-half)
	}
}

// The function drawn and the one the Equation module shows are the same.
func TestTheEquationsAreTheFunctions(t *testing.T) {
	same := func(name, src string, f Field, half float64) {
		e, err := equation.ParseExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		stack := make([]float64, e.StackNeed()+2)
		sample(500, half, func(x, y, z float64) {
			want, got := f(x, y, z), e.Eval([5]float64{x, y, z}, nil, stack)
			if math.Abs(want-got) > 1e-4*(1+math.Abs(want)) {
				t.Fatalf("%s at (%.3f, %.3f, %.3f): drawn %.6f, shown %.6f", name, x, y, z, want, got)
			}
		})
	}
	for i, p := range periodicForms {
		same(PeriodicNames[i], p.equation, atPoint(p.at), math.Pi)
	}
	for i, a := range algebraicForms {
		same(AlgebraicNames[i], a.equation, a.at, a.extent)
	}
}

// The level runs out where the function does.
func TestThePeriodicRanges(t *testing.T) {
	for i, p := range periodicForms {
		lo, hi := math.Inf(1), math.Inf(-1)
		f := atPoint(p.at)
		const n = 72
		for a := range n {
			for b := range n {
				for c := range n {
					const k = 2 * math.Pi / n
					v := f(k*float64(a), k*float64(b), k*float64(c))
					lo, hi = min(lo, v), max(hi, v)
				}
			}
		}
		if math.Abs(lo-p.lo) > 0.02*(p.hi-p.lo) || math.Abs(hi-p.hi) > 0.02*(p.hi-p.lo) {
			t.Errorf("%s runs %.3f to %.3f, not %.3f to %.3f", PeriodicNames[i], lo, hi, p.lo, p.hi)
		}
	}
}

// bend is a surface's mean and Gaussian curvature at a point on it, from the
// function's derivatives (Goldman, "Curvature formulas for implicit curves
// and surfaces", 2005).
func bend(f Field, x, y, z float64) (mean, gauss float64) {
	const h = 1e-3
	p := [3]float64{x, y, z}
	at := func(i, j int, a, b float64) float64 {
		q := p
		q[i] += a
		q[j] += b
		return f(q[0], q[1], q[2])
	}
	var g [3]float64
	var m [3][3]float64
	for i := range 3 {
		g[i] = (at(i, i, h, 0) - at(i, i, -h, 0)) / (2 * h)
		for j := range 3 {
			if i == j {
				m[i][i] = (at(i, i, h, 0) - 2*f(x, y, z) + at(i, i, -h, 0)) / (h * h)
			} else {
				m[i][j] = (at(i, j, h, h) - at(i, j, h, -h) - at(i, j, -h, h) + at(i, j, -h, -h)) / (4 * h * h)
			}
		}
	}
	g2 := dot(g, g)
	ghg, trace, adj := 0.0, 0.0, 0.0
	for i := range 3 {
		trace += m[i][i]
		for j := range 3 {
			ghg += g[i] * m[i][j] * g[j]
			a, b, c, d := (i+1)%3, (i+2)%3, (j+1)%3, (j+2)%3
			adj += g[i] * (m[a][c]*m[b][d] - m[a][d]*m[b][c]) * g[j]
		}
	}
	return (ghg - g2*trace) / (2 * math.Pow(g2, 1.5)), adj / (g2 * g2)
}

// A minimal surface has no mean curvature: at every point it bends as much
// one way as the other. The functions only approximate the surfaces, so their
// mean curvature is held to a fraction of how much they bend at all, and a
// mistyped term fails this.
func TestThePeriodicSurfacesAreNearlyMinimal(t *testing.T) {
	for i, p := range periodicForms {
		f := atPoint(p.at)
		v := Contours(f, math.Pi, 12, 48)
		var h2, k2 float64
		for j := 0; j < len(v); j += 6 {
			h, k := bend(f, float64(v[j]), float64(v[j+1]), float64(v[j+2]))
			if math.IsNaN(h) || math.Abs(k) > 1e3 {
				continue
			}
			h2 += h * h
			k2 += math.Abs(k)
		}
		r := math.Sqrt(h2 / k2)
		t.Logf("%s: mean curvature %.3f of the bend", PeriodicNames[i], r)
		if r > 0.45 {
			t.Errorf("%s: mean curvature is %.3f of the bend", PeriodicNames[i], r)
		}
	}
}

// singular counts the points where f and its gradient both vanish.
func singular(f Field, points [][3]float64) int {
	n := 0
	for _, p := range points {
		const h = 1e-5
		x, y, z := p[0], p[1], p[2]
		if math.Abs(f(x, y, z)) < 1e-8 &&
			math.Abs(f(x+h, y, z)-f(x-h, y, z)) < 1e-8 &&
			math.Abs(f(x, y+h, z)-f(x, y-h, z)) < 1e-8 &&
			math.Abs(f(x, y, z+h)-f(x, y, z-h)) < 1e-8 {
			n++
		}
	}
	return n
}

// Nodes whose places are known by construction are where they belong.
func TestTheNodes(t *testing.T) {
	const q = math.Sqrt2
	// On the corners of a tetrahedron.
	cayley := [][3]float64{{q, 0, 1}, {-q, 0, 1}, {0, q, -1}, {0, -q, -1}}
	// Where an edge of the tetrahedron pqrs meets the sphere x²+y²+z² = μ².
	e := math.Sqrt(kummerMu2 - 1)
	kummer := [][3]float64{{0, e, 1}, {0, -e, 1}, {e, 0, -1}, {-e, 0, -1}}
	// Four more, that λ makes, on the tetrahedron's axes.
	for _, c := range cayley {
		kummer = append(kummer, [3]float64{-0.15 * c[0], -0.15 * c[1], -0.15 * c[2]})
	}
	// Where two of the six planes meet the unit sphere.
	var barth [][3]float64
	r := 1 / math.Sqrt(1+math.Phi*math.Phi+math.Pow(math.Phi, 4))
	for i := range 3 {
		var axis [3]float64
		axis[i] = 1
		barth = append(barth, axis)
		for _, s := range [][3]float64{{1, 1, 1}, {1, 1, -1}, {1, -1, 1}, {1, -1, -1}} {
			var p [3]float64
			p[i], p[(i+1)%3], p[(i+2)%3] = r*s[0], r*math.Phi*s[1], r*math.Phi*math.Phi*s[2]
			barth = append(barth, p)
		}
	}
	for form, points := range map[int][][3]float64{CayleyCubic: cayley, KummerQuartic: kummer, BarthSextic: barth} {
		if n := singular(algebraicForms[form].at, points); n != len(points) {
			t.Errorf("%s: %d nodes of the %d looked for", AlgebraicNames[form], n, len(points))
		}
	}
}

// Every surface is drawn, inside its cube and inside its index range, at
// every cut.
func TestTheSurfacesAreDrawn(t *testing.T) {
	check := func(name string, l geom.Lines) {
		n := len(l.Vertices) / 3
		if n == 0 || len(l.Indices) == 0 || len(l.Indices)%2 != 0 {
			t.Fatalf("%s: %d vertices, %d indices", name, n, len(l.Indices))
		}
		if n > MaxVerts {
			t.Errorf("%s: %d vertices", name, n)
		}
		for _, i := range l.Indices {
			if int(i) >= n {
				t.Fatalf("%s: index %d of %d vertices", name, i, n)
			}
		}
		for i := range l.Vertices {
			if v := math.Abs(float64(l.Vertices[i])); v > Half+1e-6 || math.IsNaN(v) {
				t.Fatalf("%s: a coordinate at %v", name, v)
			}
		}
	}
	for cut := range NumCuts {
		for i := range NumPeriodic {
			for _, wall := range []float64{0, 0.2} {
				s := PeriodicShape{Shape: Shape{Form: i, Cut: cut, Lines: 18}, Cells: 2, Wall: wall}
				check(PeriodicNames[i], Periodic(s))
				s.Morph, s.Level, s.Draft = 0.5, -0.4, true
				check(PeriodicNames[i]+" morphed", Periodic(s))
			}
		}
		for i := range NumAlgebraic {
			check(AlgebraicNames[i], Algebraic(AlgebraicShape{Shape: Shape{Form: i, Cut: cut, Lines: 18}, Size: 1}))
		}
	}
	// The busiest the knobs go still fits, whole: every axis is drawn.
	l := Periodic(PeriodicShape{Shape: Shape{Form: Neovius, Lines: 40}, Cells: 4, Wall: 0.2})
	check("busiest", l)
	last := l.Vertices[len(l.Vertices)-1]
	if last < Half*0.9 {
		t.Errorf("the busiest drawing stops at z = %.2f", last)
	}
}

// The ball cut leaves nothing outside the ball.
func TestTheBallCut(t *testing.T) {
	l := Periodic(PeriodicShape{Shape: Shape{Cut: CutBall, Lines: 18}, Cells: 2})
	for k := range l.Indices {
		v := l.Vertices[3*int(l.Indices[k]):]
		if r := math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])); r > Half+1e-5 {
			t.Fatalf("a drawn point %.4f from the center", r)
		}
	}
}

func BenchmarkPeriodic(b *testing.B) {
	for b.Loop() {
		Periodic(PeriodicShape{Shape: Shape{Lines: 18}, Cells: 2})
	}
}

func BenchmarkAlgebraic(b *testing.B) {
	for b.Loop() {
		Algebraic(AlgebraicShape{Shape: Shape{Form: BarthSextic, Cut: CutBall, Lines: 18}, Size: 1})
	}
}

// eulerOf is the Euler characteristic of the surface f = 0 in a box that it
// repeats in. It is twice that of the space on one side of it, which is counted
// over a grid whose cubes are cut into tetrahedra.
func eulerOf(f Field, box [3]float64) int {
	const n = 36
	inside := make([]bool, n*n*n)
	index := func(i, j, k int) int { return ((i%n)*n+j%n)*n + k%n }
	for i := range n {
		for j := range n {
			for k := range n {
				const off = 0.37 // clear of the planes that the surface holds
				inside[index(i, j, k)] = f(box[0]*(float64(i)+off)/n, box[1]*(float64(j)+off)/n, box[2]*(float64(k)+off)/n) < 0
			}
		}
	}
	// Each simplex of the cutting has one least corner, and goes from there by
	// steps along the axes in some order, one or more at a time.
	steps := [][3]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}, {1, 1, 0}, {1, 0, 1}, {0, 1, 1}, {1, 1, 1}}
	above := func(a, b [3]int) bool {
		return a != b && a[0] <= b[0] && a[1] <= b[1] && a[2] <= b[2]
	}
	euler := 0
	for i := range n {
		for j := range n {
			for k := range n {
				in := func(s [3]int) bool { return inside[index(i+s[0], j+s[1], k+s[2])] }
				if !in([3]int{}) {
					continue
				}
				euler++
				for _, a := range steps {
					if !in(a) {
						continue
					}
					euler--
					for _, b := range steps {
						if !above(a, b) || !in(b) {
							continue
						}
						euler++
						for _, c := range steps {
							if above(b, c) && in(c) {
								euler--
							}
						}
					}
				}
			}
		}
	}
	return 2 * euler
}

// Schwarz's four surfaces and the gyroid have three handles for each repeat of
// the pattern, which is an Euler characteristic of -4.
func TestTheSurfacesHaveThreeHandles(t *testing.T) {
	const cube = 2 * math.Pi
	for _, s := range []struct {
		form, repeats int
		box           [3]float64
	}{
		{SchwarzP, 1, [3]float64{cube, cube, cube}},
		{SchwarzD, 4, [3]float64{cube, cube, cube}},
		{Gyroid, 2, [3]float64{cube, cube, cube}},
		{SchwarzCLP, 2, [3]float64{cube, cube, cube}},
		{SchwarzH, 2, [3]float64{cube, cube / math.Sqrt(3), math.Pi}},
	} {
		if got := eulerOf(atPoint(periodicForms[s.form].at), s.box); got != -4*s.repeats {
			t.Errorf("%s has Euler characteristic %d in %d repeats, want %d", PeriodicNames[s.form], got, s.repeats, -4*s.repeats)
		}
	}
}
