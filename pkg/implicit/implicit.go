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
	// for its sine and cosine.
	r, phase    float64
	slices, res int
	// ball leaves out what is drawn past this distance from the center; 0
	// keeps the whole cube.
	ball float64

	lines geom.Lines
	full  bool // the drawing ran out of vertices and is not whole

	grid []float64
	// across and up are the vertex on each grid edge of the plane being
	// traced, by the edge's first corner: a crossing is shared by the two
	// cells beside it, and drawn from one vertex. -1 is none yet.
	across, up []int32
}

func (t *tracer) coord(v float64) coord {
	if t.phase == 0 {
		return coord{at: v}
	}
	return coordOf(v, t.phase)
}

// trace draws the surface into t.lines.
func (t *tracer) trace() {
	t.lines, t.full = geom.Lines{}, false
	if t.slices < 1 || t.res < 2 || !(t.r > 0) {
		return
	}
	w := t.res + 1
	t.grid = make([]float64, w*w)
	t.across, t.up = make([]int32, w*w), make([]int32, w*w)
	along := make([]coord, w)
	for i := range along {
		along[i] = t.coord(-t.r + float64(i)*2*t.r/float64(t.res))
	}
	// The planes sit between the grid's own lines, so a cut never falls
	// exactly on a face of a box aligned with the axes, where a solid's side
	// would be all zeros and trace as noise.
	for axis := range 3 {
		for s := range t.slices {
			c := t.coord(-t.r + 2*t.r*(float64(s)+0.5)/float64(t.slices))
			for j := range along {
				v := &along[j]
				row := t.grid[j*w : j*w+w]
				switch axis {
				case 0:
					for i := range along {
						row[i] = t.field(&c, &along[i], v)
					}
				case 1:
					for i := range along {
						row[i] = t.field(&along[i], &c, v)
					}
				default:
					for i := range along {
						row[i] = t.field(&along[i], v, &c)
					}
				}
			}
			for i := range t.across {
				t.across[i], t.up[i] = -1, -1
			}
			for j := range t.res {
				for i := range t.res {
					t.square(axis, c.at, i, j)
					if t.full {
						return
					}
				}
			}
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
	a := j*w + i
	made, b := t.across, a+1
	switch k {
	case 1:
		a++
		made, b = t.up, a+w
	case 2:
		a += w
		b = a + 1
	case 3:
		made, b = t.up, a+w
	}
	if made[a] >= 0 {
		return made[a]
	}
	step := 2 * t.r / float64(t.res)
	f := t.grid[a] / (t.grid[a] - t.grid[b])
	u, v := -t.r+float64(a%w)*step, -t.r+float64(a/w)*step
	if b == a+1 {
		u += f * step
	} else {
		v += f * step
	}
	made[a] = t.vertex(axis, c, u, v)
	return made[a]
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
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return
		}
	}
	seg := func(e1, e2 int) {
		a, b := t.crossing(axis, c, i, j, e1), t.crossing(axis, c, i, j, e2)
		if !t.full {
			t.join(a, b)
		}
	}
	switch idx {
	case 1, 14:
		seg(3, 0)
	case 2, 13:
		seg(0, 1)
	case 3, 12:
		seg(3, 1)
	case 4, 11:
		seg(1, 2)
	case 6, 9:
		seg(0, 2)
	case 7, 8:
		seg(2, 3)
	case 5, 10:
		// A saddle: two opposite corners inside. Which pair of crossings
		// joins is decided by the center, as the surface there decides it.
		center := (v[0] + v[1] + v[2] + v[3]) / 4
		if (center < 0) == (idx == 5) {
			seg(3, 2)
			seg(0, 1)
		} else {
			seg(3, 0)
			seg(1, 2)
		}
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
