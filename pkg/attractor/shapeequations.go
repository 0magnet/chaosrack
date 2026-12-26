package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/knottube"
	"github.com/0magnet/chaosrack/pkg/onesided"
)

// The built-in models that are a formula in u and v, as Custom's shape flavor
// takes them. A test holds each to the model's own points.

// ShapeEquation is a shape as typed: its three lines, their constants, and
// where u and v run.
type ShapeEquation struct {
	Lines     [3]string
	Constants map[string]float32
	Ranges    ShapeRange
}

// shapeTurns is once round both ways, with lines lines each way.
func shapeTurns(lines float64) ShapeRange {
	r := shapeRangeDefault()
	r.Lines = float32(lines)
	return r
}

func shapeTorus(k []float64) (ShapeEquation, bool) {
	return ShapeEquation{
		Lines:     [3]string{"(R + r*cos(v))*cos(u)", "(R + r*cos(v))*sin(u)", "r*sin(v)"},
		Constants: map[string]float32{"R": float32(k[0]), "r": float32(k[1])},
		Ranges:    shapeTurns(min(k[2], shapeLinesMax)),
	}, !knobFlat(k[5])
}

// shapeLissajous is the figure as the beam sets out, before it has turned.
func shapeLissajous(k []float64) (ShapeEquation, bool) {
	return ShapeEquation{
		Lines:     [3]string{"sin(a*u)", "sin(b*u)", "sin(c*u)"},
		Constants: map[string]float32{"a": float32(k[0]), "b": float32(k[1]), "c": float32(k[2])},
		Ranges:    shapeRangeDefault(),
	}, true
}

// shapeOneSided is a one-sided surface. A blend of two is none, but for the Roman
// surface and Boy's, which are one formula.
func shapeOneSided(k []float64) (ShapeEquation, bool) {
	s := oneSidedShape(k)
	out := ShapeEquation{Ranges: shapeTurns(k[4])}
	u := &out.Ranges.U
	u[1] = float32(2 * math.Pi * s.Part)
	turned := map[string]float32{"n": float32(s.Twists)}
	switch s.Form {
	case onesided.Mobius:
		out.Lines = [3]string{"(0.85 + v*cos(n*u/2))*cos(u)", "v*sin(n*u/2)", "(0.85 + v*cos(n*u/2))*sin(u)"}
		out.Constants, out.Ranges.V = turned, [2]float32{-0.4, 0.4}
	case onesided.KleinEight:
		const out8 = "(0.8 + 0.42*(cos(n*u/2)*sin(v) - sin(n*u/2)*sin(2*v)))"
		out.Lines = [3]string{out8 + "*cos(u)", "0.42*(sin(n*u/2)*sin(v) + cos(n*u/2)*sin(2*v))", out8 + "*sin(u)"}
		out.Constants = turned
	case onesided.KleinBottle:
		u[1] /= 2
		out.Lines = [3]string{
			"cos(u)*(30*sin(u)*(1 - 3*cos(u)^4 + 2*cos(u)^6) - cos(v)*(3 + 5*cos(u)*sin(u)))/15",
			"2*sin(u)^2 - 1.05 - sin(u)^3*cos(v)*(3 + 5*cos(u)*sin(u))*(1 - 16*cos(u)^4)/30",
			"(3 + 5*cos(u)*sin(u))*sin(v)/15",
		}
	default:
		boy := s.Morph
		if s.Form == onesided.Boy {
			boy = 1
		}
		*u = [2]float32{-math.Pi / 2, float32(math.Pi * (s.Part - 0.5))}
		out.Ranges.V[1] = math.Pi
		const size, under = "(0.9 - 0.45*m)", "/(2 - m*sqrt(2)*sin(3*u)*sin(2*v))"
		out.Lines = [3]string{
			size + "*(sqrt(2)*cos(v)^2*cos(2*u) + cos(u)*sin(2*v))" + under,
			size + "*(3*cos(v)^2" + under + " - 0.75 - 0.75*m)",
			size + "*(sqrt(2)*cos(v)^2*sin(2*u) - sin(u)*sin(2*v))" + under,
		}
		out.Constants = map[string]float32{"m": float32(boy)}
	}
	return out, s.Morph == 0 || s.Form == onesided.Roman
}

// shapeKnot is the curve that a knot's tube is about. Loops linked with one
// another are several curves, and none.
func shapeKnot(k []float64) (ShapeEquation, bool) {
	s := knotShape(k)
	out := ShapeEquation{Constants: map[string]float32{"d": float32(s.Depth)}, Ranges: shapeRangeDefault()}
	switch s.Form {
	case knottube.Torus:
		out.Lines = [3]string{"(0.7 + d*cos(q*u))*cos(p*u)", "(0.7 + d*cos(q*u))*sin(p*u)", "d*sin(q*u)"}
		out.Constants["p"], out.Constants["q"] = float32(s.Around), float32(s.Through)
	case knottube.FigureEight:
		out.Lines = [3]string{"0.36*(2 + cos(2*u))*cos(3*u)", "0.36*(2 + cos(2*u))*sin(3*u)", "0.8*d*sin(4*u)"}
	case knottube.ThreeTwist:
		out.Lines = [3]string{"0.8*cos(3*u + 0.7)", "0.8*cos(2*u + 0.2)", "d*cos(7*u)"}
	case knottube.Stevedore:
		out.Lines = [3]string{"0.8*cos(3*u + 1.5)", "0.8*cos(2*u + 0.2)", "d*cos(5*u)"}
	default:
		out.Lines = [3]string{"0.8*cos(3*u + 0.7)", "0.8*cos(5*u + 1)", "d*cos(7*u)"}
	}
	return out, s.Strands() == 1
}
