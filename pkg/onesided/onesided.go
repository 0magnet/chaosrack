// Package onesided draws surfaces with one side: walk far enough along one and
// you stand where you set out, on the back of it.
//
// The equations are MathWorld's and Wikipedia's (Möbius Strip, Klein Bottle,
// Roman Surface, Boy Surface). The last two are A. Apéry's, by which Steiner's
// Roman surface is changed into Boy's.
package onesided

import (
	"fmt"
	"math"

	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/sheet"
)

// Which surface is drawn, the FORM knob's values.
const (
	Mobius = iota
	KleinEight
	KleinBottle
	Roman
	Boy
	NumForms
)

// FormNames name them, as the FORM dial's values.
var FormNames = []string{"mobius", "klein-eight", "klein-bottle", "roman", "boy"}

// TwistsMax is the most half turns the strip can have.
const TwistsMax = 9

// Shape is a surface and what the knobs make of it.
type Shape struct {
	Form int
	// Morph is how far the surface is on its way to the next form.
	Morph float64
	// Twists are the half turns in the Möbius strip and the figure eight.
	Twists int
	// Part is how much of the surface is there, 1 for all of it.
	Part  float64
	Lines int
	Draft bool
}

// surface is a form: where u and v are, both from 0 to 1. u goes along the
// surface and v across it. A surface that is closed across is so for every u.
type surface struct {
	at              func(u, v float64, twists int) sheet.Point
	closedAcross    bool
	title, equation string
}

var surfaces = [NumForms]surface{
	Mobius: {
		at: func(u, v float64, twists int) sheet.Point {
			sin, cos := math.Sincos(math.Pi * float64(twists) * u)
			out := 0.4 * (2*v - 1)
			return ring(u, 0.85+out*cos, out*sin)
		},
		title:    "the Möbius strip (A. F. Möbius and J. B. Listing, 1858), a band closed after a half turn",
		equation: "x, z = (1 + w cos(nu/2)) (cos u, sin u), y = w sin(nu/2)",
	},
	KleinEight: {
		at: func(u, v float64, twists int) sheet.Point {
			sin, cos := math.Sincos(math.Pi * float64(twists) * u)
			a, b := math.Sin(2*math.Pi*v), math.Sin(4*math.Pi*v)
			return ring(u, 0.8+0.42*(a*cos-b*sin), 0.42*(a*sin+b*cos))
		},
		closedAcross: true,
		title:        "Klein's bottle as a figure eight, swept round and turned over as it goes",
		equation:     "x, z = (r + cos(nu/2) sin v - sin(nu/2) sin 2v) (cos u, sin u), y = sin(nu/2) sin v + cos(nu/2) sin 2v",
	},
	KleinBottle: {
		at:           bottle,
		closedAcross: true,
		title:        "Klein's bottle (F. Klein, 1882), a tube whose neck goes in through its own wall and opens out at the bottom",
		equation:     "R. Israel's, a sum of powers of cos u and sin u with cos v and sin v",
	},
	Roman: {
		at:           func(u, v float64, _ int) sheet.Point { return apery(u, v, 0) },
		closedAcross: true,
		title:        "Steiner's Roman surface (J. Steiner, Rome, 1844), a disk closed on itself, with six pinch points",
		equation:     "x, z = (√2 cos² v (cos 2u, sin 2u) + sin 2v (cos u, -sin u)) / 2, y = 3 cos² v / 2",
	},
	Boy: {
		at:           func(u, v float64, _ int) sheet.Point { return apery(u, v, 1) },
		closedAcross: true,
		title:        "Boy's surface (W. Boy, 1901), a disk closed on itself with no pinch in it at all",
		equation:     "the Roman surface's, over 2 - √2 sin 3u sin 2v in place of 2",
	},
}

// ring is a point of a cross section, out from the axis and up along it, that is
// swept once round it.
func ring(u, out, up float64) sheet.Point {
	sin, cos := math.Sincos(2 * math.Pi * u)
	return sheet.Point{out * cos, up, out * sin}
}

