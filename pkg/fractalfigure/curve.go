package fractalfigure

import (
	"math"
	"math/cmplx"
	"strings"
)

// CurveKind is a curve in which each side is replaced by the same pattern of
// smaller ones, over and over.
type CurveKind struct {
	Name, Ring string
	// Dimension is the published one, of a pattern gone on for ever.
	Dimension float64

	pattern []complex128 // the places of a side from 0 to 1
	// ways has a letter for each part: r for one with the pattern on it from
	// its far end, m for one with its mirror image.
	ways   string
	start  []complex128 // the places of the figure before the first round
	rounds int          // how many of its rounds one of ORDER is
}

var (
	oneSide  = []complex128{0, 1}
	triangle = []complex128{0, cmplx.Rect(1, math.Pi/3), 1, 0}
	inward   = []complex128{0, 1, cmplx.Rect(1, math.Pi/3), 0}
)

// steps is a pattern of parts as long as each other, the way of each in turns
// of degrees, moved to go from 0 to 1.
func steps(degrees float64, ways ...float64) []complex128 {
	out := []complex128{0}
	for i, w := range ways {
		out = append(out, out[i]+cmplx.Rect(1, w*degrees*math.Pi/180))
	}
	for i, last := 0, out[len(out)-1]; i < len(out); i++ {
		out[i] /= last
	}
	return out
}

// goldenDragon has two parts, r and r² long, r being such that the dimension
// is the golden ratio.
func goldenDragon() []complex128 {
	r := math.Pow(math.Phi, -1/math.Phi)
	return []complex128{0, cmplx.Rect(r, math.Acos((1+r*r-r*r*r*r)/(2*r))), 1}
}

// CurveKinds are the curves, in the order of the TYPE knob.
var CurveKinds = []CurveKind{
	{"Koch curve", "koch", 1.2619, steps(60, 0, 1, -1, 0), "....", oneSide, 1},
	{"Koch snowflake", "snow", 1.2619, steps(60, 0, 1, -1, 0), "....", triangle, 1},
	{"anti-snowflake", "anti", 1.2619, steps(60, 0, 1, -1, 0), "....", inward, 1},
	{"Cesàro's curve, 85°", "85°", 1.7848, steps(85, 0, 1, -1, 0), "....", oneSide, 1},
	{"quadratic Koch curve", "quad", 1.4649, steps(90, 0, 1, 0, -1, 0), ".....", oneSide, 1},
	{"Minkowski sausage", "mink", 1.5, steps(90, 0, 1, 0, -1, -1, 0, 1, 0), "........", oneSide, 1},
	{"Lévy C curve", "lévy", 2, steps(45, 1, -1), "..", oneSide, 2},
	{"Heighway dragon", "drag", 2, steps(45, 1, -1), ".r", oneSide, 2},
	{"twindragon", "twin", 2, steps(45, 1, -1), ".r", []complex128{0, 1, 0}, 2},
	{"golden dragon", "gold", math.Phi, goldenDragon(), ".r", oneSide, 2},
	{"terdragon", "ter", 2, steps(30, 1, -3, 1), "...", oneSide, 1},
	{"Gosper's flowsnake", "gosp", 2, steps(60, 0, -1, -3, -2, 0, 0, 1), ".rr...r", oneSide, 1},
	{"Sierpiński arrowhead", "sier", 1.5850, steps(60, 1, 0, -1), "m.m", oneSide, 1},
	{"Peano curve", "pean", 2, steps(90, 0, 1, 0, -1, -2, -1, 0, 1, 0), ".........", oneSide, 1},
	{"pentadentrite", "pent", 1.6995, steps(72, 0, 1, 0, -2, -1, 0), "......", oneSide, 1},
	{"McWorter's pentigree", "mcw", 1.8617, steps(36, 1, 3, -1, -3, -1, 1), "......", oneSide, 1},
}

// OrderMax is the ORDER knob's end.
const OrderMax = 7

// Curve is a fractal curve at a panel's knobs.
type Curve struct {
	Drawing
	Kind, Order int
	Bend        float64 // from 0, where each side stays straight, to 1

	made  curveMade
	drawn []complex128
}

type curveMade struct {
	kind, order int
	bend        float64
}

// NewCurve is a Curve that has heard nothing.
func NewCurve() *Curve {
	c := &Curve{Drawing: newDrawing(), Kind: 1, Order: 5, Bend: 1}
	c.remake = c.draw
	return c
}

// Orders is how many rounds the curve has now: those asked for, or as many as
// there is room for.
func (c *Curve) Orders() int {
	k := CurveKinds[min(max(c.Kind, 0), len(CurveKinds)-1)]
	parts, rounds := len(k.start)-1, 0
	for rounds < min(max(c.Order, 0), OrderMax)*k.rounds && parts*len(k.ways) <= linesMost {
		parts *= len(k.ways)
		rounds++
	}
	return rounds
}

func (c *Curve) draw() {
	now := curveMade{min(max(c.Kind, 0), len(CurveKinds)-1), c.Orders(), min(max(c.Bend, 0), 1)}
	if now == c.made && c.ends != nil {
		return
	}
	c.made = now
	c.lined(CurveKinds[now.kind].Line(now.order, now.bend))
	c.fit()
	c.sound()
}

// Line is the places of the curve after so many rounds, bent so far.
func (k *CurveKind) Line(rounds int, bend float64) []complex128 {
	bent := make([]complex128, len(k.pattern))
	for i, p := range k.pattern {
		bent[i] = complex(float64(i)/float64(len(k.ways))*(1-bend), 0) + p*complex(bend, 0)
	}
	out := []complex128{k.start[0]}
	var side func(a, b complex128, far, mirror bool, left int)
	side = func(a, b complex128, far, mirror bool, left int) {
		if left == 0 {
			out = append(out, b)
			return
		}
		from, way := a, b-a
		if far {
			from, way = b, a-b
		}
		at := func(i int) complex128 {
			p := bent[i]
			if mirror {
				p = cmplx.Conj(p)
			}
			return from + way*p
		}
		for n := range len(k.ways) {
			i, j := n, n+1
			if far {
				i, j = len(k.ways)-n, len(k.ways)-n-1
			}
			letter := k.ways[min(i, j) : min(i, j)+1]
			side(at(i), at(j), far != strings.Contains(letter, "r"), mirror != strings.Contains(letter, "m"), left-1)
		}
	}
	for i := 1; i < len(k.start); i++ {
		side(k.start[i-1], k.start[i], false, false, rounds)
	}
	return out
}
