package implicit

import (
	"math"
	"strconv"
	"strings"
)

// The Equation module's four lines for each model, as label and text. The
// second is the function drawn, as the Custom model's editor takes it, so
// that an edit of it opens there as a surface.

func number(v float64) string { return strconv.FormatFloat(v, 'g', 6, 64) }

// offset is f less v, as an expression.
func offset(f string, v float64) string {
	switch {
	case v > 0:
		return f + " - " + number(v)
	case v < 0:
		return f + " + " + number(-v)
	}
	return f
}

// PeriodicEquation is the function s draws.
func PeriodicEquation(s PeriodicShape) string {
	s = s.settled()
	i := formIndex(s.Form, NumPeriodic)
	a, b := &periodicForms[i], &periodicForms[periodicNext(i)]
	m := s.Morph
	f, scale, lo, hi := a.equation, (a.hi-a.lo)/2, a.lo, a.hi
	if m > 0 {
		ka, kb := (1-m)*2/(a.hi-a.lo), m*2/(b.hi-b.lo)
		f = number(ka) + "*(" + a.equation + ") + " + number(kb) + "*(" + b.equation + ")"
		scale, lo, hi = 1, ka*a.lo+kb*b.lo, ka*a.hi+kb*b.hi
	}
	level := s.Level * hi
	if s.Level < 0 {
		level = -s.Level * lo
	}
	f = offset(f, level)
	if s.Wall > 0 {
		f = "abs(" + f + ") - " + number(s.Wall*scale)
	}
	return f
}

// PeriodicEquationLines is the Equation module's lines for s.
func PeriodicEquationLines(s PeriodicShape) [4][2]string {
	s = s.settled()
	i := formIndex(s.Form, NumPeriodic)
	what := periodicForms[i].title
	if s.Morph > 0 {
		what = strconv.Itoa(int(math.Round(100*min(1, s.Morph)))) + "% of the way from " + PeriodicNames[i] +
			" to " + PeriodicNames[periodicNext(i)]
	}
	repeats := periodicForms[i].repeats
	if repeats == "" {
		repeats = "every 2π along x, y and z"
	}
	sides := "one surface, two labyrinths: its two sides never meet"
	if s.Wall > 0 {
		sides = "a wall between the two labyrinths"
	}
	return [4][2]string{
		{"form", what},
		{"F(x,y,z)", PeriodicEquation(s)},
		{"holds", sides},
		{"repeats", repeats + "; " + number(s.Cells) + " times 2π across"},
	}
}

// PeriodicExtent is how far either side of the center s is drawn, in its
// function's own x, y and z.
func PeriodicExtent(s PeriodicShape) float64 { return math.Pi * s.Cells }

// AlgebraicEquation is the polynomial s draws.
func AlgebraicEquation(s AlgebraicShape) string {
	s = s.settled()
	f := &algebraicForms[formIndex(s.Form, NumAlgebraic)]
	return offset(f.equation, s.Level*f.level)
}

// AlgebraicEquationLines is the Equation module's lines for s.
func AlgebraicEquationLines(s AlgebraicShape) [4][2]string {
	s = s.settled()
	i := formIndex(s.Form, NumAlgebraic)
	f := &algebraicForms[i]
	holds := f.holds
	if s.Level != 0 && strings.Contains(holds, "nodes") {
		holds = "its nodes opened or closed by the level: " + holds
	}
	return [4][2]string{
		{"form", f.title},
		{"F(x,y,z)", AlgebraicEquation(s)},
		{"holds", holds},
		{"drawn", "to " + number(AlgebraicExtent(s)) + " from the center"},
	}
}

// AlgebraicExtent is how far either side of the center s is drawn, in its
// polynomial's own x, y and z.
func AlgebraicExtent(s AlgebraicShape) float64 {
	return algebraicForms[formIndex(s.Form, NumAlgebraic)].extent * s.Size
}
