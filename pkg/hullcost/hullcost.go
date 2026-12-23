// Package hullcost is what it costs several places to share one piece of
// information, in OpenAI's papers on tensors: the mean width of the places'
// convex hull times the binary logarithm of how many values the information
// may have.
//
// "Euclidean geometry in the asymptotic spectrum of tensors", OpenAI,
// 24 November 2026, Theorem 1.1 and section 5.2, defines it in any number of
// dimensions, scaled so that two places cost their distance. In the plane it
// is half the hull's perimeter, the form "Arithmetic tensor geometry", OpenAI,
// December 2026, section 1.1, uses.
package hullcost

import (
	"math"
	"sort"
)

// Point is a place. In the plane its z is 0, or the same for all.
type Point = [3]float64

// flatness is how small a height counts as none, as a share of the spread.
const flatness = 1e-9

// Cost is what the places at points pay to share one of values values.
func Cost(points []Point, values int) float64 {
	if values < 2 {
		return 0
	}
	return Width(points) * math.Log2(float64(values))
}

// Width is the mean width of the points' convex hull, scaled so that a
// segment's is its length: half the perimeter of a flat hull, and otherwise
// the sum over the hull's edges of their length times the angle between the
// two faces' outward normals over a full turn.
//
// The second is the first intrinsic volume of a polytope: R. Schneider and
// W. Weil, Stochastic and Integral Geometry, Springer 2008, section 14.2.
func Width(points []Point) float64 {
	h := HullOf(points)
	sum := 0.0
	for _, e := range h.Edges {
		sum += length(sub(points[e.To], points[e.From])) * e.Angle / (2 * math.Pi)
	}
	return sum
}

// Edge joins two of the points along the hull, Angle being the angle between
// the outward normals of the faces it parts: half a turn for a flat hull,
// whose two faces are back to back, and a whole one for a segment, which
// stands for a flat hull's two edges.
type Edge struct {
	From, To int
	Angle    float64
}

// Hull is the convex hull of some points, by their places in the list.
type Hull struct {
	Edges []Edge
	// Faces are the triangles of a solid hull, counterclockwise from outside.
	Faces [][3]int
	// Ring is the way round a flat one: its corners, two for a segment.
	Ring []int
}

// HullOf is the convex hull of points.
func HullOf(points []Point) Hull {
	if len(points) < 2 {
		return Hull{}
	}
	spread := 0.0
	far := 0
	for i, p := range points {
		if d := length(sub(p, points[0])); d > spread {
			spread, far = d, i
		}
	}
	if spread == 0 {
		return Hull{}
	}
	small := spread * flatness
	// The directions the points spread in, one after another.
	axis := scale(sub(points[far], points[0]), 1/spread)
	var second Point
	wide := 0.0
	for _, p := range points {
		d := sub(p, points[0])
		d = sub(d, scale(axis, dot(d, axis)))
		if l := length(d); l > wide {
			wide, second = l, d
		}
	}
	if wide <= small {
		return segment(points, axis)
	}
	second = scale(second, 1/wide)
	normal := cross(axis, second)
	tall, top := 0.0, 0
	for i, p := range points {
		if h := math.Abs(dot(sub(p, points[0]), normal)); h > tall {
			tall, top = h, i
		}
	}
	if tall <= small {
		return flat(points, axis, second)
	}
	return solid(points, far, top, axis, small)
}

func segment(points []Point, axis Point) Hull {
	low, high := 0, 0
	for i, p := range points {
		if dot(p, axis) < dot(points[low], axis) {
			low = i
		}
		if dot(p, axis) > dot(points[high], axis) {
			high = i
		}
	}
	return Hull{Edges: []Edge{{low, high, 2 * math.Pi}}, Ring: []int{low, high}}
}

