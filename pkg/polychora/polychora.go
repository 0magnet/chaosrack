// Package polychora draws the six regular solids of four dimensions, turned there
// and seen in perspective from there, as a solid is drawn on paper one dimension
// down.
//
// Their corners are H. S. M. Coxeter's (Regular Polytopes, 1973, sections 8.2 and
// 8.7), each solid's set on the sphere of radius 1.
package polychora

import (
	"fmt"
	"math"
	"sync"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// Point is a place in four dimensions, the fourth last.
type Point = [4]float64

// Which solid is drawn, the FORM knob's values.
const (
	Cells5 = iota
	Tesseract
	Cells16
	Cells24
	Cells120
	Cells600
	NumForms
)

// FormNames name them, as the FORM dial's values.
var FormNames = []string{"5-cell", "tesseract", "16-cell", "24-cell", "120-cell", "600-cell"}

// Polychoron is a solid's corners and the edges between them.
type Polychoron struct {
	Corners []Point
	Edges   [][2]int
}

// solid is how a solid is made and what is said of it.
type solid struct {
	corners      func() []Point
	cells, faces int
	cell         string
	flat         string // the solid of three dimensions it is the like of, if any
}

var solids = [NumForms]solid{
	Cells5:    {corners: simplexCorners, cells: 5, faces: 10, cell: "tetrahedra", flat: "the tetrahedron"},
	Tesseract: {corners: tesseractCorners, cells: 8, faces: 24, cell: "cubes", flat: "the cube"},
	Cells16:   {corners: axisCorners, cells: 16, faces: 32, cell: "tetrahedra", flat: "the octahedron"},
	Cells24:   {corners: func() []Point { return append(axisCorners(), tesseractCorners()...) }, cells: 24, faces: 96, cell: "octahedra"},
	Cells120:  {corners: cells120Corners, cells: 120, faces: 720, cell: "dodecahedra", flat: "the dodecahedron"},
	Cells600:  {corners: cells600Corners, cells: 600, faces: 1200, cell: "tetrahedra", flat: "the icosahedron"},
}

// made are the solids, each made when it is first drawn.
var made = func() (out [NumForms]func() Polychoron) {
	for i := range out {
		out[i] = sync.OnceValue(func() Polychoron {
			corners := solids[i].corners()
			return Polychoron{Corners: corners, Edges: edgesOf(corners)}
		})
	}
	return out
}()

func formOf(form int) int { return min(max(form, 0), NumForms-1) }

// Of is a solid of FORM.
func Of(form int) Polychoron { return made[formOf(form)]() }

func dot(a, b Point) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] + a[3]*b[3] }

// edgesOf joins every two corners that are as near as any two are.
func edgesOf(corners []Point) (out [][2]int) {
	most := -1.0
	for i, a := range corners {
		for _, b := range corners[:i] {
			most = max(most, dot(a, b))
		}
	}
	for i, a := range corners {
		for j, b := range corners[:i] {
			if dot(a, b) > most-1e-9 {
				out = append(out, [2]int{j, i})
			}
		}
	}
	return out
}

func simplexCorners() []Point {
	h, w := math.Sqrt(5)/4, -0.25
	return []Point{{h, h, h, w}, {h, -h, -h, w}, {-h, h, -h, w}, {-h, -h, h, w}, {0, 0, 0, 1}}
}

func tesseractCorners() (out []Point) {
	for i := range 16 {
		p := Point{0.5, 0.5, 0.5, 0.5}
		for k := range p {
			if i>>k&1 != 0 {
				p[k] = -0.5
			}
		}
		out = append(out, p)
	}
	return out
}

func axisCorners() (out []Point) {
	for k := range 4 {
		var p, q Point
		p[k], q[k] = 1, -1
		out = append(out, p, q)
	}
	return out
}

// evenOrders are the ways to deal four things out by an even number of swaps.
var evenOrders = [12][4]int{
	{0, 1, 2, 3}, {0, 2, 3, 1}, {0, 3, 1, 2}, {1, 0, 3, 2}, {1, 2, 0, 3}, {1, 3, 2, 0},
	{2, 0, 1, 3}, {2, 1, 3, 0}, {2, 3, 0, 1}, {3, 0, 2, 1}, {3, 1, 0, 2}, {3, 2, 1, 0},
}

