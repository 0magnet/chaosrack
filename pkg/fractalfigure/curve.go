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

	// places, for a curve that is no such pattern, are its places after so many
	// rounds, of which it has most.
	places func(rounds int) []complex128
	most   int
}

var (
	oneSide  = []complex128{0, 1}
	triangle = []complex128{0, cmplx.Rect(1, math.Pi/3), 1, 0}
	inward   = []complex128{0, 1, cmplx.Rect(1, math.Pi/3), 0}
	square   = []complex128{0, 1, 1 + 1i, 1i, 0}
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

// turtle is the pattern of a rule of a turtle's that goes on at each F and turns
// by a quarter at each + and -.
func turtle(rule string) []complex128 {
	out, way := []complex128{0}, complex(1, 0)
	for _, r := range rule {
		switch r {
		case 'F':
			out = append(out, out[len(out)-1]+way)
		case '+':
			way *= 1i
		case '-':
			way *= -1i
		}
	}
	for i, last := 0, out[len(out)-1]; i < len(out); i++ {
		out[i] /= last
	}
	return out
}

// moorePlaces are the middles of a square's cells, twice as many a side each
// round, on the way of E. H. Moore's curve: four of Hilbert's in a ring.
func moorePlaces(rounds int) []complex128 {
	quarter := []complex128{0}
	for range rounds { // Hilbert's, along the lower side
		var next []complex128
		for i, at := range []complex128{-1 - 1i, -1 + 1i, 1 + 1i, 1 - 1i} {
			for _, p := range quarter {
				switch i {
				case 0:
					p = complex(imag(p), real(p))
				case 3:
					p = -complex(imag(p), real(p))
				}
				next = append(next, (at+p)/2)
			}
		}
		quarter = next
	}
	var out []complex128
	for _, q := range [][2]complex128{{-1 - 1i, 1i}, {-1 + 1i, 1i}, {1 + 1i, -1i}, {1 - 1i, -1i}} {
		for _, p := range quarter {
			out = append(out, (q[0]+p*q[1])/2)
		}
	}
	return append(out, out[0])
}

// zOrderPlaces are the same cells by the digits of their number, one for x and
// one for y in turn (G. M. Morton, 1966).
func zOrderPlaces(rounds int) (out []complex128) {
	for n := range 4 << (2 * rounds) {
		p, half := complex128(0), 1.0
		for bit := 2 * rounds; bit >= 0; bit -= 2 {
			half /= 2
			p += complex(half*float64(n>>bit&1), -half*float64(n>>bit>>1&1))
		}
		out = append(out, p)
	}
	return out
}

// fibonacciPlaces is the way by the letters of the Fibonacci word, 0 -> 01 and
// 1 -> 0, three times over a round: on at each, then at a 0 a quarter turn, left
// at an even place and right at an odd one (A. Monnerot-Dumaine, 2009).
func fibonacciPlaces(rounds int) []complex128 {
	word, before := "0", "1"
	for range 3 * rounds {
		word, before = word+before, word
	}
	out, way := []complex128{0}, complex(1, 0)
	for i, letter := range word {
		out = append(out, out[i]+way)
		if letter == '0' {
			way *= complex(0, float64(i%2*2-1))
		}
	}
	return out
}

// goldenDragon has two parts, r and r² long, r being such that the dimension
// is the golden ratio.
func goldenDragon() []complex128 {
	r := math.Pow(math.Phi, -1/math.Phi)
	return []complex128{0, cmplx.Rect(r, math.Acos((1+r*r-r*r*r*r)/(2*r))), 1}
}

func edges(name, ring string, dimension float64, pattern []complex128, ways string, start []complex128, rounds int) CurveKind {
	return CurveKind{Name: name, Ring: ring, Dimension: dimension, pattern: pattern, ways: ways, start: start, rounds: rounds}
}

// CurveKinds are the curves, in the order of the TYPE knob.
var CurveKinds = []CurveKind{
	edges("Koch curve", "koch", 1.2619, steps(60, 0, 1, -1, 0), "....", oneSide, 1),
	edges("Koch snowflake", "snow", 1.2619, steps(60, 0, 1, -1, 0), "....", triangle, 1),
	edges("anti-snowflake", "anti", 1.2619, steps(60, 0, 1, -1, 0), "....", inward, 1),
	edges("Cesàro's curve, 85°", "85°", 1.7848, steps(85, 0, 1, -1, 0), "....", oneSide, 1),
	edges("quadratic Koch curve", "quad", 1.4649, steps(90, 0, 1, 0, -1, 0), ".....", oneSide, 1),
	edges("Minkowski sausage", "mink", 1.5, steps(90, 0, 1, 0, -1, -1, 0, 1, 0), "........", oneSide, 1),
	edges("Lévy C curve", "lévy", 2, steps(45, 1, -1), "..", oneSide, 2),
	edges("Heighway dragon", "drag", 2, steps(45, 1, -1), ".r", oneSide, 2),
	edges("twindragon", "twin", 2, steps(45, 1, -1), ".r", []complex128{0, 1, 0}, 2),
	edges("golden dragon", "gold", math.Phi, goldenDragon(), ".r", oneSide, 2),
	edges("terdragon", "ter", 2, steps(30, 1, -3, 1), "...", oneSide, 1),
	edges("Gosper's flowsnake", "gosp", 2, steps(60, 0, -1, -3, -2, 0, 0, 1), ".rr...r", oneSide, 1),
	edges("Sierpiński arrowhead", "sier", 1.5850, steps(60, 1, 0, -1), "m.m", oneSide, 1),
	edges("Peano curve", "pean", 2, steps(90, 0, 1, 0, -1, -2, -1, 0, 1, 0), ".........", oneSide, 1),
	edges("pentadentrite", "pent", 1.6995, steps(72, 0, 1, 0, -2, -1, 0), "......", oneSide, 1),
	edges("McWorter's pentigree", "mcw", 1.8617, steps(36, 1, 3, -1, -3, -1, 1), "......", oneSide, 1),
	edges("Dekking's quintet curve", "quin", 2, turtle("F+F+F-F-F"), ".....", oneSide, 1),
	edges("32-segment curve", "32", 5.0/3, turtle("-F+F-F-F+F+FF-F+F+FF+F-F-FF+FF-FF+F+F-FF-F-F+FF-F-F+F+F-F+"), strings.Repeat(".", 32), square, 1),
	{Name: "Moore curve", Ring: "moor", Dimension: 2, places: moorePlaces, most: 5},
	{Name: "Z-order curve", Ring: "z", Dimension: 2, places: zOrderPlaces, most: 5},
	{Name: "Fibonacci word curve", Ring: "fibw", Dimension: 1.6379, places: fibonacciPlaces, most: 6},
}

// OrderMax is the ORDER knob's end.
const OrderMax = 7

// Curve is a fractal curve at a panel's knobs.
type Curve struct {
	Drawing
	Kind, Order int
	Bend        float64 // from 0, where each side stays straight, to 1

	made curveMade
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
	if k.places != nil {
		return min(max(c.Order, 0), k.most)
	}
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
	if k.places != nil {
		out := k.places(rounds)
		for i, p := range out {
			out[i] = complex(float64(i)/float64(len(out)-1)*(1-bend), 0) + p*complex(bend, 0)
		}
		return out
	}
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
