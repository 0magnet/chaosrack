// Package kleinian draws the limit sets of groups made by two Möbius maps, after
// D. Mumford, C. Series and D. Wright, Indra's Pearls, 2002. Such a set is where
// every point goes under ever longer words in the two maps and their inverses, and
// a search through the words in order goes along it as one line.
package kleinian

import (
	"math"
	"math/cmplx"
)

// moebius is the map z to (a z + b) / (c z + d), with a d - b c = 1.
type moebius struct{ a, b, c, d complex128 }

func (m moebius) times(n moebius) moebius {
	return moebius{m.a*n.a + m.b*n.c, m.a*n.b + m.b*n.d, m.c*n.a + m.d*n.c, m.c*n.b + m.d*n.d}
}

func (m moebius) inverse() moebius  { return moebius{m.d, -m.b, -m.c, m.a} }
func (m moebius) trace() complex128 { return m.a + m.d }

// ratio is a place as p / q, which infinity is too.
type ratio struct{ p, q complex128 }

func (m moebius) of(r ratio) ratio { return ratio{m.a*r.p + m.b*r.q, m.c*r.p + m.d*r.q} }

// square is |z| squared.
func square(z complex128) float64 { return real(z)*real(z) + imag(z)*imag(z) }

// place is p / q, which has to be finite.
func (r ratio) place() complex128 {
	k := 1 / square(r.q)
	return complex(k*(real(r.p)*real(r.q)+imag(r.p)*imag(r.q)), k*(imag(r.p)*real(r.q)-real(r.p)*imag(r.q)))
}

// fixed is the place that m draws all others to, the more so the more often it
// is done.
func (m moebius) fixed() ratio {
	t := m.trace()
	root := cmplx.Sqrt(t*t - 4)
	long := (t + root) / 2
	if other := (t - root) / 2; square(other) > square(long) {
		long = other
	}
	r, s := ratio{m.b, long - m.a}, ratio{long - m.d, m.c}
	if square(s.p)+square(s.q) > square(r.p)+square(r.q) {
		r = s
	}
	k := complex(1/math.Sqrt(max(square(r.p)+square(r.q), 1e-300)), 0)
	return ratio{r.p * k, r.q * k}
}

// Traces say which group it is: the traces of the maps a and b and of a after b.
// Every pair of maps with the same three is the same but for where it is seen from.
type Traces struct{ A, B, AB complex128 }

// Parabolic is the trace of a after b that has the commutator, a b and back a and
// back b, move all but one place, as it has to for the set to be one closed line:
// its trace is -2. This is Grandma's recipe (Indra's Pearls, box 21).
func Parabolic(a, b complex128) complex128 {
	// The root's cut is where a and b are real, and not where one is the other's
	// mirror image, as in most groups that are drawn.
	return (a*b - 1i*cmplx.Sqrt(4*(a*a+b*b)-a*a*b*b)) / 2
}

// commutator is the trace of a b A B, by Fricke's rule.
func (t Traces) commutator() complex128 { return t.A*t.A + t.B*t.B + t.AB*t.AB - t.A*t.B*t.AB - 2 }

// maps are a and b with their traces, seen from where the set is the same turned
// half round, and the place the commutator leaves is 1.
func (t Traces) maps() (a, b moebius) {
	// a is {A/2, u; v, A/2} and a b is {AB/2, p; q, AB/2}. Then u v and p q are known,
	// and b's trace has u q + v p = A AB / 2 - B.
	uv, pq := (t.A*t.A-4)/4, (t.AB*t.AB-4)/4
	middle, off := (t.A*t.AB/2-t.B)/2, 1i*cmplx.Sqrt(2-t.commutator())/2
	vp := middle - off
	if other := middle + off; square(other) > square(vp)+1e-9 {
		vp = other // u q or v p, as it is seen from the one side or the other
	}
	if square(vp) < 1e-18 {
		vp = 1e-9
	}
	a = moebius{t.A / 2, uv, 1, t.A / 2}
	b = a.inverse().times(moebius{t.AB / 2, vp, pq / vp, t.AB / 2})
	c := a.times(b).times(a.inverse()).times(b.inverse())
	one, two := c.fixed(), c.inverse().fixed()
	size := complex(1, 0)
	if least := 1e-18; min(square(one.p), square(one.q), square(two.p), square(two.q)) > least {
		z, w := one.place(), two.place()
		size = z * cmplx.Sqrt(w/z)
	}
	seen := func(m moebius) moebius { return moebius{m.a, m.b / size, m.c * size, m.d} }
	return seen(a), seen(b)
}
