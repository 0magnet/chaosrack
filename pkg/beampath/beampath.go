// Package beampath makes a figure as the path of one oscilloscope beam: where
// the beam goes, in order, and how bright it is there, as the X, Y and Z inputs
// of a scope would have it. The beam is blanked where it goes to the start of
// another line, and never lifted.
package beampath

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/segfont"
)

// Point is a place in the model's own units.
type Point = [3]float64

// Path is where a beam goes.
type Path struct {
	// Vertices are the places in order, x, y, z and the place along the
	// colors, 0 to 1. Each is joined to the next.
	Vertices []float32
	// Lights are how bright the beam is at each, 1 as a trace is.
	Lights []float32

	at Point
}

// Reset empties the path, keeping its room.
func (p *Path) Reset() { p.Vertices, p.Lights = p.Vertices[:0], p.Lights[:0] }

// Len is how many vertices there are.
func (p *Path) Len() int { return len(p.Lights) }

func (p *Path) add(to Point, age, light float64) {
	p.Vertices = append(p.Vertices, float32(to[0]), float32(to[1]), float32(to[2]), float32(age))
	p.Lights = append(p.Lights, float32(light))
	p.at = to
}

// Begin has the beam at a, blanked on the way there unless it is there
// already.
func (p *Path) Begin(a Point, age, light float64) {
	if n := len(p.Lights); n > 0 {
		if far(p.at, a) < 1e-9 {
			p.add(a, age, light)
			return
		}
		p.add(p.at, float64(p.Vertices[4*n-1]), 0)
		p.add(a, age, 0)
	}
	p.add(a, age, light)
}

// To draws from where the beam is to b, the light and the colors turning into
// the new ones on the way.
func (p *Path) To(b Point, age, light float64) { p.add(b, age, light) }

// Line draws from a to b in one light.
func (p *Path) Line(a, b Point, age, light float64) {
	p.Begin(a, age, light)
	p.add(b, age, light)
}

// restWays are the ways the beam's spot is wide, so that it is round from
// every side.
var restWays = []Point{
	{1}, {0, 1}, {0, 0, 1},
	{diagonal, diagonal, diagonal}, {diagonal, -diagonal, diagonal}, {-diagonal, diagonal, diagonal}, {diagonal, diagonal, -diagonal},
}

// diagonal is each part of a direction 1 long that has three alike.
const diagonal = 0.57735

// restBloom is a spot against the radius asked for: any wider and the ways
// through it are seen apart.
const restBloom = 0.68

// Rest has the beam rest at a, where its spot blooms to radius r.
func (p *Path) Rest(a Point, r, age, light float64) {
	r *= restBloom
	p.Begin(a, age, light)
	for _, w := range restWays {
		p.add(Point{a[0] + r*w[0], a[1] + r*w[1], a[2] + r*w[2]}, age, light)
		p.add(Point{a[0] - r*w[0], a[1] - r*w[1], a[2] - r*w[2]}, age, light)
	}
	p.add(a, age, light)
}

// The font's cell (segfont.Segments): 2 wide, 3 high, and a gap between.
const (
	glyphWide = 2.0
	glyphHigh = 3.0
	glyphStep = 2.8
)

// Text writes s in the scope's stroke letters, high tall, its middle at mid,
// along the directions across and up, each 1 long.
func (p *Path) Text(s string, mid, across, up Point, high, age, light float64) {
	k := high / glyphHigh
	letters := []rune(s)
	left := -(float64(len(letters)-1)*glyphStep + glyphWide) / 2
	at := func(x, y float64) (out Point) {
		for i := range out {
			out[i] = mid[i] + k*(x*across[i]+(y-glyphHigh/2)*up[i])
		}
		return out
	}
	for i, r := range letters {
		strokes, own := marks[r]
		if !own {
			strokes, _ = segfont.Segments(r)
		}
		x := left + float64(i)*glyphStep
		for _, e := range strokes {
			// There and back, a hair aside, for a line one can read.
			dx, dy := e[2]-e[0], e[3]-e[1]
			aside := textBold / math.Max(math.Hypot(dx, dy), 1e-9)
			nx, ny := -dy*aside, dx*aside
			p.Begin(at(x+e[0]-nx, e[1]-ny), age, light)
			p.To(at(x+e[2]-nx, e[3]-ny), age, light)
			p.To(at(x+e[2]+nx, e[3]+ny), age, light)
			p.To(at(x+e[0]+nx, e[1]+ny), age, light)
		}
	}
}

func far(a, b Point) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

// textBold is how far aside of a stroke's middle the beam goes along it, in the
// font's cell.
const textBold = 0.045

// marks are the characters the segment font has none of, in its cell, and its
// 0 and 1 without the slash and the flag, which look like an 8 and a 7 when
// they are small.
var marks = map[rune][][4]float64{
	'0': {{0, 0.5, 0, 2.5}, {0, 2.5, 0.5, 3}, {0.5, 3, 1.5, 3}, {1.5, 3, 2, 2.5}, {2, 2.5, 2, 0.5}, {2, 0.5, 1.5, 0}, {1.5, 0, 0.5, 0}, {0.5, 0, 0, 0.5}},
	'1': {{0.4, 2.4, 1, 3}, {1, 3, 1, 0}, {0.4, 0, 1.6, 0}},
	'√': {{0, 1.3, 0.4, 1.6}, {0.4, 1.6, 0.9, 0}, {0.9, 0, 1.5, 3}, {1.5, 3, 2.5, 3}},
	'.': {{0.8, 0, 1.2, 0}, {1.2, 0, 1.2, 0.3}, {1.2, 0.3, 0.8, 0.3}, {0.8, 0.3, 0.8, 0}},
	'#': {{0.5, 0.4, 0.8, 2.6}, {1.2, 0.4, 1.5, 2.6}, {0.1, 1, 1.8, 1}, {0.2, 2, 1.9, 2}},
}

// Put is the path of a whole figure at once, vertices as Vertices and lights as
// Lights have them, of which it keeps copies.
func (p *Path) Put(vertices, lights []float32) {
	p.Vertices, p.Lights = append(p.Vertices[:0], vertices...), append(p.Lights[:0], lights...)
	if n := len(vertices); n >= 4 {
		p.at = Point{float64(vertices[n-4]), float64(vertices[n-3]), float64(vertices[n-2])}
	}
}

// DimFar dims the lights of the places away from the eye, down to least of them for
// one radius behind the middle, so that a figure one sees through shows its front.
func (p *Path) DimFar(view View, radius, least float64) {
	toward := view.Toward
	if toward == (Point{}) {
		toward = ViewFront.Toward
	}
	var front [3]float32
	for i, v := range toward {
		front[i] = float32(v * (1 - least) / (2 * radius))
	}
	middle := float32((1 + least) / 2)
	for i := range p.Lights {
		v := p.Vertices[4*i : 4*i+3 : 4*i+3]
		p.Lights[i] *= max(middle+v[0]*front[0]+v[1]*front[1]+v[2]*front[2], 0)
	}
}
