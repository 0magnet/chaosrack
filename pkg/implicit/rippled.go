package implicit

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// RippleLevels is the level of each ring round the center, on Level's scale:
// at distance d from the center it is levels(d).
type RippleLevels func(distance float64) float64

// Rippled draws periodic surfaces whose level goes by the distance from the
// center, over and over. Only the level moves between two drawings, so it
// keeps the function's values and takes the level from them.
type Rippled struct {
	kept []*rippledGrid // the one drawn last at the end
}

// rippledKept is how many shapes' values are kept, a cell of the Grid each.
const rippledKept = 16

// rippledPoints is how many grid points a drawing made every frame may have.
const rippledPoints = 150_000

// ringsPerUnit is how many rings a level is worked out for to a unit's
// distance. The grid's own lines are at least five of them apart.
const ringsPerUnit = 256

// rippledRings reach past the cube's corners, √3 of Half away. A power of two,
// so that a ring's number is taken without a check.
const rippledRings = 1024

// rippledGrid is a surface's function on the grid's planes.
type rippledGrid struct {
	shape PeriodicShape
	res   int
	// field is the function less no level, and edge how far a point is past
	// the solid's side, for a cut that closes it.
	field, edge []float32
	ring        []uint16
	lo, hi      float64 // the function's least and greatest
	levels      [rippledRings]float64
	trace       tracer
}

// Lines is s drawn with the level of each ring from levels, in place of its
// own.
func (r *Rippled) Lines(s PeriodicShape, levels RippleLevels) geom.Lines {
	s = s.settled()
	g := r.gridOf(s)
	const apart = 8 // the rings worked out, and those between are on a line
	level := func(ring int) float64 {
		v := levels(float64(ring) / ringsPerUnit)
		if v < 0 {
			return v * -g.lo
		}
		return v * g.hi
	}
	for i, from := 0, level(0); i < rippledRings; i += apart {
		to := level(i + apart)
		for k := range apart {
			g.levels[i+k] = from + (to-from)*float64(k)/apart
		}
		from = to
	}
	for {
		g.draw()
		if !g.trace.full || g.res < 24 {
			break
		}
		g.made(s, g.res*3/4)
	}
	if g.trace.ball > 0 {
		g.trace.compact()
	}
	return g.trace.lines
}

// gridOf is the values kept for s, whatever its level, or made anew.
func (r *Rippled) gridOf(s PeriodicShape) *rippledGrid {
	s.Level, s.Draft = 0, false
	at := slices.IndexFunc(r.kept, func(g *rippledGrid) bool { return g.shape == s })
	var g *rippledGrid
	switch {
	case at >= 0:
		g = r.kept[at]
	case len(r.kept) < rippledKept:
		at, g = len(r.kept), &rippledGrid{}
		r.kept = append(r.kept, g)
	default:
		at, g = 0, r.kept[0]
	}
	r.kept = append(slices.Delete(r.kept, at, at+1), g)
	if g.shape != s || g.res == 0 {
		g.made(s, min(s.res(), int(math.Sqrt(rippledPoints/float64(3*s.Lines)))))
	}
	return g
}

// made fills g with s's function on a grid of res cells.
func (g *rippledGrid) made(s PeriodicShape, res int) {
	g.shape, g.res = s, res
	field, lo, hi := s.field()
	g.lo, g.hi = lo, hi
	t := &g.trace
	*t = tracer{r: Half, phase: s.phases(), slices: s.Lines, res: res, grid: t.grid, across: t.across, up: t.up, along: t.along}
	if s.Cut == CutBall {
		t.ball = Half
	}
	n := 3 * s.Lines * (res + 1) * (res + 1)
	g.field, g.ring = slices.Grow(g.field[:0], n), slices.Grow(g.ring[:0], n)
	g.edge = g.edge[:0]
	side := s.side()
	t.field = func(x, y, z *coord) float64 {
		g.field = append(g.field, float32(field(x, y, z)))
		g.ring = append(g.ring, uint16(math.Sqrt(x.at*x.at+y.at*y.at+z.at*z.at)*ringsPerUnit+0.5)) //nolint:gosec // under len(levels)
		if side != nil {
			g.edge = append(g.edge, float32(side(x, y, z)))
		}
		return 0
	}
	t.eachPlane(func(int, float64) bool { return true })
	t.field = nil
}

// draw traces the surface at g.levels into g.trace.lines.
func (g *rippledGrid) draw() {
	t := &g.trace
	t.lines.Vertices, t.lines.Indices, t.full = t.lines.Vertices[:0], t.lines.Indices[:0], false
	n := (g.res + 1) * (g.res + 1)
	wall := g.shape.Wall
	for plane := range 3 * g.shape.Lines {
		field, ring := g.field[plane*n:(plane+1)*n], g.ring[plane*n:(plane+1)*n]
		grid := t.grid[:len(field)]
		ring = ring[:len(field)]
		if wall > 0 {
			for i, v := range field {
				grid[i] = math.Abs(float64(v)-g.levels[ring[i]%rippledRings]) - wall
			}
		} else {
			for i, v := range field {
				grid[i] = float64(v) - g.levels[ring[i]%rippledRings]
			}
		}
		if len(g.edge) > 0 {
			for i, e := range g.edge[plane*n : (plane+1)*n] {
				grid[i] = max(grid[i], float64(e))
			}
		}
		t.squares(plane/g.shape.Lines, t.planeAt(plane%g.shape.Lines))
		if t.full {
			return
		}
	}
}
