package ellipticcurve

// Primes are the primes a Prime can have, small enough for its points to be
// told apart.
var Primes = []int{11, 23, 43, 61, 97, 127, 251, 499}

// Prime is the curve over the remainders on dividing by P.
type Prime struct {
	P, A, B int
	// Spots are its points, the one at infinity left out, by x and then y.
	Spots []Remainders
	// Singular is a curve whose points do not add up (Smooth.Singular).
	Singular bool
}

// Remainders is a point of a Prime, or the one at infinity.
type Remainders struct {
	X, Y     int
	Infinite bool
}

// PrimeOf is the curve of a and b over p, a prime above 3.
func PrimeOf(p, a, b int) *Prime {
	c := &Prime{P: p, A: remainder(a, p), B: remainder(b, p)}
	c.Singular = remainder(4*c.A*c.A*c.A+27*c.B*c.B, p) == 0
	roots := make([][]int, p) // the y of each square
	for y := range p {
		roots[y*y%p] = append(roots[y*y%p], y)
	}
	for x := range p {
		for _, y := range roots[(x*x*x+c.A*x+c.B)%p] {
			c.Spots = append(c.Spots, Remainders{X: x, Y: y})
		}
	}
	return c
}

func remainder(n, p int) int { return (n%p + p) % p }

// inverse is what n times it leaves 1 on dividing by the prime p: n to the
// power p-2, by Fermat's little theorem.
func inverse(n, p int) int {
	out, square := 1, remainder(n, p)
	for e := p - 2; e > 0; e >>= 1 {
		if e&1 == 1 {
			out = out * square % p
		}
		square = square * square % p
	}
	return out
}

// Add is the sum of two points, by the chord through them, or the tangent, and
// the mirror: the same formulas as over the real numbers (J. H. Silverman, The
// Arithmetic of Elliptic Curves, III.2.3).
func (c *Prime) Add(s, t Remainders) Remainders {
	switch {
	case s.Infinite:
		return t
	case t.Infinite:
		return s
	case s.X == t.X && (s.Y+t.Y)%c.P == 0:
		return Remainders{Infinite: true}
	}
	rise, run := t.Y-s.Y, t.X-s.X
	if s == t {
		rise, run = 3*s.X*s.X+c.A, 2*s.Y
	}
	slope := remainder(rise, c.P) * inverse(run, c.P) % c.P
	x := remainder(slope*slope-s.X-t.X, c.P)
	return Remainders{X: x, Y: remainder(slope*(s.X-x)-s.Y, c.P)}
}

// Round are the multiples of s in turn, from s itself to the point at infinity.
func (c *Prime) Round(s Remainders) []Remainders {
	out := []Remainders{s}
	for at := s; !at.Infinite; out = append(out, at) {
		at = c.Add(at, s)
	}
	return out
}
