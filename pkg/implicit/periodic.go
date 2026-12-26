package implicit

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// The triply periodic minimal surfaces, each by the short trigonometric
// function whose zero level approximates it. The exact surfaces have no
// closed form in x, y and z; these are the approximations in general use.
//
// The functions are those of Table 6 in M. Bernhard, "The Josehedron"
// (arXiv:2604.07160), which agree with Wikipedia's articles Gyroid, Schwarz
// minimal surface and Lidinoid. The one difference is Schwarz D, which is
// Wikipedia's cos x cos y cos z − sin x sin y sin z.
//
// For Schwarz's H and CLP we found none published. Theirs are the shortest sums
// that have the surface's symmetry (R. Nesper and H. G. von Schnering, "Nodal
// surfaces of Fourier series", Z. Phys. B 83, 1991, is the method), with the
// weights that make the mean curvature least. They come nearer to a minimal
// surface than the others here do (TestThePeriodicSurfacesAreNearlyMinimal).

// PeriodicForms are the surfaces in FORM's order. MORPH blends each into the
// next (periodicNext).
const (
	Gyroid = iota
	SchwarzP
	SchwarzD
	Neovius
	SchoenIWP
	FischerKochS
	Lidinoid
	SchwarzH
	SchwarzCLP
	NumPeriodic
)

// PeriodicNames are the knob's names for them.
var PeriodicNames = []string{"gyroid", "schwarz-p", "schwarz-d", "neovius", "i-wp", "fischer-koch-s", "lidinoid", "schwarz-h", "schwarz-clp"}

// periodicNext is the form that MORPH blends form i into. The lidinoid's stays
// the gyroid, as it was in links from before there were forms after it.
func periodicNext(i int) int {
	if i == Lidinoid {
		return Gyroid
	}
	return (i + 1) % NumPeriodic
}

// periodicForm is one surface: its function, and the least and greatest value
// that takes, which are where its level runs out.
type periodicForm struct {
	at       func(x, y, z *coord) float64
	lo, hi   float64
	title    string
	equation string // as the Custom model's editor takes it
	repeats  string // its period, where that is not 2π along x, y and z
}

var periodicForms = [NumPeriodic]periodicForm{
	Gyroid: {
		at: func(x, y, z *coord) float64 { return x.sin*y.cos + y.sin*z.cos + z.sin*x.cos },
		lo: -1.5, hi: 1.5,
		title:    "the gyroid (Alan Schoen, 1970)",
		equation: "sin(x)*cos(y) + sin(y)*cos(z) + sin(z)*cos(x)",
	},
	SchwarzP: {
		at: func(x, y, z *coord) float64 { return x.cos + y.cos + z.cos },
		lo: -3, hi: 3,
		title:    "Schwarz P, primitive (H. A. Schwarz)",
		equation: "cos(x) + cos(y) + cos(z)",
	},
	SchwarzD: {
		at: func(x, y, z *coord) float64 { return x.cos*y.cos*z.cos - x.sin*y.sin*z.sin },
		lo: -1, hi: 1,
		title:    "Schwarz D, diamond (H. A. Schwarz)",
		equation: "cos(x)*cos(y)*cos(z) - sin(x)*sin(y)*sin(z)",
	},
	Neovius: {
		at: func(x, y, z *coord) float64 { return 3*(x.cos+y.cos+z.cos) + 4*x.cos*y.cos*z.cos },
		lo: -13, hi: 13,
		title:    "Neovius's surface (E. R. Neovius)",
		equation: "3*(cos(x) + cos(y) + cos(z)) + 4*cos(x)*cos(y)*cos(z)",
	},
	SchoenIWP: {
		at: func(x, y, z *coord) float64 {
			return 2*(x.cos*y.cos+y.cos*z.cos+z.cos*x.cos) - (cos2(x) + cos2(y) + cos2(z))
		},
		lo: -5, hi: 3,
		title:    "Schoen's I-WP (Alan Schoen)",
		equation: "2*(cos(x)*cos(y) + cos(y)*cos(z) + cos(z)*cos(x)) - (cos(2*x) + cos(2*y) + cos(2*z))",
	},
	FischerKochS: {
		at: func(x, y, z *coord) float64 {
			return cos2(x)*y.sin*z.cos + cos2(y)*z.sin*x.cos + cos2(z)*x.sin*y.cos
		},
		lo: -math.Sqrt2, hi: math.Sqrt2,
		title:    "Fischer-Koch S (Werner Fischer and Elke Koch)",
		equation: "cos(2*x)*sin(y)*cos(z) + cos(2*y)*sin(z)*cos(x) + cos(2*z)*sin(x)*cos(y)",
	},
	Lidinoid: {
		at: func(x, y, z *coord) float64 {
			cx, cy, cz := cos2(x), cos2(y), cos2(z)
			return x.sin*x.cos*y.cos*z.sin + y.sin*y.cos*z.cos*x.sin + z.sin*z.cos*x.cos*y.sin -
				0.5*(cx*cy+cy*cz+cz*cx) + 0.15
		},
		lo: -1.35, hi: 1.15,
		title:    "the lidinoid (Sven Lidin)",
		equation: "0.5*(sin(2*x)*cos(y)*sin(z) + sin(2*y)*cos(z)*sin(x) + sin(2*z)*cos(x)*sin(y)) - 0.5*(cos(2*x)*cos(2*y) + cos(2*y)*cos(2*z) + cos(2*z)*cos(2*x)) + 0.15",
	},
	// Levels of cos 2z = 0 hold a net of straight lines, equal triangles, and a
	// neck joins each triangle to the one above it, by turns up and down.
	SchwarzH: {
		at: func(x, y, z *coord) float64 {
			triangles := 2 * x.sin * (x.cos - y.cosRoot3)
			corners := cos2(x) + 2*x.cos*y.cosRoot3
			return cos2(z)*(1+0.25*corners) + 0.75*triangles
		},
		lo: -2.5725, hi: 2.5725,
		title:    "Schwarz H, hexagonal (H. A. Schwarz)",
		equation: "cos(2*z)*(1 + 0.25*(cos(2*x) + 2*cos(x)*cos(1.7320508*y))) + 1.5*sin(x)*(cos(x) - cos(1.7320508*y))",
		repeats:  "every 2π along x, 2π/√3 along y and π along z",
	},
	// Two sets of parallel planes that cross, y = nπ and z = nπ, with tunnels
	// where they would meet, on one side and the other by turns along x.
	SchwarzCLP: {
		at: func(x, y, z *coord) float64 { return y.sin*z.sin + 2./3*x.sin*y.cos*z.cos },
		lo: -1, hi: 1,
		title:    "Schwarz CLP, crossed layers of parallels (H. A. Schwarz)",
		equation: "sin(y)*sin(z) + 0.6666667*sin(x)*cos(y)*cos(z)",
	},
}

