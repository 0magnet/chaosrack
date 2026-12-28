package basin

import (
	"math"
	"math/cmplx"
)

// The systems of the Escape Map: rules for one complex number z that have
// nothing to settle in, and are drawn by how soon a point goes away for good.
// z is a State's first two numbers and the rule's constant c its last two.

// escapeRule is one step of z under a rule with the constant c.
type escapeRule func(z, c complex128) (complex128, complex128)

func (r escapeRule) Tick(v *State) {
	z, c := r(complex(v[0], v[1]), complex(v[2], v[3]))
	*v = State{real(z), imag(z), real(c), imag(c)}
}

func (r escapeRule) Trace(v *State, visit func(State)) {
	r.Tick(v)
	visit(*v)
}

// escapes is a system of the Escape Map: its Julia set's constant, the z its
// Mandelbrot set starts at, the map's middle and half its side, and how far away
// a point is gone. julia is where its slice knob stands in the middle.
func escapes(name string, a, b, from, mid, half, far, julia float64, rule escapeRule) System {
	return System{
		Name: name, Escapes: true, From: from,
		A: Constant{Name: "a", Low: -2, Mid: a, High: 2}, B: Constant{Name: "b", Low: -2, Mid: b, High: 2},
		Slice: Constant{Name: "julia", Low: julia - 1, Mid: julia, High: julia + 1},
		MidX:  mid, Half: half, Size: State{1, 1}, TickTime: 1, Ticks: 300, Shown: 200, Pace: 2640, Far: far, Steps: true,
		Law: func(_, _, _ float64) Law { return rule },
	}
}

// escapeStart is a point p of the map as a start. At julia 0 it is c, for the
// Mandelbrot set, and at 1 it is z, for the Julia set of a and b.
func (s *System) escapeStart(x, y, a, b, julia float64) State {
	return State{julia*x + (1-julia)*s.From, julia * y, (1-julia)*x + julia*a, (1-julia)*y + julia*b}
}

func square(z complex128) complex128 { return z * z }

func squareOf(z complex128) float64 { return real(z)*real(z) + imag(z)*imag(z) }

// stillNear is how near to rest a point is, squared, that is drawn by how soon it
// came to rest, and wentAway where it is put to be counted as gone.
const (
	stillNear = 1e-8
	wentAway  = 1e6
)

