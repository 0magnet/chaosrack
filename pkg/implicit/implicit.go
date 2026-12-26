// Package implicit draws a surface given as an equation, F(x, y, z) = 0, as
// lines.
//
// A surface written this way has no vertices or edges to draw: it is wherever
// F changes sign. The rack draws in lines, so the surface is drawn the way a
// drafter or a topographic map would draw one, by its contours: it is cut by
// evenly spaced planes across each axis, and where each plane meets it is
// traced (marching squares). A sphere is rings of circles, a cube squares,
// a gyroid woven curves; the lines are the shape without a mesh in between.
//
// Contours traces any function. Periodic and Algebraic are the rack's Minimal
// Surfaces and Algebraic Surface models, catalogs of known surfaces drawn that way.
package implicit

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// Field is the surface's function. Negative is inside, positive outside, and
// the surface is where it is zero.
type Field func(x, y, z float64) float64

// MaxVerts caps the drawing so its indices fit in 16 bits.
const MaxVerts = 65535

// Contours cuts the cube [-r, r]³ by slices planes across each axis and traces
// where each meets the surface on a res×res grid. It returns line segments as
// vertex pairs (x, y, z each), stopping early rather than passing MaxVerts.
func Contours(f Field, r float64, slices, res int) []float32 {
	t := tracer{field: func(x, y, z *coord) float64 { return f(x.at, y.at, z.at) }, r: r, slices: slices, res: res}
	t.trace()
	idx := t.lines.Indices
	idx = idx[:min(len(idx), MaxVerts-1)]
	out := make([]float32, 0, len(idx)*3)
	for _, i := range idx {
		out = append(out, t.lines.Vertices[3*int(i):3*int(i)+3]...)
	}
	return out
}

// coord is one coordinate of a point with the sine and cosine of its phase,
// worked out once for each grid line rather than at every point: a periodic
// surface is nothing but these. cosRoot3 is the cosine of √3 times the phase,
// for a surface on a lattice of triangles.
type coord struct{ at, sin, cos, cosRoot3 float64 }

func coordOf(at, phase float64) coord {
	s, c := math.Sincos(at * phase)
	return coord{at, s, c, math.Cos(math.Sqrt(3) * at * phase)}
}

// tracer is one drawing of a surface by its contours.
type tracer struct {
	field func(x, y, z *coord) float64
	// r is half the cube's side, and phase what a coordinate is multiplied by
	// for its sine and cosine, along x, y and z.
	r           float64
	phase       [3]float64
	slices, res int
	// ball leaves out what is drawn past this distance from the center; 0
	// keeps the whole cube.
	ball float64

	lines geom.Lines
	full  bool // the drawing ran out of vertices and is not whole

	grid  []float64
	along [3][]coord // the grid's lines, along x, y and z
	// across and up are the vertex on each grid edge of the plane being
	// traced, by the edge's first corner: a crossing is shared by the two
	// cells beside it, and drawn from one vertex. -1 is none yet.
	across, up []int32
}

func (t *tracer) coord(axis int, v float64) coord {
	if t.phase[axis] == 0 {
		return coord{at: v}
	}
	return coordOf(v, t.phase[axis])
}

// trace draws the surface into t.lines.
func (t *tracer) trace() {
	t.lines, t.full = geom.Lines{}, false
	if t.slices < 1 || t.res < 2 || !(t.r > 0) {
		return
	}
	t.eachPlane(func(axis int, at float64) bool {
		t.squares(axis, at)
		return !t.full
	})
}

// planeAt is where plane s across an axis is. The planes sit between the
// grid's own lines, so a cut never falls exactly on a face of a box aligned
// with the axes, where a solid's side would be all zeros and trace as noise.
func (t *tracer) planeAt(s int) float64 {
	return -t.r + 2*t.r*(float64(s)+0.5)/float64(t.slices)
}

// eachPlane fills the grid with the field on each plane in turn, for next to
// use, until next has had enough.
func (t *tracer) eachPlane(next func(axis int, at float64) bool) {
	w := t.res + 1
	if len(t.grid) != w*w {
		t.grid = make([]float64, w*w)
		t.across, t.up = make([]int32, w*w), make([]int32, w*w)
	}
	for a := range t.along {
		if len(t.along[a]) != w {
			t.along[a] = make([]coord, w)
		}
		for i := range t.along[a] {
			t.along[a][i] = t.coord(a, -t.r+float64(i)*2*t.r/float64(t.res))
		}
	}
	xs, ys, zs := t.along[0], t.along[1], t.along[2]
	for axis := range 3 {
		for s := range t.slices {
			c := t.coord(axis, t.planeAt(s))
			for j := range w {
				row := t.grid[j*w : j*w+w]
				switch axis {
				case 0:
					for i := range ys {
						row[i] = t.field(&c, &ys[i], &zs[j])
					}
				case 1:
					for i := range xs {
						row[i] = t.field(&xs[i], &c, &zs[j])
					}
				default:
					for i := range xs {
						row[i] = t.field(&xs[i], &ys[j], &c)
					}
				}
			}
			if !next(axis, c.at) {
				return
			}
		}
	}
}

// squares traces the plane the grid holds, at c across axis.
func (t *tracer) squares(axis int, c float64) {
	for i := range t.across {
		t.across[i], t.up[i] = -1, -1
	}
	w := t.res + 1
	for j := range t.res {
		low, high := t.grid[j*w:j*w+w], t.grid[(j+1)*w:(j+2)*w]
		high = high[:len(low)]
		left, leftHigh := low[0] < 0, high[0] < 0
		for i := 1; i < len(low); i++ {
			right, rightHigh := low[i] < 0, high[i] < 0
			if left != right || left != leftHigh || left != rightHigh {
				t.square(axis, c, i-1, j)
				if t.full {
					return
				}
			}
			left, leftHigh = right, rightHigh
		}
	}
}