func bottle(u, v float64, _ int) sheet.Point {
	su, cu := math.Sincos(math.Pi * u)
	sv, cv := math.Sincos(2 * math.Pi * v)
	c2 := cu * cu
	c3, c4, c5 := c2*cu, c2*c2, c2*c2*cu
	c6, c7 := c3*c3, c3*c4
	x := -2. / 15 * cu * (3*cv - 30*su + 90*c4*su - 60*c6*su + 5*cu*cv*su)
	y := -1. / 15 * su * (3*cv - 3*c2*cv - 48*c4*cv + 48*c6*cv - 60*su + 5*cu*cv*su - 5*c3*cv*su - 80*c5*cv*su + 80*c7*cv*su)
	z := 2. / 15 * (3 + 5*cu*su) * sv
	const size = 0.5
	return sheet.Point{size * x, size * (y - 2.1), size * z}
}

// apery is the Roman surface at boy 0 and Boy's at 1.
func apery(u, v, boy float64) sheet.Point {
	u, v = math.Pi*(u-0.5), math.Pi*v
	s2v, c2v := math.Sincos(2 * v)
	s, c := math.Sincos(u)
	s2, c2 := math.Sincos(2 * u)
	cc := (1 + c2v) / 2
	under := 2 - boy*math.Sqrt2*math.Sin(3*u)*s2v
	x := (math.Sqrt2*cc*c2 + c*s2v) / under
	y := (math.Sqrt2*cc*s2 - s*s2v) / under
	// Boy's is twice as large by these equations.
	size, middle := 0.9-0.45*boy, 0.75+0.75*boy
	return sheet.Point{size * x, size * (3*cc/under - middle), size * y}
}

func formOf(form int) int { return min(max(form, 0), NumForms-1) }

// At is where u and v are on the surface, morphed. Between the Roman surface and
// Boy's it is a surface like them, and between any others a blend of the two.
func (s Shape) At(u, v float64) sheet.Point {
	form := formOf(s.Form)
	if form == Roman {
		return apery(u, v, s.Morph)
	}
	p := surfaces[form].at(u, v, s.Twists)
	if s.Morph > 0 {
		q := surfaces[(form+1)%NumForms].at(u, v, s.Twists)
		for k := range p {
			p[k] += s.Morph * (q[k] - p[k])
		}
	}
	return p
}

// sheet is the surface with its lines.
func (s Shape) sheet() sheet.Sheet {
	form := formOf(s.Form)
	along, across, fine := max(s.Lines, 3)*2, max(s.Lines, 3), 2
	if form == Mobius && s.Morph == 0 {
		across = max(s.Lines/3, 2)
	}
	if s.Draft {
		fine = 1
	}
	part := min(max(s.Part, 0), 1)
	return sheet.Sheet{
		At:    func(u, v float64) sheet.Point { return s.At(u*part, v) },
		Along: along, Across: across, Fine: fine,
		// Where a one-sided surface closes along u its last line is its first one,
		// turned over.
		ClosedU: part == 1 && (s.Morph == 0 || form == Roman),
		ClosedV: surfaces[form].closedAcross && (s.Morph == 0 || surfaces[(form+1)%NumForms].closedAcross),
	}
}

// Draw is the surface's lines.
func Draw(s Shape) geom.Lines {
	var out geom.Lines
	s.sheet().Draw(&out)
	return out
}

// Skin is the surface with a picture on it, as often along it as leaves its
// shape right.
func Skin(s Shape) geom.Skin {
	var out geom.Skin
	s.sheet().SkinWrapped(&out)
	return out
}

// Sides is how many sides the surface has.
func Sides(form, twists int) int {
	if form := formOf(form); (form == Mobius || form == KleinEight) && twists%2 == 0 {
		return 2
	}
	return 1
}

// EquationLines are the Equation module's four lines.
func EquationLines(s Shape) [4][2]string {
	form := formOf(s.Form)
	is := surfaces[form]
	sides := "one: the way along it leads to its own back"
	if Sides(form, s.Twists) == 2 {
		sides = "two, as its half turns are even in number"
	}
	from := "all of itself"
	if s.Morph > 0 {
		from = fmt.Sprintf("%.0f%% of the way to %s", 100*s.Morph, FormNames[(form+1)%NumForms])
	}
	return [4][2]string{{"form", is.title}, {"x, y, z", is.equation}, {"sides", sides}, {"morph", from}}
}
