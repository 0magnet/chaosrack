// Package solidfractal draws fractals that are solids, the Mandelbulb, the
// Mandelbox and the quaternion Julia sets, by going along each line of sight as
// far at a time as an estimate says nothing is near (J. C. Hart, D. J. Sandin and
// L. H. Kauffman, Ray Tracing Deterministic 3-D Fractals, SIGGRAPH 1989). A place
// can be picked on one, and the way its number goes from there followed and heard.
package solidfractal

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// Kind is which of the fractals.
type Kind int

// The kinds.
const (
	Mandelbulb Kind = iota
	Mandelbox
	QuaternionJulia
)

// Shape is a fractal at its knobs. Any numbers will do (Law).
type Shape struct {
	Kind Kind
	// Power is the Mandelbulb's. Below 0 the angles are turned the other way, as
	// the Tricorn's is.
	Power float64
	// Scale is the Mandelbox's, Inner its least radius against the fixed one, and
	// Fold where its walls are.
	Scale, Inner, Fold float64
	// C is the Julia set's constant, and Slice how far along k the slice of it is.
	C     [4]float64
	Slice float64
	// Detail is how many steps a number is followed.
	Detail int
	// Cut takes away all that is nearer the front than that, 1 at the front of the
	// ball around the solid and -1 at its back.
	Cut float64
}

const (
	// DetailMost is the most of Detail.
	DetailMost = 30
	powerLeast = 2.0
	powerMost  = 20.0
	scaleLeast = 1.1
	scaleMost  = 6.0
	// bulbGone and juliaGone are how far off a number is gone, and boxGone how many
	// times the box's size.
	bulbGone  = 4.0
	juliaGone = 16.0
	boxGone   = 4.0
	// boxFar is how many walls away the last of the colors is.
	boxFar = 4.5
)

// Law is a Shape ready to be counted with.
type Law struct {
	Shape
	// Ball is the radius of the ball around the solid in the fractal's own numbers.
	Ball float64

	whole int // the power's size where it is a whole number, or 0
}

// Law is s with its numbers held to where there is a solid.
func (s Shape) Law() Law {
	within := func(v, low, high float64) float64 {
		if math.IsNaN(v) {
			return low
		}
		return min(max(v, low), high)
	}
	away := func(v, least, most float64) float64 {
		return math.Copysign(within(math.Abs(v), least, most), v)
	}
	l := Law{Shape: s}
	l.Power = away(s.Power, powerLeast, powerMost)
	l.Scale = away(s.Scale, scaleLeast, scaleMost)
	l.Inner = within(s.Inner, 0.05, 1)
	l.Fold = within(s.Fold, 0.3, 3)
	l.Slice = within(s.Slice, -2, 2)
	for i, c := range s.C {
		l.C[i] = within(c, -2, 2)
	}
	l.Detail = min(max(s.Detail, 1), DetailMost)
	l.Cut = within(s.Cut, -1, 1)
	switch s.Kind {
	case Mandelbulb:
		// Past 2^(1/(p-1)) a number is larger after every step.
		p := math.Abs(l.Power)
		l.Ball = math.Pow(2, 1/(p-1))
		if p == math.Trunc(p) {
			l.whole = int(p)
		}
	case Mandelbox:
		half := 2 * l.Fold
		if l.Scale > 0 {
			half *= (l.Scale + 1) / (l.Scale - 1)
		}
		l.Ball = math.Sqrt(3) * half
	default:
		// Past the larger root of r² - r = |c| it is larger after every step.
		c := math.Sqrt(l.C[0]*l.C[0] + l.C[1]*l.C[1] + l.C[2]*l.C[2] + l.C[3]*l.C[3])
		l.Ball = 0.5 + math.Sqrt(0.25+c)
	}
	return l
}

// Number is where a number is: three parts, or a quaternion's four.
type Number [4]float64

func (v Number) size2() float64 { return v[0]*v[0] + v[1]*v[1] + v[2]*v[2] + v[3]*v[3] }

// Start is the number at the place p of the solid, and the constant added to it at
// every step.
func (l *Law) Start(p beampath.Point) (v, c Number) {
	at := Number{p[0], p[1], p[2]}
	if l.Kind == QuaternionJulia {
		at[3] = l.Slice
		return at, l.C
	}
	return at, at // the first step from 0 is made
}

// Step is v after one more step.
func (l *Law) Step(v, c Number) Number {
	switch l.Kind {
	case Mandelbulb:
		v, _ = l.turned(v, math.Sqrt(v.size2()))
	case Mandelbox:
		v, _ = l.folded(v)
	default:
		v = Number{v[0]*v[0] - v[1]*v[1] - v[2]*v[2] - v[3]*v[3], 2 * v[0] * v[1], 2 * v[0] * v[2], 2 * v[0] * v[3]}
	}
	for i := range v {
		v[i] += c[i]
	}
	return v
}

