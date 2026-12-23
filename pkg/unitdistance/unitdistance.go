// Package unitdistance is sets of dots and the pairs of them exactly one
// chosen step apart: P. Erdős's question of 1946, how many pairs of n dots in
// the plane can be exactly one unit apart ("On sets of distances of n
// points", Amer. Math. Monthly 53, 248-250).
//
// Every coordinate is a whole number, or a whole number and a whole multiple
// of one square root, over a common divisor. Two lengths are compared as those
// whole numbers, and so exactly.
package unitdistance

import "math"

// Number is A and B times the square root of a Set's Root.
type Number struct{ A, B int }

// Spot is a dot's place, an axis at a time.
type Spot [3]Number

// Set is some dots.
type Set struct {
	Spots   []Spot
	Root    int    // what the Bs are times the square root of
	Weights [3]int // what each axis' square counts
	Divisor int    // what the coordinates are over
}

// Squared is the squared distance of dots i and j, times Divisor squared.
func (s *Set) Squared(i, j int) Number { return s.squared(difference(s.Spots[i], s.Spots[j])) }

func difference(p, q Spot) (d Spot) {
	for k := range d {
		d[k] = Number{p[k].A - q[k].A, p[k].B - q[k].B}
	}
	return d
}

func (s *Set) squared(d Spot) (out Number) {
	for k, c := range d {
		out.A += s.Weights[k] * (c.A*c.A + s.Root*c.B*c.B)
		out.B += s.Weights[k] * 2 * c.A * c.B
	}
	return out
}

// Pairs are the pairs of dots whose squared distance is step, over Divisor
// squared. A square root that is not whole is no ratio of whole numbers, so
// two such numbers are equal only when both their parts are.
func (s *Set) Pairs(step Number) (out [][2]int) {
	for i := range s.Spots {
		for j := range i {
			if s.Squared(i, j) == step {
				out = append(out, [2]int{j, i})
			}
		}
	}
	return out
}

// Value is n as a decimal, for drawing.
func (s *Set) Value(n Number) float64 { return float64(n.A) + float64(n.B)*math.Sqrt(float64(s.Root)) }

// Place is where dot i is drawn.
func (s *Set) Place(i int) (out [3]float64) {
	for k, c := range s.Spots[i] {
		out[k] = s.Value(c) * math.Sqrt(float64(s.Weights[k])) / float64(s.Divisor)
	}
	return out
}

// Square is n by n dots a unit apart, the grid Erdős began with.
func Square(n int) *Set {
	s := &Set{Weights: [3]int{1, 1, 1}, Divisor: 1}
	for y := range n {
		for x := range n {
			s.Spots = append(s.Spots, Spot{{A: x}, {A: y}})
		}
	}
	return s
}

// Cube is Square in space.
func Cube(n int) *Set {
	s := &Set{Weights: [3]int{1, 1, 1}, Divisor: 1}
	for z := range n {
		for y := range n {
			for x := range n {
				s.Spots = append(s.Spots, Spot{{A: x}, {A: y}, {A: z}})
			}
		}
	}
	return s
}

// triangularSpot is m + n z in the plane, z being the unit 60 degrees round.
func triangularSpot(m, n int) Spot { return Spot{{A: 2*m + n}, {A: n}} }

func triangularSet() *Set { return &Set{Weights: [3]int{1, 3, 0}, Divisor: 2} }

// Triangular is a hexagon of equal triangles, r dots from its middle to a
// corner.
func Triangular(r int) *Set {
	s := triangularSet()
	for n := -r; n <= r; n++ {
		for m := max(-r, -r-n); m <= min(r, r-n); m++ {
			s.Spots = append(s.Spots, triangularSpot(m, n))
		}
	}
	return s
}

// Stacked is balls stacked as closely as they go, the triangular grid's like
// in space: the dots with whole coordinates that add up to an even number,
// within the square root of far of the middle.
func Stacked(far int) *Set {
	s := &Set{Weights: [3]int{1, 1, 1}, Divisor: 1}
	r := int(math.Sqrt(float64(far))) + 1
	for z := -r; z <= r; z++ {
		for y := -r; y <= r; y++ {
			for x := -r; x <= r; x++ {
				if (x+y+z)%2 == 0 && x*x+y*y+z*z <= far {
					s.Spots = append(s.Spots, Spot{{A: x}, {A: y}, {A: z}})
				}
			}
		}
	}
	return s
}

// Twelvefold is the recipe of the 2026 disproof at the smallest size past the
// grid. The recipe (N. Alon et al., "Remarks on the disproof of the unit
// distance conjecture", arXiv:2605.20695, Lemma 2.1) takes the whole numbers
// of a field and keeps those that are small in every one of its embeddings,
// and one embedding places them in the plane. For the field of i alone that is
// the square grid; here it is the field of i and the square root of 3, whose
// whole numbers are the sums of the twelfth roots of one, and whose other
// embedding takes the square root of 3 for its negative. far is four times the
// square of how large they may be in either.
func Twelvefold(far int) *Set {
	s := &Set{Weights: [3]int{1, 1, 0}, Root: 3, Divisor: 2}
	return s.spread(far, far, []Spot{
		{{A: 2}, {}}, {{B: 1}, {A: 1}}, {{A: 1}, {B: 1}}, {{}, {A: 2}},
	})
}

