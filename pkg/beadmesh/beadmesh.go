// Package beadmesh builds a picture of beads joined by rods, with lettering,
// as a surface colored by the panel's palette: every part names its place
// along the palette and how brightly it is lit.
package beadmesh

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/dotmatrix"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Point is a place in the model's space, z toward the viewer.
type Point = [3]float64

// White is the hue of a part that is white and not in the palette's colors. The
// others go from 0 to 1.
const White = 2.0

// VerticesMax is how many vertices a 16-bit index reaches.
const VerticesMax = 1 << 16

// toLight is where the light comes from: above, to the left and in front.
var toLight = unit(Point{-0.45, 0.6, 0.75})

// Mesh is a surface being built. Parts past VerticesMax are left out.
type Mesh struct {
	verts []float32
	faces []uint16
	front int // one more than the faces before Front, 0 with none after it
}

// Reset empties the mesh and keeps its memory.
func (m *Mesh) Reset() { m.verts, m.faces, m.front = m.verts[:0], m.faces[:0], 0 }

// Front has the parts from here on drawn over the ones before.
func (m *Mesh) Front() { m.front = len(m.faces) + 1 }

// Vertices is how many vertices the mesh has.
func (m *Mesh) Vertices() int { return len(m.verts) / 5 }

// Surface is the mesh as it stands, good until the next Reset.
func (m *Mesh) Surface() *rasterview.Surface {
	s := &rasterview.Surface{Verts: m.verts, Faces: m.faces, Whitened: true}
	if m.front > 0 {
		s.Over = len(m.faces) - m.front + 1
	}
	return s
}

func (m *Mesh) room(n int) bool { return m.Vertices()+n <= VerticesMax }

func (m *Mesh) vertex(p Point, hue, lit float64) {
	const colored = 1 - rasterview.WhiteShare
	u := min(max(hue, 0), 1)*(colored-0.012) + 0.004
	if hue == White {
		u = 1 - rasterview.WhiteShare/2
	}
	m.verts = append(m.verts, float32(p[0]), float32(p[1]), float32(p[2]),
		float32(u), float32(min(max(lit, 0.01), 0.99)))
}

// halfway is halfway between the light and the viewer, where a gleam shows.
var halfway = unit(add(toLight, Point{0, 0, 1}))

// shade is how lit a part of brightness bright is where it faces normal.
func shade(normal Point, bright float64) float64 {
	gleam := math.Pow(max(dot(normal, halfway), 0), 24)
	return bright * (0.34 + 0.46*max(dot(normal, toLight), 0) + 0.12*max(normal[2], 0) + 0.25*gleam*bright)
}

// Rod joins a to b with a round rod of so many sides, hue and brightness
// going from the first of each pair to the second.
func (m *Mesh) Rod(a, b Point, radius [2]float64, hue, bright [2]float64, sides int) {
	along := sub(b, a)
	long := length(along)
	if long < 1e-9 || !m.room(2*sides) || radius[0] <= 0 && radius[1] <= 0 {
		return
	}
	along = scale(along, 1/long)
	// One edge of the rod faces the viewer, so that few sides still look round.
	toward := Point{0, 0, 1}
	if math.Abs(along[2]) > 0.95 {
		toward = Point{0, 1, 0}
	}
	side := unit(cross(along, toward))
	front := cross(side, along)
	first := m.Vertices()
	for i := range sides {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(sides))
		out := add(scale(front, cos), scale(side, sin))
		m.vertex(add(a, scale(out, radius[0])), hue[0], shade(out, bright[0]))
		m.vertex(add(b, scale(out, radius[1])), hue[1], shade(out, bright[1]))
	}
	for i := range sides {
		p, q := first+2*i, first+2*((i+1)%sides)
		m.triangle(p, q, p+1)
		m.triangle(q, q+1, p+1)
	}
}

func (m *Mesh) triangle(a, b, c int) {
	m.faces = append(m.faces, uint16(a), uint16(b), uint16(c)) //nolint:gosec // room keeps them under 65536
}

// beadShapes are a Bead's meridians and its rings between the poles, plain and fine.
var beadShapes = [2]struct{ around, rings int }{{7, 2}, {14, 6}}

