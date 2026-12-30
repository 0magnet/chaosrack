package attractor

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// How a grid's figures are fitted to their cells, for the page and a native
// rack alike. A view on its own is fitted by how far the figure reaches in any
// direction, whichever way it is turned, which leaves much of a cell empty: a
// cell is small, and wide where most figures are not. A grid is fitted to what
// is seen of its figures in the pose they have, all the way round an axis they
// turn about, so that nothing is cut off and the size stays the same as they
// turn.

// GridFill is how much of its cell the largest figure of a grid spans.
const GridFill = 0.95

// gridTurnSteps is how many places round a turn are looked at.
const gridTurnSteps = 36

// GridSpan measures the figures of a grid as they are seen.
type GridSpan struct {
	// Aspect is a cell's width over its height.
	Aspect float32
	// Depth is how much a point's nearness adds to the room it needs: 0 for a
	// view without perspective.
	Depth float32

	poses []mgl32.Mat3 // nil for a figure that turns every way
	span  float32
}

// NewGridSpan is a GridSpan for figures posed at angle, about X, Y and Z, and
// then by orient, turning about each axis that turning says.
func NewGridSpan(orient mgl32.Mat4, angle [3]float32, turning [3]bool, aspect, depth float32) *GridSpan {
	s := &GridSpan{Aspect: aspect, Depth: depth}
	axis, axes := 0, 0
	for a, on := range turning {
		if on {
			axis, axes = a, axes+1
		}
	}
	steps := gridTurnSteps
	switch axes {
	case 0:
		steps = 1
	case 1:
	default:
		return s
	}
	for k := range steps {
		at := angle
		if axes == 1 {
			at[axis] = 2 * math.Pi * float32(k) / gridTurnSteps
		}
		m := mgl32.Rotate3DX(at[0]).Mul3(mgl32.Rotate3DY(at[1])).Mul3(mgl32.Rotate3DZ(at[2]))
		s.poses = append(s.poses, orient.Mat3().Mul3(m))
	}
	return s
}

// Add takes in point x, y, z of a figure.
func (s *GridSpan) Add(x, y, z float32) {
	if s.poses == nil {
		far := float32(math.Sqrt(float64((x*x + y*y + z*z) * (1 + s.Depth*s.Depth))))
		s.span = max(s.span, far/min(s.Aspect, 1))
		return
	}
	// Compared by hand: on wasm the min and max of floats are calls, which took
	// two thirds of this loop.
	span, aspect, depth := s.span, s.Aspect, s.Depth
	for i := range s.poses {
		m := &s.poses[i]
		across := m[0]*x + m[3]*y + m[6]*z
		up := m[1]*x + m[4]*y + m[7]*z
		near := m[2]*x + m[5]*y + m[8]*z
		if across < 0 {
			across = -across
		}
		if up < 0 {
			up = -up
		}
		if across /= aspect; across > up {
			up = across
		}
		if room := depth*near + up; room > span || math.IsNaN(float64(room)) { // a NaN stays, as max has it
			span = room
		}
	}
	s.span = span
}

// Span is half the height a cell must show for all the points taken in, at the
// figures' middle.
func (s *GridSpan) Span() float32 { return s.span }

// OutlineSpan is the GridSpan of an outline, measured again only when the
// outline is another or is seen another way.
type OutlineSpan struct {
	points  [][3]float64
	orient  mgl32.Mat4
	angle   [3]float32
	turning [3]bool
	span    *GridSpan
}

// Of is NewGridSpan with every point of outline taken in. An outline that has
// changed is a new slice.
func (o *OutlineSpan) Of(outline [][3]float64, orient mgl32.Mat4, angle [3]float32, turning [3]bool, aspect, depth float32) *GridSpan {
	// An axis it turns about is looked at all the way round, wherever it is now.
	for a, on := range turning {
		if on {
			angle[a] = 0
		}
	}
	same := len(outline) == len(o.points) && (len(outline) == 0 || &outline[0] == &o.points[0])
	if s := o.span; s != nil && same && orient == o.orient && angle == o.angle && turning == o.turning && aspect == s.Aspect && depth == s.Depth {
		return s
	}
	s := NewGridSpan(orient, angle, turning, aspect, depth)
	for _, p := range outline {
		s.Add(float32(p[0]), float32(p[1]), float32(p[2]))
	}
	o.points, o.orient, o.angle, o.turning, o.span = outline, orient, angle, turning, s
	return s
}

// GridSpanKeep is how much of the span measured before is kept each time the
// figures are measured again, when it is the greater.
const GridSpanKeep = 0.999

// GridFits reports whether mode's cells are fitted to what is seen of the
// figures. A model that draws from sound or fills a plane keeps its own frame:
// what it shows now says little of what it will.
func GridFits(mode string) bool {
	if OnTube(mode) {
		return false
	}
	switch ModelOf(mode).Class {
	case ClassGeometry, ClassMap, ClassFlow3D, ClassFlow4D:
		return true
	}
	return false
}

// ReachFitted reports whether mode is framed by how far it can reach, being small or
// nothing in silence, and not by what it draws.
func ReachFitted(mode string) bool {
	return ModelOf(mode).SoundFigure != nil || mode == "quad" || mode == modelCoupledPair.Key || PictureClouded(mode)
}

// Outlined is a sound's figure that says how far round it goes, so that a view
// can fill with it as it is posed: one that is much wider than it is high.
// It gives the same slice until the outline changes, and then a new one.
type Outlined interface{ Outline() [][3]float64 }

// OutlineFill is how much of its view an Outlined figure spans.
const OutlineFill = 0.96