// compact drops the vertices no segment uses, which the ball cut leaves, so
// that a drawing is framed by what is drawn.
func (t *tracer) compact() {
	moved := make([]int32, len(t.lines.Vertices)/3)
	kept := t.lines.Vertices[:0:0]
	for i, v := range t.lines.Indices {
		if moved[v] == 0 {
			kept = append(kept, t.lines.Vertices[3*int(v):3*int(v)+3]...)
			moved[v] = int32(len(kept) / 3) //nolint:gosec // under MaxVerts
		}
		t.lines.Indices[i] = uint16(moved[v] - 1) //nolint:gosec // as above
	}
	t.lines.Vertices = kept
}

// crossing is the vertex where the surface crosses edge k of cell (i, j), the
// edges running counterclockwise from the bottom one.
func (t *tracer) crossing(axis int, c float64, i, j, k int) int32 {
	w := t.res + 1
	made, next := t.across, 1
	switch k {
	case 1:
		i++
		made, next = t.up, w
	case 2:
		j++
	case 3:
		made, next = t.up, w
	}
	a := j*w + i
	if n := made[a]; n >= 0 {
		return n
	}
	step := 2 * t.r / float64(t.res)
	f := t.grid[a] / (t.grid[a] - t.grid[a+next])
	u, v := -t.r+float64(i)*step, -t.r+float64(j)*step
	if next == 1 {
		u += f * step
	} else {
		v += f * step
	}
	n := t.vertex(axis, c, u, v)
	made[a] = n
	return n
}

// vertex adds the point (u, v) of the plane at c across axis.
func (t *tracer) vertex(axis int, c, u, v float64) int32 {
	n := len(t.lines.Vertices) / 3
	if n >= MaxVerts {
		t.full = true
		return 0
	}
	x, y, z := u, v, c
	switch axis {
	case 0:
		x, y, z = c, u, v
	case 1:
		x, y, z = u, c, v
	}
	t.lines.Vertices = append(t.lines.Vertices, float32(x), float32(y), float32(z))
	return int32(n) //nolint:gosec // under MaxVerts
}

// square traces the surface across one grid cell: the classic marching
// squares, with the saddle case split by the cell's center value.
func (t *tracer) square(axis int, c float64, i, j int) {
	w := t.res + 1
	g := t.grid
	// Corners counterclockwise from the bottom left.
	v := [4]float64{g[j*w+i], g[j*w+i+1], g[(j+1)*w+i+1], g[(j+1)*w+i]}
	idx := 0
	for k, x := range v {
		if x < 0 {
			idx |= 1 << k
		}
	}
	if idx == 0 || idx == 15 {
		return
	}
	sum := v[0] + v[1] + v[2] + v[3]
	if sum-sum != 0 { // one is no number, or infinite
		return
	}
	if idx == 5 || idx == 10 {
		// A saddle: two opposite corners inside. Which pair of crossings
		// joins is decided by the center, as the surface there decides it.
		if (sum < 0) == (idx == 5) {
			t.segment(axis, c, i, j, 3, 2)
			t.segment(axis, c, i, j, 0, 1)
		} else {
			t.segment(axis, c, i, j, 3, 0)
			t.segment(axis, c, i, j, 1, 2)
		}
		return
	}
	e := squareEdges[idx]
	t.segment(axis, c, i, j, e[0], e[1])
}

// squareEdges are the edges a line goes in and out by, for the corners inside a
// cell, one bit each.
var squareEdges = [16][2]int{
	1: {3, 0}, 14: {3, 0}, 2: {0, 1}, 13: {0, 1}, 3: {3, 1}, 12: {3, 1},
	4: {1, 2}, 11: {1, 2}, 6: {0, 2}, 9: {0, 2}, 7: {2, 3}, 8: {2, 3},
}

// segment joins the crossings of two edges of cell (i, j).
func (t *tracer) segment(axis int, c float64, i, j, e1, e2 int) {
	a, b := t.crossing(axis, c, i, j, e1), t.crossing(axis, c, i, j, e2)
	if !t.full {
		t.join(a, b)
	}
}

// join draws the segment from vertex a to vertex b, or the part of it inside
// the ball.
func (t *tracer) join(a, b int32) {
	if t.ball > 0 {
		p, q := t.point(a), t.point(b)
		pin, qin := dot(p, p) <= t.ball*t.ball, dot(q, q) <= t.ball*t.ball
		switch {
		case !pin && !qin:
			return
		case !pin:
			a = t.rim(q, p)
		case !qin:
			b = t.rim(p, q)
		}
		if t.full {
			return
		}
	}
	t.lines.Indices = append(t.lines.Indices, uint16(a), uint16(b)) //nolint:gosec // vertex counts them under MaxVerts
}

func (t *tracer) point(i int32) [3]float64 {
	v := t.lines.Vertices[3*i:]
	return [3]float64{float64(v[0]), float64(v[1]), float64(v[2])}
}

func dot(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// rim adds the point where the segment from in, inside the ball, to out,
// outside it, leaves it.
func (t *tracer) rim(in, out [3]float64) int32 {
	d := [3]float64{out[0] - in[0], out[1] - in[1], out[2] - in[2]}
	a, b, c := dot(d, d), dot(in, d), dot(in, in)-t.ball*t.ball
	f := (-b + math.Sqrt(max(b*b-a*c, 0))) / a
	// The default axis of vertex takes the point as it is.
	return t.vertex(2, in[2]+f*d[2], in[0]+f*d[0], in[1]+f*d[1])
}