// Bead is a ball. Fine draws it rounder, for one that is seen large.
func (m *Mesh) Bead(center Point, radius, hue, bright float64, fine bool) {
	shape := beadShapes[0]
	if fine {
		shape = beadShapes[1]
	}
	if radius <= 0 || !m.room(2+shape.around*shape.rings) {
		return
	}
	first := m.Vertices()
	// The poles face the viewer, where the shading matters most.
	put := func(n Point) { m.vertex(add(center, scale(n, radius)), hue, shade(n, bright)) }
	put(Point{0, 0, 1})
	for r := range shape.rings {
		down := math.Pi * float64(r+1) / float64(shape.rings+1)
		if !fine {
			down = [2]float64{0.9, 1.75}[r]
		}
		sinDown, cosDown := math.Sincos(down)
		for i := range shape.around {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(shape.around))
			put(Point{sinDown * cos, sinDown * sin, cosDown})
		}
	}
	put(Point{0, 0, -1})
	last := m.Vertices() - 1
	at := func(r, i int) int { return first + 1 + r*shape.around + i%shape.around }
	for i := range shape.around {
		m.triangle(first, at(0, i), at(0, i+1))
		for r := range shape.rings - 1 {
			m.triangle(at(r, i), at(r+1, i), at(r, i+1))
			m.triangle(at(r, i+1), at(r+1, i), at(r+1, i+1))
		}
		m.triangle(last, at(shape.rings-1, i+1), at(shape.rings-1, i))
	}
}

// Sheet fills a convex polygon with one flat color.
func (m *Mesh) Sheet(corners []Point, hue, bright float64) {
	if len(corners) < 3 || !m.room(len(corners)) {
		return
	}
	first := m.Vertices()
	for _, c := range corners {
		m.vertex(c, hue, bright)
	}
	for i := 2; i < len(corners); i++ {
		m.triangle(first, first+i-1, first+i)
	}
}

// Lettering writes text centered on at, facing the viewer, its letters high.
func (m *Mesh) Lettering(text string, at Point, high, hue, bright float64) {
	letters := []rune(text)
	dotSize := high / dotmatrix.Rows
	left := at[0] - float64(dotmatrix.Width(len(letters)))*dotSize/2
	top := at[1] + high/2
	for i, r := range letters {
		glyph := dotmatrix.Glyph(r)
		x := left + float64(i*(dotmatrix.Cols+dotmatrix.Gap))*dotSize
		for row, bits := range glyph {
			y := top - float64(row)*dotSize
			for col := 0; col < dotmatrix.Cols; col++ {
				run := 0
				for col+run < dotmatrix.Cols && bits&(1<<(dotmatrix.Cols-1-col-run)) != 0 {
					run++
				}
				if run == 0 {
					continue
				}
				if !m.room(4) {
					return
				}
				x0, x1 := x+float64(col)*dotSize, x+float64(col+run)*dotSize
				m.Sheet([]Point{{x0, y, at[2]}, {x1, y, at[2]}, {x1, y - dotSize, at[2]}, {x0, y - dotSize, at[2]}}, hue, bright)
				col += run
			}
		}
	}
}

// LetteringWidth is how wide text is at letters so high.
func LetteringWidth(text string, high float64) float64 {
	return float64(dotmatrix.Width(len([]rune(text)))) * high / dotmatrix.Rows
}

// Turned is p turned about the upright axis by yaw and then tipped toward the
// viewer by pitch, in radians.
func Turned(p Point, yaw, pitch float64) Point {
	sy, cy := math.Sincos(yaw)
	sp, cp := math.Sincos(pitch)
	x, z := p[0]*cy+p[2]*sy, p[2]*cy-p[0]*sy
	return Point{x, p[1]*cp - z*sp, z*cp + p[1]*sp}
}

// Unturned undoes Turned.
func Unturned(p Point, yaw, pitch float64) Point {
	sy, cy := math.Sincos(yaw)
	sp, cp := math.Sincos(pitch)
	y, z := p[1]*cp+p[2]*sp, p[2]*cp-p[1]*sp
	return Point{p[0]*cy - z*sy, y, z*cy + p[0]*sy}
}

func add(a, b Point) Point           { return Point{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func sub(a, b Point) Point           { return Point{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func scale(a Point, k float64) Point { return Point{a[0] * k, a[1] * k, a[2] * k} }
func dot(a, b Point) float64         { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func length(a Point) float64         { return math.Sqrt(dot(a, a)) }
func unit(a Point) Point             { return scale(a, 1/math.Max(length(a), 1e-12)) }
func cross(a, b Point) Point {
	return Point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
