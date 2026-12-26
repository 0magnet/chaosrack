// Package soapfilm draws minimal surfaces that do not repeat, such as a soap film
// takes, each with the whole family of surfaces it bends through without being
// stretched.
//
// A minimal surface is the real part of three functions of one complex number
// whose derivatives' squares add up to nothing (K. Weierstrass, 1866). Turned by a
// phase before the real part is taken, they are another minimal surface with the
// same lengths and angles in it. The functions are those of MathWorld's articles
// Catenoid, Helicoid, Enneper's Minimal Surface, Scherk's Minimal Surfaces and
// Costa Minimal Surface, the last as A. Gray wrote it.
package soapfilm

import (
	"fmt"
	"math"
	"math/cmplx"
	"sync"

	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/sheet"
)

// Which film is drawn, the FORM knob's values.
const (
	Catenoid = iota
	Enneper
	Scherk
	Costa
	NumForms
)

// FormNames name them, as the FORM dial's values.
var FormNames = []string{"catenoid", "enneper", "scherk", "costa"}

// Shape is a film and what the knobs make of it.
type Shape struct {
	Form int
	// Bend is how far through its family the film is bent: 0 is the one it is
	// named for and 1 the one a quarter of a turn on.
	Bend float64
	// Size is how much of the film there is, 1 as it is usually shown.
	Size  float64
	Lines int
	Draft bool
}

// piece is a part of a film cut so that its functions have one value everywhere:
// where in the complex plane u and v from 0 to 1 are, and the functions there.
type piece struct {
	place func(u, v, size float64) complex128
	at    func(w complex128) [3]complex128
	// hinge is where the piece stays joined to the others while it bends.
	hinge complex128
}

type film struct {
	pieces []piece
	// scale is from the film's own measure to the model's.
	scale float64
	// trim is how far out the film is cut, in its own measure, for one that goes
	// on for ever, or 0.
	trim          float64
	along, across float64 // lines each way for one of LINES
	round         bool    // u goes round, so that 1 is where 0 is, unbent
	// picture is where in a skin's picture a place in the complex plane is.
	picture         func(re, im, size float64) (across, up float64)
	title, equation string
}

var films = [NumForms]film{
	Catenoid: {
		pieces: []piece{{
			place: func(u, v, size float64) complex128 {
				return complex((2*v-1)*2*size, (2*u-1)*math.Pi)
			},
			at: func(w complex128) [3]complex128 { return [3]complex128{cmplx.Cosh(w), -1i * cmplx.Sinh(w), w} },
		}},
		scale: 0.3, along: 2, across: 1, round: true,
		picture:  func(re, im, size float64) (float64, float64) { return 0.5 + im/(2*math.Pi), 0.5 + re/(4*size) },
		title:    "the catenoid, a chain's curve turned about a line (Euler, 1744), which bends into the helicoid, a spiral ramp (Meusnier, 1776)",
		equation: "x, y, z = Re e^(-iθ) (cosh w, -i sinh w, w)",
	},
	Enneper: {
		pieces: []piece{{
			place: func(u, v, size float64) complex128 { return cmplx.Rect(1.5*size*v, 2*math.Pi*u) },
			at: func(w complex128) [3]complex128 {
				return [3]complex128{w - w*w*w/3, 1i * (w + w*w*w/3), w * w}
			},
		}},
		scale: 0.42, along: 2, across: 0.7, round: true,
		picture:  func(re, im, size float64) (float64, float64) { return 0.5 + re/(3*size), 0.5 - im/(3*size) },
		title:    "Enneper's surface (1864), which bending only turns, as its family is itself",
		equation: "x, y, z = Re e^(-iθ) (w - w³/3, i(w + w³/3), w²)",
	},
	Scherk: {
		pieces: []piece{{
			// Just short of the circle, on which are four places without a point.
			place: func(u, v, _ float64) complex128 { return cmplx.Rect(1-1e-6-(1-v)*(1-v), 2*math.Pi*u) },
			at: func(w complex128) [3]complex128 {
				return [3]complex128{2 * cmplx.Atan(w), 2i * cmplx.Atanh(w), 2 * cmplx.Atanh(w*w)}
			},
		}},
		scale: 0.4, trim: 3.2, along: 2, across: 1, round: true,
		picture:  func(re, im, _ float64) (float64, float64) { return 0.5 + re/2, 0.5 - im/2 },
		title:    "Scherk's first surface (1834), one tile of an endless checkerboard, which bends into his second, one floor of an endless tower",
		equation: "x, y, z = Re e^(-iθ) (2 arctan w, 2i artanh w, 2 artanh w²); unbent, e^z = cos y / cos x",
	},
	Costa: {
		pieces: []piece{costaPiece(0, 0), costaPiece(1, 0), costaPiece(1, 1), costaPiece(0, 1)},
		scale:  0.42, trim: 2.9, along: 0.7, across: 0.7,
		picture:  func(re, im, _ float64) (float64, float64) { return re, im },
		title:    "Costa's surface (1982), a torus with three holes that open to a plane and two trumpets. It cannot bend whole, so it comes apart into four, joined in the middle",
		equation: "sums of Weierstrass's ζ and the logarithm of (℘ - e₁)/(℘ + e₁) on the unit square",
	},
}

