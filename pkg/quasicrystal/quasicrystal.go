// Package quasicrystal draws tilings that never repeat and yet have a turn of
// five, eight, ten or twelve in them, which no repeating pattern can have.
//
// Each is a slice through a plain grid of cubes in four, five or six dimensions,
// seen from the side ("cut and project"). It is found by N. G. de Bruijn's way
// (Algebraic theory of Penrose's non-periodic tilings, 1981): a family of evenly
// spaced lines or planes across each edge direction, and a tile wherever as many
// of them meet as there are dimensions.
package quasicrystal

import (
	"fmt"
	"math"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// Which tiling is drawn, the FORM knob's values.
const (
	Penrose = iota
	Octagonal
	Dodecagonal
	Icosahedral
	NumForms
)

// FormNames name them, as the FORM dial's values.
var FormNames = []string{"penrose", "octagonal", "dodecagonal", "icosahedral"}

// waysMax is the most edge directions a tiling has.
const waysMax = 6

// CellsMax is the most edges there are from the middle out, for the flat tilings
// and for the solid one.
const (
	CellsMax      = 14
	cellsMaxSolid = 5
)

type point = [3]float64

// tiling is a form: the directions its edges have and, for each, where that
// direction points in the space that is projected away, along which the slice is
// moved.
type tiling struct {
	ways, across []point
	// level is added to where every family of lines is.
	level        float64
	dims         int
	title, tiles string
}

var tilings = [NumForms]tiling{
	Penrose: flatTiling(5, 2*math.Pi/5, 2, "Penrose's tiling (R. Penrose, 1974), with a turn of five in it",
		"two rhombs, of 72° and 36°, 1.618 of the first to one of the second"),
	Octagonal: flatTiling(4, math.Pi/4, 3, "the Ammann-Beenker tiling (R. Ammann, 1977), with a turn of eight in it",
		"a square and a rhomb of 45°"),
	Dodecagonal: dodecagonalTiling(),
	Icosahedral: icosahedralTiling(),
}

// dodecagonalTiling has directions that are sums of two others, whose lines
// would meet three at a time if they were not half a step off.
func dodecagonalTiling() tiling {
	t := flatTiling(6, math.Pi/6, 5, "a tiling with a turn of twelve in it, as some alloys have", "a square and rhombs of 60° and 30°")
	t.level = 0.5
	return t
}

// flatTiling has n edge directions, step apart. In the space projected away each
// is turned so many times as far.
func flatTiling(n int, step, times float64, title, tiles string) tiling {
	t := tiling{dims: 2, title: title, tiles: tiles}
	for i := range n {
		sin, cos := math.Sincos(step * float64(i))
		t.ways = append(t.ways, point{cos, sin})
		sin, cos = math.Sincos(step * times * float64(i))
		t.across = append(t.across, point{cos, sin})
	}
	return t
}

// icosahedralTiling has its edges along the lines through an icosahedron's
// corners. The space projected away has the same six with √5 taken for -√5.
func icosahedralTiling() tiling {
	t := tiling{
		dims:  3,
		title: "the icosahedral tiling (R. Ammann; P. Kramer and R. Neri, 1984), the pattern of the first quasicrystal, found by D. Shechtman",
		tiles: "two rhombohedra, a thick and a flat one, 1.618 of the first to one of the second",
	}
	corner := func(golden float64) []point {
		long := math.Sqrt(1 + golden*golden)
		a, b := 1/long, golden/long
		return []point{{a, b, 0}, {-a, b, 0}, {0, a, b}, {0, -a, b}, {b, 0, a}, {b, 0, -a}}
	}
	t.ways, t.across = corner(math.Phi), corner(1-math.Phi)
	return t
}

// Shape is a tiling and what the knobs make of it.
type Shape struct {
	Form int
	// Cells is how many edges there are from the middle to the rim.
	Cells float64
	// Shift is how far the slice is moved across the grid. The pattern stays one
	// of its kind, and tiles here and there change places.
	Shift float64
	// Roof lifts each corner of a flat tiling by the grid's own height there.
	Roof float64
	// Apart is how far each tile is drawn in from its neighbors.
	Apart float64
	Draft bool
}

// place is a corner in the grid of many dimensions.
type place [waysMax]int8

// Tile is one tile: its corner nearest the grid's beginning and the directions
// its edges go in.
type Tile struct {
	At    place
	Edges [3]int
}

func formOf(form int) int { return min(max(form, 0), NumForms-1) }

// offsets are where each family's line or plane nearest the middle is. The slice
// starts a little off the grid's own middle, where more of them would meet at
// one point than make a tile.
func (s Shape) offsets(t *tiling) (out [waysMax]float64) {
	start := point{0.213, 0.0871, 0.1319}
	start[0] += s.Shift
	for i, a := range t.across {
		out[i] = t.level + a[0]*start[0] + a[1]*start[1] + a[2]*start[2]
	}
	return out
}

// cells is Cells as the form can have it.
func (s Shape) cells() float64 {
	most := float64(CellsMax)
	if formOf(s.Form) == Icosahedral {
		most = cellsMaxSolid
	}
	if s.Draft {
		most /= 2
	}
	return min(max(s.Cells, 1), most)
}

// Tiles are the tiles whose middles are within Cells edges of the middle.
func (s Shape) Tiles() (out []Tile) {
	t := &tilings[formOf(s.Form)]
	offsets, cells := s.offsets(t), s.cells()
	// A place in the plane of the lines is this much nearer the middle than its
	// tile, but for a bounded error.
	reach := cells*float64(t.dims)/float64(len(t.ways)) + 1
	var pick func(from int, edges []int)
	pick = func(from int, edges []int) {
		if len(edges) == t.dims {
			t.meetings(edges, offsets, reach, func(tile Tile) {
				m := t.middle(tile, offsets)
				if m[0]*m[0]+m[1]*m[1]+m[2]*m[2] <= cells*cells {
					out = append(out, tile)
				}
			})
			return
		}
		for i := from; i < len(t.ways); i++ {
			pick(i+1, append(edges, i))
		}
	}
	pick(0, make([]int, 0, 3))
	return out
}

// meetings calls found for the tile where a line or plane of each family of
// edges meet, for all that do within reach of the middle.
func (t *tiling) meetings(edges []int, offsets [waysMax]float64, reach float64, found func(Tile)) {
	var ways [3]point
	for k, e := range edges {
		ways[k] = t.ways[e]
	}
	if t.dims == 2 {
		ways[2] = point{0, 0, 1}
	}
	volume := dot(ways[0], cross(ways[1], ways[2]))
	if math.Abs(volume) < 1e-9 {
		return
	}
	// The point x with x·way = the wanted height, for each of the three ways.
	var back [3]point
	for k := range back {
		back[k] = scaled(cross(ways[(k+1)%3], ways[(k+2)%3]), 1/volume)
	}
	most := int(math.Ceil(reach + 1))
	var lines [3]int
	var walk func(k int, x point)
	walk = func(k int, x point) {
		if k == len(edges) {
			if dot(x, x) > reach*reach {
				return
			}
			tile := Tile{}
			copy(tile.Edges[:], edges)
			for i, way := range t.ways {
				tile.At[i] = int8(math.Ceil(dot(x, way) + offsets[i]))
			}
			for j, e := range edges {
				tile.At[e] = int8(lines[j]) //nolint:gosec // a few dozen at most
			}
			found(tile)
			return
		}
		for n := -most; n <= most; n++ {
			lines[k] = n
			height := float64(n) - offsets[edges[k]]
			walk(k+1, added(x, scaled(back[k], height)))
		}
	}
	walk(0, point{})
}

// corner is where a place of the grid is in the tiling, in edges from the
// middle.
func (t *tiling) corner(at place, offsets [waysMax]float64) (p point) {
	for i, way := range t.ways {
		p = added(p, scaled(way, float64(at[i])-offsets[i]-0.5))
	}
	return p
}

func (t *tiling) middle(tile Tile, offsets [waysMax]float64) point {
	p := t.corner(tile.At, offsets)
	for _, e := range tile.Edges[:t.dims] {
		p = added(p, scaled(t.ways[e], 0.5))
	}
	return p
}

func dot(a, b point) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func added(a, b point) point { return point{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }

func scaled(a point, k float64) point { return point{a[0] * k, a[1] * k, a[2] * k} }

func cross(a, b point) point {
	return point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// Draw is the tiles' edges. The rim is always at the same distance, and CELLS
// makes the tiles smaller.
func Draw(s Shape) geom.Lines {
	t := &tilings[formOf(s.Form)]
	offsets, size := s.offsets(t), 1/s.cells()
	seen := map[place]uint16{}
	drawn := map[[2]uint16]bool{}
	var out geom.Lines
	put := func(p point) uint16 {
		out.Vertices = append(out.Vertices, float32(p[0]*size), float32(p[1]*size), float32(p[2]*size))
		return uint16(len(out.Vertices)/3 - 1) //nolint:gosec // room is asked for below
	}
	raised := func(at place) point {
		p := t.corner(at, offsets)
		if t.dims == 2 && s.Roof != 0 {
			for i := range t.ways {
				p[2] += s.Roof * (float64(at[i]) - offsets[i] - 0.5)
			}
		}
		return p
	}
	for _, tile := range s.Tiles() {
		if len(out.Vertices)/3+8 > geom.MaxVertices {
			break
		}
		corners := 1 << t.dims
		var at [8]uint16
		var middle point
		if s.Apart > 0 {
			for c := range corners {
				middle = added(middle, scaled(raised(tile.corner(c)), 1/float64(corners)))
			}
		}
		for c := range corners {
			spot := tile.corner(c)
			if s.Apart > 0 {
				p := raised(spot)
				at[c] = put(added(scaled(p, 1-s.Apart), scaled(middle, s.Apart)))
				continue
			}
			n, ok := seen[spot]
			if !ok {
				n = put(raised(spot))
				seen[spot] = n
			}
			at[c] = n
		}
		for c := range corners {
			for k := range t.dims {
				if c>>k&1 != 0 {
					continue
				}
				edge := [2]uint16{at[c], at[c|1<<k]}
				if !drawn[edge] {
					drawn[edge] = true
					out.Indices = append(out.Indices, edge[0], edge[1])
				}
			}
		}
	}
	return out
}

// corner is the tile's corner c, whose bits say which of its edges to go along.
func (t Tile) corner(c int) place {
	at := t.At
	for k, e := range t.Edges {
		if c>>k&1 != 0 {
			at[e]++
		}
	}
	return at
}

// EquationLines are the Equation module's four lines.
func EquationLines(s Shape) [4][2]string {
	form := formOf(s.Form)
	t := &tilings[form]
	return [4][2]string{
		{"tiling", t.title},
		{"tiles", fmt.Sprintf("%s; %d of them here", t.tiles, len(s.Tiles()))},
		{"slice", fmt.Sprintf("%d dimensions through a grid of cubes in %d", t.dims, len(t.ways))},
		{"shift", fmt.Sprintf("the slice is moved %.3g edges across the grid", s.Shift)},
	}
}