// cos2 is the cosine of twice the phase.
func cos2(c *coord) float64 { return 2*c.cos*c.cos - 1 }

// periodicRes is the grid's cells for each period and gives the smallest
// feature, the Lidinoid's necks, several cells.
const periodicRes = 28

// res is the grid s is drawn on, for as many periods as it has at the most.
func (s PeriodicShape) res() int {
	c := s.cellsAcross()
	return max(40, min(112, int(periodicRes*max(c[0], c[1], c[2]))))
}

// phases is what a coordinate is multiplied by for its phase, along x, y and z.
func (s PeriodicShape) phases() (p [3]float64) {
	for i, c := range s.cellsAcross() {
		p[i] = math.Pi * c / Half
	}
	return p
}

// field is s's function less no level, and its least and greatest value.
func (s PeriodicShape) field() (at func(x, y, z *coord) float64, lo, hi float64) {
	a := &periodicForms[formIndex(s.Form, NumPeriodic)]
	b := &periodicForms[periodicNext(formIndex(s.Form, NumPeriodic))]
	m := s.Morph
	// Both functions on one scale, so that a blend is halfway between the
	// shapes at one half.
	ka, kb := (1-m)*2/(a.hi-a.lo), m*2/(b.hi-b.lo)
	at = func(x, y, z *coord) float64 { return ka * a.at(x, y, z) }
	if m > 0 {
		at = func(x, y, z *coord) float64 { return ka*a.at(x, y, z) + kb*b.at(x, y, z) }
	}
	return at, ka*a.lo + kb*b.lo, ka*a.hi + kb*b.hi
}

// Periodic draws a triply periodic surface.
func Periodic(s PeriodicShape) geom.Lines {
	s = s.settled()
	at, lo, hi := s.field()
	level := s.Level
	if level < 0 {
		level *= -lo
	} else {
		level *= hi
	}
	field := func(x, y, z *coord) float64 { return at(x, y, z) - level }
	if s.Wall > 0 {
		field = func(x, y, z *coord) float64 { return math.Abs(at(x, y, z)-level) - s.Wall }
	}
	return s.draw(field, 1, s.phases(), s.res())
}