// cells600Corners are the 24-cell's corners and 96 more, which cut each of its
// edges in the golden ratio.
func cells600Corners() []Point {
	out := append(axisCorners(), tesseractCorners()...)
	for _, order := range evenOrders {
		for i := range 8 {
			p := [4]float64{math.Phi / 2, 0.5, 1 / math.Phi / 2, 0}
			for k := range 3 {
				if i>>k&1 != 0 {
					p[k] = -p[k]
				}
			}
			var to Point
			for k, at := range order {
				to[at] = p[k]
			}
			out = append(out, to)
		}
	}
	return out
}

// cells120Corners are the middles of the 600-cell's cells, pushed out to the
// sphere: the two solids are each other's dual.
func cells120Corners() (out []Point) {
	of := Polychoron{Corners: cells600Corners()}
	of.Edges = edgesOf(of.Corners)
	near := make([][]bool, len(of.Corners))
	for i := range near {
		near[i] = make([]bool, len(of.Corners))
	}
	for _, e := range of.Edges {
		near[e[0]][e[1]], near[e[1]][e[0]] = true, true
	}
	for _, e := range of.Edges {
		for c := e[1] + 1; c < len(near); c++ {
			for d := c + 1; near[e[0]][c] && near[e[1]][c] && d < len(near); d++ {
				if !near[e[0]][d] || !near[e[1]][d] || !near[c][d] {
					continue
				}
				var p Point
				for _, i := range []int{e[0], e[1], c, d} {
					for k := range p {
						p[k] += of.Corners[i][k]
					}
				}
				long := math.Sqrt(dot(p, p))
				for k := range p {
					p[k] /= long
				}
				out = append(out, p)
			}
		}
	}
	return out
}

// ViewMax is the strongest perspective from the fourth dimension.
const ViewMax = 0.9

// Shape is a solid and how it is seen.
type Shape struct {
	Form int
	// Turn is how far it is turned in the planes of x, y and z with the fourth
	// axis, in degrees.
	Turn [3]float64
	// View is how strong the perspective is: 0 is none, and at 1 the eye would
	// be on the sphere of the corners.
	View float64
}

// Project is where the turned corner p is seen, in three dimensions. No corner
// of a solid is ever seen farther than 1 from the middle, which is why what is
// nearer the eye is not simply drawn larger.
func (s Shape) Project(p Point) [3]float64 {
	for k, degrees := range s.Turn {
		sin, cos := math.Sincos(degrees * math.Pi / 180)
		p[k], p[3] = p[k]*cos-p[3]*sin, p[k]*sin+p[3]*cos
	}
	view := min(max(s.View, 0), ViewMax)
	near := math.Sqrt(1-view*view) / (1 - view*p[3])
	return [3]float64{p[0] * near, p[1] * near, p[2] * near}
}

// Draw is the solid's edges.
func Draw(s Shape) geom.Lines {
	of := Of(s.Form)
	out := geom.Lines{Vertices: make([]float32, 0, 3*len(of.Corners)), Indices: make([]uint16, 0, 2*len(of.Edges))}
	for _, corner := range of.Corners {
		p := s.Project(corner)
		out.Vertices = append(out.Vertices, float32(p[0]), float32(p[1]), float32(p[2]))
	}
	for _, e := range of.Edges {
		out.Indices = append(out.Indices, uint16(e[0]), uint16(e[1])) //nolint:gosec // 600 corners at most
	}
	return out
}

// EquationLines are the Equation module's four lines.
func EquationLines(s Shape) [4][2]string {
	form := formOf(s.Form)
	is, of := solids[form], Of(form)
	like := "nothing like it in three dimensions"
	if is.flat != "" {
		like = "the like of " + is.flat
	}
	return [4][2]string{
		{"solid", fmt.Sprintf("the %s: %d %s, %d faces, %d edges, %d corners", FormNames[form], is.cells, is.cell, is.faces, len(of.Edges), len(of.Corners))},
		{"is", like},
		{"turned", fmt.Sprintf("%g° from x, %g° from y and %g° from z into the fourth dimension", s.Turn[0], s.Turn[1], s.Turn[2])},
		{"seen", "x, y, z = (X, Y, Z) √(1 - v²) / (1 - vW)"},
	}
}
