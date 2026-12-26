// Package knottube draws knots, each as a tube about a closed curve.
//
// The curves are MathWorld's (Torus Knot) and Wikipedia's (Figure-eight knot,
// Lissajous knot).
package knottube

import (
	"fmt"
	"math"

	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/sheet"
)

// Which knot is drawn, the FORM knob's values.
const (
	Torus = iota
	FigureEight
	ThreeTwist
	Stevedore
	Square
	NumForms
)

// FormNames name them, as the FORM dial's values.
var FormNames = []string{"torus", "figure-eight", "three-twist", "stevedore", "square"}

// WindMax is the most times a torus knot goes round either way.
const WindMax = 12

// Shape is a knot and what the knobs make of it.
type Shape struct {
	Form int
	// Around is how many times a torus knot goes round the hole and Through how
	// many times it goes through it.
	Around, Through int
	// Depth is how far the strands pass one behind another.
	Depth float64
	// Thick is the tube's radius, 0 for the bare curve.
	Thick float64
	Lines int
	Draft bool
}

// lissajous is the curve (cos(3t+a), cos(bt+c), cos(dt)).
func lissajous(t, x, y, z, a, b, depth float64) sheet.Point {
	return sheet.Point{0.8 * math.Cos(x*t+a), 0.8 * math.Cos(y*t+b), depth * math.Cos(z*t)}
}

// knot is a form: its curve over t from 0 to 2π, seen best along z.
type knot struct {
	at              func(t, depth float64) sheet.Point
	title, equation string
}

var knots = [NumForms]knot{
	FigureEight: {
		at: func(t, depth float64) sheet.Point {
			sin, cos := math.Sincos(3 * t)
			out := 0.36 * (2 + math.Cos(2*t))
			return sheet.Point{out * cos, out * sin, 0.8 * depth * math.Sin(4*t)}
		},
		title:    "the figure eight knot, 4₁, the simplest after the trefoil. It is its own mirror image",
		equation: "(2 + cos 2t) cos 3t, (2 + cos 2t) sin 3t, sin 4t",
	},
	ThreeTwist: {
		at:       func(t, depth float64) sheet.Point { return lissajous(t, 3, 2, 7, 0.7, 0.2, depth) },
		title:    "the three-twist knot, 5₂: a loop twisted three half turns, with its end hooked through",
		equation: "cos(3t + 0.7), cos(2t + 0.2), cos 7t",
	},
	Stevedore: {
		at:       func(t, depth float64) sheet.Point { return lissajous(t, 3, 2, 5, 1.5, 0.2, depth) },
		title:    "the stevedore knot, 6₁, a stopper at the end of a rope",
		equation: "cos(3t + 1.5), cos(2t + 0.2), cos 5t",
	},
	Square: {
		at:       func(t, depth float64) sheet.Point { return lissajous(t, 3, 5, 7, 0.7, 1, depth) },
		title:    "the square or reef knot: a trefoil and its mirror image on one string",
		equation: "cos(3t + 0.7), cos(5t + 1), cos 7t",
	},
}

func formOf(form int) int { return min(max(form, 0), NumForms-1) }

func winding(n int) int { return min(max(n, 1), WindMax) }

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Strands is how many separate loops there are: a torus knot whose two numbers
// share a factor is that many, linked.
func (s Shape) Strands() int {
	if formOf(s.Form) != Torus {
		return 1
	}
	return gcd(winding(s.Around), winding(s.Through))
}

// At is where strand's curve is at t, from 0 to 2π.
func (s Shape) At(strand int, t float64) sheet.Point {
	form := formOf(s.Form)
	if form != Torus {
		return knots[form].at(t, s.Depth)
	}
	n := s.Strands()
	around, through := float64(winding(s.Around)/n), float64(winding(s.Through)/n)
	sin, cos := math.Sincos(around * t)
	over, out := math.Sincos(through*t + 2*math.Pi*float64(strand)/float64(n))
	const middle = 0.7
	return sheet.Point{(middle + s.Depth*out) * cos, (middle + s.Depth*out) * sin, s.Depth * over}
}

