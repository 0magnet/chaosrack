// Package sheet draws a surface given as a point for every u and v, as the
// lines of constant u and of constant v on it. The soap films, the one-sided
// surfaces and the knots are drawn by it.
package sheet

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// Point is a place in space.
type Point = [3]float64

// Sheet is a surface over the square from 0 to 1 in u and in v.
type Sheet struct {
	At func(u, v float64) Point
	// Along is how many steps of u there are and Across of v, with a line at the
	// end of each.
	Along, Across int
	// ClosedU and ClosedV say that u = 1 or v = 1 is where 0 is, so that its line
	// is not drawn twice.
	ClosedU, ClosedV bool
	// Fine is how many straight pieces each step is drawn as, 1 at least.
	Fine int
	// Trim is how far from the middle the surface goes on, 0 for all of it. The
	// rim is drawn where it is cut.
	Trim float64
}

// Mesh are the places of u and v that the sheet is drawn from, in the order of
// the points that DrawPoints takes.
func (s Sheet) Mesh() [][2]float64 {
	nu, nv := s.steps()
	out := make([][2]float64, 0, (nu+1)*(nv+1))
	for i := range nu + 1 {
		for j := range nv + 1 {
			out = append(out, [2]float64{float64(i) / float64(nu), float64(j) / float64(nv)})
		}
	}
	return out
}

func (s Sheet) steps() (nu, nv int) {
	fine := max(s.Fine, 1)
	return s.Along * fine, s.Across * fine
}

// Draw adds the sheet's lines to out.
func (s Sheet) Draw(out *geom.Lines) {
	mesh := s.Mesh()
	points := make([]Point, len(mesh))
	for i, at := range mesh {
		points[i] = s.At(at[0], at[1])
	}
	s.DrawPoints(out, points)
}

// DrawPoints is Draw from the points of the Mesh.
func (s Sheet) DrawPoints(out *geom.Lines, points []Point) {
	fine := max(s.Fine, 1)
	nu, nv := s.steps()
	d := drawing{out: out, trim: s.Trim, vertex: make([]int32, len(points))}
	at := func(i, j int) corner { return corner{points[i*(nv+1)+j], i*(nv+1) + j} }
	for i := 0; i <= nu; i += fine {
		if i == nu && s.ClosedU {
			break
		}
		for j := range nv {
			d.line(at(i, j), at(i, j+1))
		}
	}
	for j := 0; j <= nv; j += fine {
		if j == nv && s.ClosedV {
			break
		}
		for i := range nu {
			d.line(at(i, j), at(i+1, j))
		}
	}
	if s.Trim <= 0 {
		return
	}
	for i := range nu {
		for j := range nv {
			a, b, c, e := at(i, j), at(i+1, j), at(i+1, j+1), at(i, j+1)
			d.rim(a, b, c)
			d.rim(a, c, e)
		}
	}
}

// corner is a point of the mesh and its number in it.
type corner struct {
	at Point
	n  int
}

// drawing is lines on their way out, with the vertex each corner of the mesh
// has there, counted from 1.
type drawing struct {
	out    *geom.Lines
	trim   float64
	vertex []int32
}

func (d *drawing) inside(p Point) bool {
	return d.trim <= 0 || p[0]*p[0]+p[1]*p[1]+p[2]*p[2] <= d.trim*d.trim
}

// room reports whether n more vertices fit.
func (d *drawing) room(n int) bool { return len(d.out.Vertices)/3+n <= geom.MaxVertices }

func (d *drawing) add(p Point) uint16 {
	d.out.Vertices = append(d.out.Vertices, float32(p[0]), float32(p[1]), float32(p[2]))
	return uint16(len(d.out.Vertices)/3 - 1) //nolint:gosec // room was asked
}

func (d *drawing) corner(c corner) uint16 {
	if d.vertex[c.n] == 0 {
		d.vertex[c.n] = int32(d.add(c.at)) + 1
	}
	return uint16(d.vertex[c.n] - 1) //nolint:gosec // add made it
}

func (d *drawing) line(a, b corner) {
	in, on := d.inside(a.at), d.inside(b.at)
	if !in && !on || !d.room(2) {
		return
	}
	if in && on {
		d.out.Indices = append(d.out.Indices, d.corner(a), d.corner(b))
		return
	}
	if on {
		a, b = b, a
	}
	d.out.Indices = append(d.out.Indices, d.corner(a), d.add(d.crossing(a.at, b.at)))
}

// crossing is where the line from in to out leaves the ball.
func (d *drawing) crossing(in, out Point) Point {
	var along, from, long float64
	for k := range in {
		step := out[k] - in[k]
		along += in[k] * step
		from += in[k] * in[k]
		long += step * step
	}
	t := (math.Sqrt(along*along+long*(d.trim*d.trim-from)) - along) / long
	for k := range in {
		in[k] += t * (out[k] - in[k])
	}
	return in
}

// rim draws where the ball cuts a triangle of the mesh.
func (d *drawing) rim(a, b, c corner) {
	switch in := [3]bool{d.inside(a.at), d.inside(b.at), d.inside(c.at)}; {
	case in[0] == in[1] && in[1] == in[2]:
		return
	case in[0] == in[1]:
		a, b, c = c, a, b
	case in[0] == in[2]:
		a, b = b, a
	}
	if !d.room(2) {
		return
	}
	cut := func(p, q corner) uint16 {
		if d.inside(q.at) {
			p, q = q, p
		}
		return d.add(d.crossing(p.at, q.at))
	}
	d.out.Indices = append(d.out.Indices, cut(a, b), cut(a, c))
}