// flat is Andrew's monotone chain in the plane of axes a and b.
func flat(points []Point, a, b Point) Hull {
	order := make([]int, len(points))
	xy := make([][2]float64, len(points))
	for i, p := range points {
		order[i], xy[i] = i, [2]float64{dot(p, a), dot(p, b)}
	}
	sort.Slice(order, func(i, j int) bool {
		p, q := xy[order[i]], xy[order[j]]
		return p[0] < q[0] || p[0] == q[0] && p[1] < q[1]
	})
	left := func(o, p, q int) float64 {
		return (xy[p][0]-xy[o][0])*(xy[q][1]-xy[o][1]) - (xy[p][1]-xy[o][1])*(xy[q][0]-xy[o][0])
	}
	var ring []int
	for range 2 {
		start := len(ring)
		for _, i := range order {
			for len(ring) >= start+2 && left(ring[len(ring)-2], ring[len(ring)-1], i) <= 0 {
				ring = ring[:len(ring)-1]
			}
			ring = append(ring, i)
		}
		ring = ring[:len(ring)-1]
		for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
			order[i], order[j] = order[j], order[i]
		}
	}
	h := Hull{Ring: ring}
	for i := range ring {
		h.Edges = append(h.Edges, Edge{ring[i], ring[(i+1)%len(ring)], math.Pi})
	}
	return h
}

// solid adds the points one by one to a tetrahedron, putting in place of the
// faces each one sees those from it to their outline.
func solid(points []Point, far, top int, axis Point, small float64) Hull {
	// The corner farthest from the line through the first two and in the
	// first face, so that the tetrahedron is not flat.
	side, best := 0, 0.0
	for i, p := range points {
		d := sub(p, points[0])
		if l := length(sub(d, scale(axis, dot(d, axis)))); l > best && i != top {
			n := cross(sub(points[far], points[0]), d)
			if math.Abs(dot(n, sub(points[top], points[0]))) > small*length(n) {
				side, best = i, l
			}
		}
	}
	middle := scale(add(add(points[0], points[far]), add(points[side], points[top])), 0.25)
	normal := func(f [3]int) Point {
		return cross(sub(points[f[1]], points[f[0]]), sub(points[f[2]], points[f[0]]))
	}
	outward := func(a, b, c int) [3]int {
		f := [3]int{a, b, c}
		if dot(normal(f), sub(points[a], middle)) < 0 {
			f[1], f[2] = f[2], f[1]
		}
		return f
	}
	faces := [][3]int{outward(0, far, side), outward(0, far, top), outward(0, side, top), outward(far, side, top)}
	for i, p := range points {
		if i == 0 || i == far || i == side || i == top {
			continue
		}
		var kept, seen [][3]int
		for _, f := range faces {
			n := normal(f)
			if dot(n, sub(p, points[f[0]])) > small*length(n) {
				seen = append(seen, f)
			} else {
				kept = append(kept, f)
			}
		}
		inner := map[[2]int]bool{}
		for _, f := range seen {
			for k := range 3 {
				inner[[2]int{f[k], f[(k+1)%3]}] = true
			}
		}
		for _, f := range seen {
			for k := range 3 {
				a, b := f[k], f[(k+1)%3]
				if !inner[[2]int{b, a}] {
					kept = append(kept, [3]int{a, b, i})
				}
			}
		}
		faces = kept
	}
	h := Hull{Faces: faces}
	normals := map[[2]int]Point{}
	for _, f := range faces {
		n := normal(f)
		n = scale(n, 1/length(n))
		for k := range 3 {
			a, b := f[k], f[(k+1)%3]
			if other, ok := normals[[2]int{b, a}]; ok {
				h.Edges = append(h.Edges, Edge{b, a, math.Atan2(length(cross(n, other)), dot(n, other))})
			}
			normals[[2]int{a, b}] = n
		}
	}
	return h
}

func add(a, b Point) Point           { return Point{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func sub(a, b Point) Point           { return Point{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func scale(a Point, k float64) Point { return Point{a[0] * k, a[1] * k, a[2] * k} }
func dot(a, b Point) float64         { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func length(a Point) float64         { return math.Sqrt(dot(a, a)) }
func cross(a, b Point) Point {
	return Point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
