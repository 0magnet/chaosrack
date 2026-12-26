package sheet

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// Place is where in a picture a place of the sheet is: from 0 to 1 both ways, u
// going on past 1 where the picture begins again.
type Place func(u, v float64) (across, up float64)

// skinLeast is the fewest steps a skin is made of each way, however few lines
// the sheet has.
const skinLeast = 48

// Skinned is the sheet as fine as a skin needs it.
func (s Sheet) Skinned() Sheet {
	s.Along, s.Across, s.Fine = min(max(s.Along*s.Fine, skinLeast), 192), min(max(s.Across*s.Fine, skinLeast), 96), 1
	return s
}

// Skin adds the sheet to out as triangles with a picture on them. points are
// those of the Mesh.
func (s Sheet) Skin(out *geom.Skin, points []Point, place Place) {
	nu, nv := s.steps()
	if !out.Room(len(points)) {
		return
	}
	mesh := s.Mesh()
	first := len(out.Vertices) / 5
	for i, p := range points {
		u, v := place(mesh[i][0], mesh[i][1])
		out.Add(p, u, v)
	}
	at := func(i, j int) uint16 { return uint16(first + i*(nv+1) + j) } //nolint:gosec // Room was asked
	cut := drawing{trim: s.Trim}
	for i := range nu {
		for j := range nv {
			a, b, c, d := at(i, j), at(i+1, j), at(i+1, j+1), at(i, j+1)
			cut.triangle(out, a, b, c)
			cut.triangle(out, a, c, d)
		}
	}
}

// triangle adds the part of a triangle that is inside the ball.
func (d *drawing) triangle(out *geom.Skin, corners ...uint16) {
	kept := make([]uint16, 0, 4)
	for k, c := range corners {
		next := corners[(k+1)%len(corners)]
		in, on := d.inside(skinAt(out, c)), d.inside(skinAt(out, next))
		if in {
			kept = append(kept, c)
		}
		if in != on && out.Room(1) {
			if on {
				kept = append(kept, d.rimCorner(out, next, c))
			} else {
				kept = append(kept, d.rimCorner(out, c, next))
			}
		}
	}
	for k := 2; k < len(kept); k++ {
		out.Triangles = append(out.Triangles, kept[0], kept[k-1], kept[k])
	}
}

func skinAt(s *geom.Skin, n uint16) Point {
	v := s.Vertices[5*int(n):]
	return Point{float64(v[0]), float64(v[1]), float64(v[2])}
}

// rimCorner is a new corner where the way from in to out leaves the ball.
func (d *drawing) rimCorner(s *geom.Skin, in, out uint16) uint16 {
	from, to := skinAt(s, in), skinAt(s, out)
	at := d.crossing(from, to)
	share := math.Sqrt(far(from, at) / math.Max(far(from, to), 1e-18))
	a, b := s.Vertices[5*int(in):], s.Vertices[5*int(out):]
	mix := func(k int) float64 { return float64(a[k]) + share*float64(b[k]-a[k]) }
	return s.Add(at, mix(3), mix(4))
}

// far is the square of how far a is from b.
func far(a, b Point) (sum float64) {
	for k := range a {
		sum += (a[k] - b[k]) * (a[k] - b[k])
	}
	return sum
}

// Wide is the shape of a picture, how many times as wide as it is high.
const Wide = 16.0 / 9

// Wrapped is the picture as often along u as leaves its shape about right, for a
// sheet whose v is the picture's height.
func (s Sheet) Wrapped(points []Point) Place {
	nu, nv := s.steps()
	var along, across float64
	for i := range nu + 1 {
		for j := range nv + 1 {
			p := points[i*(nv+1)+j]
			if i > 0 {
				along += math.Sqrt(far(p, points[(i-1)*(nv+1)+j])) / float64(nv+1)
			}
			if j > 0 {
				across += math.Sqrt(far(p, points[i*(nv+1)+j-1])) / float64(nu+1)
			}
		}
	}
	times := 1.0
	if across > 0 {
		times = min(max(math.Round(along/across/Wide), 1), 64)
	}
	return func(u, v float64) (float64, float64) { return u * times, v }
}

// SkinWrapped adds the sheet to out, made as fine as a skin needs it, with the
// picture Wrapped on it.
func (s Sheet) SkinWrapped(out *geom.Skin) {
	s = s.Skinned()
	mesh := s.Mesh()
	points := make([]Point, len(mesh))
	for i, at := range mesh {
		points[i] = s.At(at[0], at[1])
	}
	s.Skin(out, points, s.Wrapped(points))
}