// escapeSystems are in the order of the Escape Map's TYPE knob. The formulas are
// those of Paul Bourke's and Meier's pages.
func escapeSystems() []System {
	return []System{
		escapes("mandelbrot", -0.8, 0.156, 0, -0.6, 1.5, 10, 0, func(z, c complex128) (complex128, complex128) { return z*z + c, c }),
		escapes("cubic", 0.3, 0.7, 0, 0, 1.5, 10, 0, func(z, c complex128) (complex128, complex128) { return z*z*z + c, c }),
		escapes("ship", -0.4, -1, 0, -0.5, 1.8, 10, 0, func(z, c complex128) (complex128, complex128) {
			return square(complex(math.Abs(real(z)), math.Abs(imag(z)))) + c, c
		}),
		escapes("celtic", -0.8, 0.2, 0, -0.5, 1.8, 10, 0, func(z, c complex128) (complex128, complex128) {
			z *= z
			return complex(math.Abs(real(z)), imag(z)) + c, c
		}),
		escapes("tricorn", 0.1, 0.4, 0, -0.2, 2, 10, 0, func(z, c complex128) (complex128, complex128) { return square(cmplx.Conj(z)) + c, c }),
		escapes("spider", -0.6, 0.2, 0, -0.7, 1.8, 10, 0, func(z, c complex128) (complex128, complex128) {
			z = z*z + c
			return z, c/2 + z
		}),
		escapes("magnet", 1.2, 1.3, 0, 1.3, 2.2, 100, 0, func(z, c complex128) (complex128, complex128) {
			return square((z*z + c - 1) / (2*z + c - 2)), c
		}),
		escapes("lambda", 0.8, 0.6, 0.5, 1, 3.1, 100, 0, func(z, c complex128) (complex128, complex128) { return c * z * (1 - z), c }),
		escapes("sine", 1, 0.4, math.Pi/2, 0, 3, 50, 1, func(z, c complex128) (complex128, complex128) { return c * cmplx.Sin(z), c }),
		escapes("rings", -0.0625, 0, 0, 0, 1.3, 10, 1, func(z, c complex128) (complex128, complex128) {
			if z == 0 { // its critical points, where its Mandelbrot set starts, go here
				return 2 * cmplx.Sqrt(c), c
			}
			z *= z
			return z + c/z, c
		}),
		escapes("glynn", -0.2, 0, 0, 0, 1.2, 10, 1, func(z, c complex128) (complex128, complex128) { return z*cmplx.Sqrt(z) + c, c }),
		phoenix(),
		escapes("buffalo", -1.2, 0.2, 0, -0.5, 1.8, 10, 0, func(z, c complex128) (complex128, complex128) {
			z *= z
			return complex(math.Abs(real(z)), math.Abs(imag(z))) + c, c
		}),
		escapes("magnetsquare", 1.2, 1.3, 0, 1.2, 2.2, 100, 0, func(z, c complex128) (complex128, complex128) {
			both := (c - 1) * (c - 2)
			if z = square((z*(z*z+3*(c-1)) + both) / (3*z*(z+c-2) + both + 1)); squareOf(z-1) < stillNear {
				return wentAway, c // 1 is a place of rest as far away is
			}
			return z, c
		}),
		escapes("nova", -0.3, 0.1, 1, -0.3, 1, 1e3, 0, func(z, c complex128) (complex128, complex128) {
			to := z - (z-1/(z*z))/3 + c
			if squareOf(to-z) < stillNear {
				return wentAway, c // it is drawn by how soon it comes to rest
			}
			return to, c
		}),
		escapes("collatz", 0, 0, 0, -0.1, 1, 100, 1, func(z, c complex128) (complex128, complex128) {
			return (2+7*z-(2+5*z)*cmplx.Cos(math.Pi*z))/4 + c, c
		}),
		escapes("drop", -1.3, -0.2, 0, 1.3, 2.7, 10, 0, func(z, c complex128) (complex128, complex128) { return z*z + 1/c, c }),
		escapes("ringlets", -0.2, 0, 0, 0, 1.4, 10, 1, func(z, c complex128) (complex128, complex128) {
			if z == 0 { // as for the rings
				z = cmplx.Pow(c/2, 1.0/3)
			}
			return z*z + c/z, c
		}),
		escapes("twin", 1.25, 0, 0, 0, 2.4, 100, 1, func(z, c complex128) (complex128, complex128) {
			if z == 0 {
				z = cmplx.Sqrt(c / (3 * (c - 1)))
			}
			return z * (c + (1-c)*z*z), c
		}),
		escapes("root", -1, 0, 0, 0, 1.7, 10, 1, func(z, c complex128) (complex128, complex128) {
			if z *= z; real(z) < 0 {
				z = -z
			}
			return z + c, c
		}),
	}
}

// phoenix is z' = z² + a + b times the z before, S. Ushiki's of 1988, whose z
// before is kept where the others have c. It is seen lying on its side in the
// books, and stands here.
func phoenix() System {
	s := escapes("phoenix", 0.56667, -0.5, 0, 0, 1.4, 10, 1, nil)
	s.Slice = Constant{}
	s.Law = func(a, b, _ float64) Law {
		return escapeRule(func(z, before complex128) (complex128, complex128) {
			return z*z + complex(a, 0) + complex(b, 0)*before, z
		})
	}
	s.Start = func(x, y, _ float64) State { return State{y, x} }
	return s
}

// EscapeFirst is the number of the Escape Map's first in Systems.
var EscapeFirst = func() int {
	for i := range Systems {
		if Systems[i].Escapes {
			return i
		}
	}
	return len(Systems)
}()

// escapeHue is a point's place along the colors, 0 to 1 and back, for the ticks
// it took to go.
func escapeHue(ticks float64) float64 {
	p := math.Mod(0.45*math.Log2(1+ticks), 2)
	return min(p, 2-p)
}