func formOf(form int) *film { return &films[min(max(form, 0), NumForms-1)] }

// hinged are the functions at w, less what would move the hinge as they turn.
func (p *piece) hinged(w complex128) [3]complex128 {
	at, hinge := p.at(w), p.at(p.hinge)
	for k := range at {
		at[k] -= complex(0, imag(hinge[k]))
	}
	return at
}

// bent is the point that the functions make turned by phase, in the film's own
// measure and with its axis upright.
func bent(at [3]complex128, phase complex128) sheet.Point {
	return sheet.Point{real(phase * at[0]), real(phase * at[2]), -real(phase * at[1])}
}

// kept are the functions over the last film's meshes, which BEND leaves alone.
var kept struct {
	sync.Mutex
	of     Shape
	pieces [][][3]complex128
}

// functions are the functions over the mesh of each piece of the film.
func functions(s Shape, f *film, mesh [][2]float64) [][][3]complex128 {
	s.Bend = 0
	kept.Lock()
	defer kept.Unlock()
	if kept.pieces != nil && kept.of == s {
		return kept.pieces
	}
	kept.of, kept.pieces = s, make([][][3]complex128, len(f.pieces))
	for i := range f.pieces {
		p := &f.pieces[i]
		kept.pieces[i] = make([][3]complex128, len(mesh))
		for k, at := range mesh {
			kept.pieces[i][k] = p.hinged(p.place(at[0], at[1], s.Size))
		}
	}
	return kept.pieces
}

// Draw is the film's lines.
func Draw(s Shape) geom.Lines {
	f := formOf(s.Form)
	lines, fine := float64(max(s.Lines, 2)), 3
	if s.Draft {
		fine = 2
	}
	phase := cmplx.Rect(f.scale, -math.Pi/2*s.Bend)
	each := sheet.Sheet{
		Along: max(int(math.Round(lines*f.along)), 2), Across: max(int(math.Round(lines*f.across)), 2), Fine: fine,
		// Unbent, a piece's last line is the first of the next one, or its own.
		ClosedU: f.round && s.Form != Catenoid || s.Bend == 0, ClosedV: !f.round && s.Bend == 0,
		Trim: f.trim * f.scale * s.Size,
	}
	mesh := each.Mesh()
	points := make([]sheet.Point, len(mesh))
	var out geom.Lines
	for _, at := range functions(s, f, mesh) {
		for k := range at {
			points[k] = bent(at[k], phase)
		}
		each.DrawPoints(&out, points)
	}
	return out
}

// EquationLines are the Equation module's four lines.
func EquationLines(s Shape) [4][2]string {
	f := formOf(s.Form)
	return [4][2]string{
		{"form", f.title},
		{"x, y, z", f.equation},
		{"bend", fmt.Sprintf("θ = %.1f°, with every length on the film as it was", 90*s.Bend)},
		{"curvature", "as much one way as the other, everywhere"},
	}
}

// Skin is the film with a picture on it. The picture lies on the plane that the
// film's functions are of, from which a minimal surface keeps every angle: what is
// square in the picture is square on the film, and stays so as it bends.
func Skin(s Shape) geom.Skin {
	f := formOf(s.Form)
	s.Lines, s.Draft = -1, false // as fine as a skin is, whatever the lines
	each := sheet.Sheet{Along: 1, Across: 1, Fine: 1, Trim: f.trim * f.scale * s.Size}.Skinned()
	if f.round {
		each.Along *= 2
	}
	mesh := each.Mesh()
	points := make([]sheet.Point, len(mesh))
	phase := cmplx.Rect(f.scale, -math.Pi/2*s.Bend)
	var out geom.Skin
	for i, at := range functions(s, f, mesh) {
		for k := range at {
			points[k] = bent(at[k], phase)
		}
		each.Skin(&out, points, func(u, v float64) (float64, float64) {
			w := f.pieces[i].place(u, v, s.Size)
			return f.picture(real(w), imag(w), s.Size)
		})
	}
	return out
}