func dot(a, b sheet.Point) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func cross(a, b sheet.Point) sheet.Point {
	return sheet.Point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// along is a + k b.
func along(a sheet.Point, k float64, b sheet.Point) sheet.Point {
	return sheet.Point{a[0] + k*b[0], a[1] + k*b[1], a[2] + k*b[2]}
}

func unit(a sheet.Point) sheet.Point {
	return along(sheet.Point{}, 1/math.Max(math.Sqrt(dot(a, a)), 1e-12), a)
}

// tube are the points round a strand, sides to a ring, on a frame that turns as
// little as it can and is turned evenly to close.
func (s Shape) tube(strand, rings, sides int) []sheet.Point {
	at := func(i int) sheet.Point { return s.At(strand, 2*math.Pi*float64(i%rings)/float64(rings)) }
	ways, sidesOf := make([]sheet.Point, rings+1), make([]sheet.Point, rings+1)
	for i := range ways {
		ways[i] = unit(along(at(i+1), -1, at(i+rings-1)))
	}
	side := cross(ways[0], sheet.Point{0.36, 0.48, 0.8})
	for i, way := range ways {
		side = unit(along(side, -dot(side, way), way))
		sidesOf[i] = side
	}
	first, last := sidesOf[0], sidesOf[rings]
	off := math.Atan2(dot(cross(last, first), ways[0]), dot(last, first))
	out := make([]sheet.Point, 0, (rings+1)*(sides+1))
	for i := range rings + 1 {
		mid, a := at(i), sidesOf[i]
		b := cross(ways[i], a)
		for j := range sides + 1 {
			sin, cos := math.Sincos(2*math.Pi*float64(j%sides)/float64(sides) + off*float64(i)/float64(rings))
			out = append(out, along(along(mid, s.Thick*cos, a), s.Thick*sin, b))
		}
	}
	return out
}

// Draw is the knot's lines.
func Draw(s Shape) geom.Lines {
	strands := s.Strands()
	rings, sides := max(s.Lines, 3)*8/strands, max(s.Lines/2, 3)
	if s.Draft {
		rings, sides = rings/2, max(sides*2/3, 3)
	}
	if formOf(s.Form) == Torus {
		// A long one winds more, and is as smooth.
		rings = rings * max(winding(s.Around), winding(s.Through), 3) / 3
	}
	rings = min(max(rings, 24), (geom.MaxVertices-1)/strands/(sides+1)-1)
	var out geom.Lines
	for strand := range strands {
		if s.Thick <= 0 {
			curve(&out, func(t float64) sheet.Point { return s.At(strand, t) }, 2*rings)
			continue
		}
		sheet.Sheet{Along: rings, Across: sides, Fine: 1, ClosedU: true, ClosedV: true}.DrawPoints(&out, s.tube(strand, rings, sides))
	}
	return out
}

// curve adds the closed curve at, of so many steps, to out.
func curve(out *geom.Lines, at func(t float64) sheet.Point, steps int) {
	first := len(out.Vertices) / 3
	for i := range steps {
		p := at(2 * math.Pi * float64(i) / float64(steps))
		out.Vertices = append(out.Vertices, float32(p[0]), float32(p[1]), float32(p[2]))
		out.Indices = append(out.Indices, uint16(first+i), uint16(first+(i+1)%steps)) //nolint:gosec // rings are bounded
	}
}

// EquationLines are the Equation module's four lines.
func EquationLines(s Shape) [4][2]string {
	form := formOf(s.Form)
	title, equation, loops := knots[form].title, knots[form].equation, "one loop, which cannot be pulled out flat"
	if form == Torus {
		p, q := winding(s.Around), winding(s.Through)
		title = fmt.Sprintf("the torus knot (%d, %d): %d times round the hole and %d times through it", p, q, p, q)
		equation = "(R + r cos qt) cos pt, (R + r cos qt) sin pt, r sin qt"
		switch n := s.Strands(); {
		case n > 1:
			loops = fmt.Sprintf("%d loops, linked, as %d and %d have the factor %d in common", n, p, q, n)
		case min(p, q) == 1:
			loops = "one loop, and no knot: it goes only once one of the two ways"
		}
	}
	return [4][2]string{{"knot", title}, {"x, y, z", equation}, {"loops", loops}, {"tube", fmt.Sprintf("radius %.3g", s.Thick)}}
}

// Skin is the tube with a picture on it, wrapped once round it and as often along
// it as leaves its shape right. A bare curve has none.
func Skin(s Shape) geom.Skin {
	var out geom.Skin
	if s.Thick <= 0 {
		return out
	}
	const sides = 24
	strands := s.Strands()
	rings := min(80*max(winding(s.Around), winding(s.Through), 3), (geom.MaxVertices-1)/(sides+1)-1) / strands
	tube := sheet.Sheet{Along: rings, Across: sides}
	for strand := range strands {
		points := s.tube(strand, rings, sides)
		place := tube.Wrapped(points)
		// Upright from outside: the sides go round the other way.
		tube.Skin(&out, points, func(u, v float64) (float64, float64) { return place(u, 1-v) })
	}
	return out
}