// Icosahedral is the same in space, in the field of the square root of 5: the
// sums of the twelve corners of an icosahedron that are small as they are, and
// with the square root of 5 taken for its negative. It is our own: the papers
// are about the plane.
func Icosahedral(far, farOther int) *Set {
	s := &Set{Weights: [3]int{1, 1, 1}, Root: 5, Divisor: 2}
	golden := Number{A: 1, B: 1}
	less := Number{A: -1, B: -1}
	one := Number{A: 2}
	return s.spread(far, farOther, []Spot{
		{one, golden, {}}, {one, less, {}}, {{}, one, golden}, {{}, one, less}, {golden, {}, one}, {less, {}, one},
	})
}

// spread fills s with every dot reached from the middle by steps, forth and
// back, with a square of at most far as it is and farOther with the root taken
// for its negative, both over Divisor squared.
func (s *Set) spread(far, farOther int, steps []Spot) *Set {
	// a + b root <= far, in whole numbers.
	within := func(n Number, far int) bool {
		room := far - n.A // b root must be no more
		if n.B <= 0 {
			return room >= 0 || room*room <= n.B*n.B*s.Root
		}
		return room >= 0 && n.B*n.B*s.Root <= room*room
	}
	found := map[Spot]bool{{}: true}
	s.Spots = []Spot{{}}
	for i := 0; i < len(s.Spots); i++ {
		for _, step := range steps {
			for _, way := range []int{1, -1} {
				p := s.Spots[i]
				for k := range p {
					p[k].A += way * step[k].A
					p[k].B += way * step[k].B
				}
				n := s.squared(p)
				if !found[p] && within(n, far) && within(Number{n.A, -n.B}, farOther) {
					found[p] = true
					s.Spots = append(s.Spots, p)
				}
			}
		}
	}
	return s
}

// ThirdsStep is the squared side of Triangles' triangles, over Divisor
// squared: 91 units.
var ThirdsStep = Number{A: 4 * 91 * 91}

// Triangles adds k equal triangles, each turned another way: every dot is a
// corner of each, added up. Each dot has two neighbors in each triangle, so
// the 3 to the k dots have k times as many pairs. The turns are ratios of
// whole numbers of the triangular grid, which keeps the dots on it: with z the
// unit 60 degrees round, 7 is (2+z) times its mirror image and 13 is (3+z)
// times its own.
func Triangles(k int) *Set {
	type whole struct{ m, n int }
	times := func(a, b whole) whole { return whole{a.m*b.m - a.n*b.n, a.m*b.n + a.n*b.m + a.n*b.n} }
	mirror := func(a whole) whole { return whole{a.m + a.n, -a.n} }
	seven, thirteen := whole{2, 1}, whole{3, 1}
	sides := []whole{
		{91, 0},
		times(whole{13, 0}, times(seven, seven)),
		times(whole{13, 0}, times(mirror(seven), mirror(seven))),
		times(whole{7, 0}, times(thirteen, thirteen)),
		times(whole{7, 0}, times(mirror(thirteen), mirror(thirteen))),
	}
	at := []whole{{}}
	for _, side := range sides[:min(k, len(sides))] {
		var next []whole
		for _, corner := range []whole{{}, side, times(side, whole{0, 1})} {
			for _, a := range at {
				next = append(next, whole{a.m + corner.m, a.n + corner.n})
			}
		}
		at = next
	}
	s := triangularSet()
	for _, a := range at {
		s.Spots = append(s.Spots, triangularSpot(a.m, a.n))
	}
	return s
}

// TetrahedraStep is the squared edge of Tetrahedra's tetrahedra.
var TetrahedraStep = Number{A: 50}

// Tetrahedra adds k equal tetrahedra as Triangles does triangles: the first
// as it is, and the others turned about an axis each by the angle of the
// triangle with sides 3, 4 and 5.
func Tetrahedra(k int) *Set {
	turned := func(p [3]int, axis int) [3]int {
		a, b := (axis+1)%3, (axis+2)%3
		q := [3]int{}
		q[axis], q[a], q[b] = 5*p[axis], 3*p[a]-4*p[b], 4*p[a]+3*p[b]
		return q
	}
	at := [][3]int{{}}
	for i := range min(k, 4) {
		var next [][3]int
		for _, corner := range [][3]int{{}, {1, 1, 0}, {1, 0, 1}, {0, 1, 1}} {
			c := [3]int{5 * corner[0], 5 * corner[1], 5 * corner[2]}
			if i > 0 {
				c = turned(corner, i-1)
			}
			for _, a := range at {
				next = append(next, [3]int{a[0] + c[0], a[1] + c[1], a[2] + c[2]})
			}
		}
		at = next
	}
	s := &Set{Weights: [3]int{1, 1, 1}, Divisor: 1}
	for _, a := range at {
		s.Spots = append(s.Spots, Spot{{A: a[0]}, {A: a[1]}, {A: a[2]}})
	}
	return s
}
