package implicit

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// The algebraic surfaces: a polynomial in x, y and z set to zero. Each is in
// MathWorld under its name, whose equation is the one here with w = 1.

// AlgebraicForms are the surfaces in FORM's order.
const (
	Tanglecube = iota
	ClebschCubic
	CayleyCubic
	KummerQuartic
	BarthSextic
	NumAlgebraic
)

// AlgebraicNames are the knob's names for them.
var AlgebraicNames = []string{"tanglecube", "clebsch", "cayley", "kummer", "barth"}

// algebraicForm is one surface: its polynomial, the half width of the part of
// it that is drawn, and what LEVEL 1 adds to it.
type algebraicForm struct {
	at            Field
	extent, level float64
	title, holds  string
	equation      string // as the Custom model's editor takes it
}

// kummerMu2 is the Kummer family's μ², between the values 1 and 3 where it
// degenerates, and kummerLambda the λ that gives it its sixteen nodes.
const (
	kummerMu2    = 1.3
	kummerLambda = (3*kummerMu2 - 1) / (3 - kummerMu2)
)

var algebraicForms = [NumAlgebraic]algebraicForm{
	// https://mathworld.wolfram.com/Tanglecube.html
	Tanglecube: {
		at: func(x, y, z float64) float64 {
			x, y, z = x*x, y*y, z*z
			return x*(x-5) + y*(y-5) + z*(z-5) + 11.8
		},
		extent: 3.3, level: 6,
		title:    "the tanglecube, one of Goursat's quartics",
		holds:    "closed: a cube of eight lobes, with a tunnel through each face",
		equation: "x^4 - 5*x^2 + y^4 - 5*y^2 + z^4 - 5*z^2 + 11.8",
	},
	// https://mathworld.wolfram.com/ClebschDiagonalCubic.html
	ClebschCubic: {
		at: func(x, y, z float64) float64 {
			return 81*(x*x*x+y*y*y+z*z*z) - 189*(x*x*(y+z)+y*y*(x+z)+z*z*(x+y)) + 54*x*y*z +
				126*(x*y+y*z+z*x) - 9*(x*x+y*y+z*z) - 9*(x+y+z) + 1
		},
		extent: 1.3, level: 40,
		title:    "Clebsch's diagonal cubic",
		holds:    "27 straight lines, all real, meeting three at a time in 10 points",
		equation: "81*(x^3+y^3+z^3) - 189*(x^2*(y+z)+y^2*(x+z)+z^2*(x+y)) + 54*x*y*z + 126*(x*y+y*z+z*x) - 9*(x^2+y^2+z^2) - 9*(x+y+z) + 1",
	},
	// https://mathworld.wolfram.com/CayleyCubic.html, equation 7
	CayleyCubic: {
		at: func(x, y, z float64) float64 {
			return x*x*(1-z) + y*y*(1+z) + z*z - 1
		},
		extent: 2.8, level: 1,
		title:    "Cayley's cubic",
		holds:    "4 nodes, the most a cubic can have, on a tetrahedron's corners",
		equation: "x^2 + y^2 - x^2*z + y^2*z + z^2 - 1",
	},
	// https://mathworld.wolfram.com/KummerSurface.html
	KummerQuartic: {
		at: func(x, y, z float64) float64 {
			s := x*x + y*y + z*z - kummerMu2
			return s*s - kummerLambda*((1-z)*(1-z)-2*x*x)*((1+z)*(1+z)-2*y*y)
		},
		extent: 2.6, level: 0.5,
		title:    "a Kummer quartic, μ² = 1.3",
		holds:    "16 nodes, the most a quartic can have",
		equation: "(x^2+y^2+z^2-1.3)^2 - 1.7058823529*((1-z)^2-2*x^2)*((1+z)^2-2*y^2)",
	},
	// https://mathworld.wolfram.com/BarthSextic.html, the sign turned so that
	// its pieces are the negative side.
	BarthSextic: {
		at: func(x, y, z float64) float64 {
			const p2 = math.Phi * math.Phi
			x, y, z = x*x, y*y, z*z
			s := x + y + z - 1
			return (1+2*math.Phi)*s*s - 4*(p2*x-y)*(p2*y-z)*(p2*z-x)
		},
		extent: 1.6, level: 1,
		title:    "Barth's sextic",
		holds:    "65 nodes, the most a sextic can have: 50 here and 15 at infinity",
		equation: "4.236068*(x^2+y^2+z^2-1)^2 - 4*(2.618034*x^2-y^2)*(2.618034*y^2-z^2)*(2.618034*z^2-x^2)",
	},
}

// AlgebraicShape is an algebraic surface's settings.
type AlgebraicShape struct {
	Shape
	// Size is how much of the surface is in the frame, 1 its usual view.
	Size float64
}

// algebraicRes is the grid's cells across the drawing.
const algebraicRes = 72

// Algebraic draws an algebraic surface.
func Algebraic(s AlgebraicShape) geom.Lines {
	s = s.settled()
	f := &algebraicForms[formIndex(s.Form, NumAlgebraic)]
	k := f.extent * s.Size / Half
	return s.draw(func(x, y, z *coord) float64 {
		return f.at(k*x.at, k*y.at, k*z.at) - s.Level*f.level
	}, f.level, [3]float64{}, algebraicRes)
}