// Gone reports whether v is too far off to come back.
func (l *Law) Gone(v Number) bool { return !(v.size2() <= l.Ball*l.Ball*(1+1e-9)) }

// turned is v, r from the middle, to the power, its axis up, and that by which
// what is beside it is spread: White and Nylander's of 2009, with the angle from
// the axis and the one around it both taken so many times.
func (l *Law) turned(v Number, r float64) (Number, float64) {
	if r < 1e-12 {
		return Number{}, 0
	}
	across := math.Sqrt(v[0]*v[0] + v[2]*v[2])
	n := math.Abs(l.Power)
	var up, off, east, south, grown float64
	if l.whole > 0 {
		up, off = powered(v[1]/r, across/r, l.whole)
		east, south = 1, 0
		if across > 0 {
			east, south = powered(v[0]/across, v[2]/across, l.whole)
		}
		grown = 1
		for range l.whole - 1 {
			grown *= r
		}
	} else {
		off, up = math.Sincos(n * math.Atan2(across, v[1]))
		south, east = math.Sincos(n * math.Atan2(v[2], v[0]))
		grown = math.Pow(r, n-1)
	}
	if l.Power < 0 {
		// Both angles change their sign: of the parts beside the axis one stays.
		off, south = -off, -south
	}
	long := grown * r
	return Number{long * off * east, long * up, long * off * south}, n * grown
}

// powered is the direction cos, sin turned n times.
func powered(cos, sin float64, n int) (c, s float64) {
	c, s = 1, 0
	for ; n > 0; n >>= 1 {
		if n&1 == 1 {
			c, s = c*cos-s*sin, c*sin+s*cos
		}
		cos, sin = cos*cos-sin*sin, 2*cos*sin
	}
	return c, s
}

// folded is v after Lowe's folds and the scale, and by how much that spreads what
// is beside it: at the walls, and then in the ball.
func (l *Law) folded(v Number) (Number, float64) {
	for i := range 3 {
		if v[i] > l.Fold {
			v[i] = 2*l.Fold - v[i]
		} else if v[i] < -l.Fold {
			v[i] = -2*l.Fold - v[i]
		}
	}
	by := l.Scale
	if r2, least := v.size2(), l.Inner*l.Inner; r2 < least {
		by /= least
	} else if r2 < 1 {
		by /= r2
	}
	return Number{v[0] * by, v[1] * by, v[2] * by}, math.Abs(by)
}

// Estimate is about how far the place p is from the solid and never much more, 0
// in it, and how near to the middle its number has come, 0 to 1.
func (l *Law) Estimate(p beampath.Point) (far, near float64) {
	v, c := l.Start(p)
	spread, least := 1.0, v.size2()
	ball2 := l.Ball * l.Ball
	switch l.Kind {
	case Mandelbulb:
		for range l.Detail {
			r := math.Sqrt(v.size2())
			if r > bulbGone {
				return 0.5 * math.Log(r) * r / spread, l.trapped(least)
			}
			by := 0.0
			v, by = l.turned(v, r)
			spread = spread*by + 1
			for i := range 3 {
				v[i] += c[i]
			}
			least = min(least, v.size2())
		}
		if r := math.Sqrt(v.size2()); r > l.Ball {
			return 0.5 * math.Log(r) * r / spread, l.trapped(least)
		}
	case Mandelbox:
		least = math.Inf(1)
		for range l.Detail {
			if v.size2() > boxGone*boxGone*ball2 {
				break
			}
			by := 0.0
			v, by = l.folded(v)
			spread = spread*by + 1
			for i := range 3 {
				v[i] += c[i]
			}
			least = min(least, v.size2())
		}
		return max(math.Sqrt(v.size2())-l.Ball, 0) / spread, l.trapped(least)
	default:
		for range l.Detail {
			r2 := v.size2()
			if r2 > juliaGone*juliaGone {
				break
			}
			spread *= 2 * math.Sqrt(r2)
			v = l.Step(v, c)
			least = min(least, v.size2())
		}
		if r := math.Sqrt(v.size2()); r > l.Ball {
			return 0.5 * r * math.Log(r) / spread, l.trapped(least)
		}
	}
	return 0, l.trapped(least)
}

// trapped is the place along the colors of a number whose way came as near the
// middle as that, squared.
func (l *Law) trapped(least float64) float64 {
	switch l.Kind {
	case Mandelbulb:
		return min(least/(l.Ball*l.Ball), 1)
	case Mandelbox:
		return min(math.Sqrt(least)/(boxFar*l.Fold), 1)
	}
	return min(math.Sqrt(least)/l.Ball, 1)
}
