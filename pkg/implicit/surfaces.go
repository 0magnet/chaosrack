package implicit

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// Half is half the side of the cube the two models are drawn in, in the
// rack's units, and the radius of the ball they are cut to.
const Half = 1.5

// The cuts: what bounds a surface that would run on forever. The first two
// leave the surface open at the edge, as a sheet. The other two close it, as
// the outside of a solid: a block of the labyrinth, or a ball of it.
const (
	CutCube = iota
	CutBall
	CutBlock
	CutSolidBall
	NumCuts
)

// CutNames are the cuts' names, in the order of the constants.
var CutNames = []string{"cube", "ball", "solid block", "solid ball"}

// solidFill is how much of the drawn cube a solid fills, so that its faces
// are inside the grid and are traced.
const solidFill = 0.97

// Shape is how a surface is drawn: the settings the two models share.
type Shape struct {
	Form int
	// Level is which level of the function is drawn, as a fraction of how far
	// it goes: 0 the surface itself, and ±1 where it has shrunk to nothing.
	Level float64
	Lines int // planes across each axis
	Cut   int
	Draft bool // drawn while a knob moves: a coarser grid where it is costly
}

// PeriodicShape is a triply periodic surface's settings.
type PeriodicShape struct {
	Shape
	// Morph is how far the function is blended into the next form's.
	Morph float64
	// Wall is half the thickness of the wall drawn about the surface, on
	// Level's scale. 0 is the bare surface.
	Wall float64
	// Cells is how many periods cross the cube.
	Cells float64
}

// draftPoints is how many grid points a drawing made while a knob moves may
// evaluate.
const draftPoints = 90_000

// draw traces field, whose surface at each level is told apart on the scale
// unit, on a grid of res cells or as fine as fits the vertices.
func (s Shape) draw(field func(x, y, z *coord) float64, unit, phase float64, res int) geom.Lines {
	const b = Half * solidFill
	// Distances, brought to the function's own scale so that the crossing of
	// the two is interpolated evenly.
	k := unit / Half
	solid := field
	t := tracer{r: Half, phase: phase, slices: s.Lines}
	switch s.Cut {
	case CutBall:
		t.ball = Half
	case CutBlock:
		solid = func(x, y, z *coord) float64 {
			return max(field(x, y, z), k*(max(math.Abs(x.at), math.Abs(y.at), math.Abs(z.at))-b))
		}
	case CutSolidBall:
		solid = func(x, y, z *coord) float64 {
			return max(field(x, y, z), k*(math.Sqrt(x.at*x.at+y.at*y.at+z.at*z.at)-b))
		}
	}
	t.field = solid
	if s.Draft {
		res = min(res, int(math.Sqrt(draftPoints/float64(3*max(s.Lines, 1)))))
	}
	for {
		t.res = res
		t.trace()
		if !t.full || res < 24 {
			if t.ball > 0 {
				t.compact()
			}
			return t.lines
		}
		res = res * 3 / 4
	}
}

// most is how far past its knob's travel a modulator may take a setting that
// costs work: a surface of more lines or periods than this is a solid blur.
const (
	mostLines = 60
	mostCells = 6
	mostSize  = 6
)

// zeroed is v, or 0 where it is only the remainder of a knob's arithmetic.
func zeroed(v float64) float64 {
	if math.Abs(v) < 1e-6 {
		return 0
	}
	return v
}

func (s Shape) settled() Shape {
	s.Level = zeroed(s.Level)
	s.Lines = max(1, min(mostLines, s.Lines))
	return s
}

func (s PeriodicShape) settled() PeriodicShape {
	s.Shape = s.Shape.settled()
	s.Morph = zeroed(max(0, min(1, s.Morph)))
	s.Wall = zeroed(max(0, s.Wall))
	s.Cells = max(0.1, min(mostCells, s.Cells))
	return s
}

func (s AlgebraicShape) settled() AlgebraicShape {
	s.Shape = s.Shape.settled()
	s.Size = max(0.1, min(mostSize, s.Size))
	return s
}

func formIndex(form, n int) int { return max(0, min(n-1, form)) }
