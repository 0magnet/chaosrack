// Package ellipticcurve adds points on the curve y squared = x cubed + ax + b,
// over the real numbers and over the remainders of a small prime.
package ellipticcurve

import (
	"math"
	"sort"
)

// Smooth is the curve over the real numbers.
type Smooth struct {
	A, B float64
	// Roots are where it meets the mirror line, the least first: three of them,
	// or one.
	Roots []float64
	// Singular is a curve that crosses itself, comes to a point or has a point
	// to itself: 4a^3 + 27b^2 = 0. Its points do not add up as an elliptic
	// curve's do.
	Singular bool

	scale  float64 // the elliptic functions' argument, a unit of the hidden angle
	period float64 // that argument once round
	m      float64 // their parameter
	lift   float64 // H of a curve in one piece
}

// singularBelow is how near nothing 4a^3 + 27b^2 may be, against its parts.
const singularBelow = 1e-7

// SmoothOf is the curve of a and b.
func SmoothOf(a, b float64) *Smooth {
	c := &Smooth{A: a, B: b}
	parts := 4*math.Abs(a*a*a) + 27*b*b
	whole := 4*a*a*a + 27*b*b
	c.Singular = math.Abs(whole) <= singularBelow*parts || parts < singularBelow
	switch {
	case parts < singularBelow:
		c.Roots = []float64{0}
	case whole <= 0 || c.Singular && a < 0:
		// Viete's: three real roots.
		r := 2 * math.Sqrt(-a/3)
		turn := math.Acos(min(max(3*b/(a*r), -1), 1)) / 3
		for k := range 3 {
			c.Roots = append(c.Roots, r*math.Cos(turn-2*math.Pi*float64(k)/3))
		}
		sort.Float64s(c.Roots)
	default:
		half, root := -b/2, math.Sqrt(b*b/4+a*a*a/27)
		big := math.Cbrt(half + math.Copysign(root, half))
		c.Roots = []float64{big - a/(3*big)}
	}
	if c.Singular {
		return c
	}
	if len(c.Roots) == 3 {
		e3, e2, e1 := c.Roots[0], c.Roots[1], c.Roots[2]
		c.scale, c.m = math.Sqrt(e1-e3), (e2-e3)/(e1-e3)
		c.period = 2 * quarterPeriod(c.m)
		return c
	}
	e := c.Roots[0]
	c.lift = math.Sqrt(3*e*e + a)
	c.scale, c.m = 2*math.Sqrt(c.lift), 0.5-3*e/(4*c.lift)
	c.period = 4 * quarterPeriod(c.m)
	return c
}

// Pieces is how many pieces the curve is in.
func (c *Smooth) Pieces() int { return (len(c.Roots) + 1) / 2 }

// Spot is a point of the curve by its hidden angle: a part of a turn, and
// whether it is on the closed loop. Adding points adds their angles, and two on
// the loop make one that is off it.
type Spot struct {
	Turn float64
	Loop bool
}

// Times is n times the spot.
func (s Spot) Times(n int) Spot {
	t := s.Turn * float64(n)
	return Spot{t - math.Floor(t), s.Loop && n%2 != 0}
}

// Point is a place in the plane, or the point at infinity.
type Point struct {
	X, Y     float64
	Infinite bool
}

// endlessBelow is how near a whole turn is the point at infinity.
const endlessBelow = 1e-9

// At is the point at a spot: x is Weierstrass's function of the angle and y
// half its slope (Abramowitz and Stegun, 18.9.8, 18.9.9 and 18.9.11, by way of
// Jacobi's functions).
func (c *Smooth) At(s Spot) Point {
	t := s.Turn - math.Floor(s.Turn)
	sn, cn, dn := jacobi(t*c.period, c.m)
	if len(c.Roots) == 3 {
		e3, e2, e1 := c.Roots[0], c.Roots[1], c.Roots[2]
		if s.Loop {
			return Point{X: e3 + (e2-e3)*sn*sn, Y: (e2 - e3) * c.scale * sn * cn * dn}
		}
		if t < endlessBelow || t > 1-endlessBelow {
			return Point{Infinite: true}
		}
		return Point{X: e3 + (e1-e3)/(sn*sn), Y: -(e1 - e3) * c.scale * cn * dn / (sn * sn * sn)}
	}
	if t < endlessBelow || t > 1-endlessBelow {
		return Point{Infinite: true}
	}
	return Point{X: c.Roots[0] + c.lift*(1+cn)/(1-cn), Y: -c.lift * c.scale * sn * dn / ((1 - cn) * (1 - cn))}
}

// Height is y above the mirror line at x, 0 where there is no curve.
func (c *Smooth) Height(x float64) float64 {
	return math.Sqrt(max(x*x*x+c.A*x+c.B, 0))
}

// quarterPeriod is the complete elliptic integral K of parameter m, by the
// arithmetic-geometric mean (Abramowitz and Stegun, 17.6.3).
func quarterPeriod(m float64) float64 {
	a, g := 1.0, math.Sqrt(1-m)
	for range 40 {
		if math.Abs(a-g) < 1e-15*a {
			break
		}
		a, g = (a+g)/2, math.Sqrt(a*g)
	}
	return math.Pi / (2 * a)
}

// jacobi is sn, cn and dn of u at parameter m (Abramowitz and Stegun, 16.4).
func jacobi(u, m float64) (sn, cn, dn float64) {
	var a, c [16]float64
	a[0], c[0] = 1, math.Sqrt(m)
	g, n := math.Sqrt(1-m), 0
	for n < len(a)-1 && math.Abs(c[n]) > 1e-16 {
		a[n+1], c[n+1] = (a[n]+g)/2, (a[n]-g)/2
		g = math.Sqrt(a[n] * g)
		n++
	}
	angle := math.Ldexp(a[n]*u, n)
	before := angle
	for ; n > 0; n-- {
		before = angle
		angle = (angle + math.Asin(c[n]/a[n]*math.Sin(angle))) / 2
	}
	sn, cn = math.Sincos(angle)
	if d := math.Cos(before - angle); math.Abs(d) > 0.1 {
		return sn, cn, cn / d
	}
	return sn, cn, math.Sqrt(1 - m*sn*sn)
}
