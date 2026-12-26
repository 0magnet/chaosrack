package soapfilm

import (
	"math"
	"math/cmplx"
)

// costaE1 is e₁ of the lattice with periods 1 and i: Γ(1/4)⁴/8π.
var costaE1 = math.Pow(math.Gamma(0.25), 4) / (8 * math.Pi)

// weierstrass are ζ and ℘ of the lattice with periods 1 and i, as their Fourier
// series (DLMF 23.8.1 and 23.8.2), for w no more than 0.6 from the real line.
func weierstrass(w complex128) (zeta, p complex128) {
	turn := cmplx.Exp(2i * math.Pi * w)
	back := 1 / turn
	cot := 1i * (turn + 1) / (turn - 1)
	zeta, p = math.Pi*(w+cot), math.Pi*(-1+math.Pi*(1+cot*cot))
	up, down := complex128(1), complex128(1)
	for n := 1.0; n < 9; n++ {
		up, down = up*turn, down*back
		q := math.Exp(-2 * math.Pi * n)
		zeta -= complex(0, 2*math.Pi*q/(1-q)) * (up - down)
		p -= complex(4*math.Pi*math.Pi*n*q/(1-q), 0) * (up + down)
	}
	return zeta, p
}

// costaPiece is a quarter of the surface: the square of the lattice's cell with
// the halves right and up of it, as 0 or 1. On it the logarithm has one value.
func costaPiece(right, up int) piece {
	side := -1.0 // which side of the real line the logarithm's argument is on
	if right != up {
		side = 1
	}
	middle := complex(0.5, 0.5)
	return piece{
		place: func(u, v, _ float64) complex128 {
			// Closer together toward the corners, where the surface runs away.
			ends := func(t float64) float64 { return t - 0.13*math.Sin(2*math.Pi*t) }
			return complex((float64(right)+ends(u))/2, (float64(up)+ends(v))/2)
		},
		at:    func(w complex128) [3]complex128 { return costaAt(w, side) },
		hinge: middle,
	}
}

func costaAt(w complex128, side float64) [3]complex128 {
	// The surface has no point at the corners but the middle one.
	for _, hole := range []complex128{0, 1, 1i, 1 + 1i, 0.5, 0.5i, 0.5 + 1i, 1 + 0.5i} {
		if cmplx.Abs(w-hole) < 1e-6 {
			w += complex(1e-4, 1e-4)
		}
	}
	// ζ and ℘ of 1 and i less, where the series is best.
	turns := complex(math.Round(real(w)), math.Round(imag(w)))
	zeta, p := weierstrass(w - turns)
	zeta += math.Pi * cmplx.Conj(turns)
	right, _ := weierstrass(w - 0.5)
	up, _ := weierstrass(w - 0.5i)
	if imag(w) > 0.5 {
		right, _ = weierstrass(w - 0.5 - 1i)
		right -= math.Pi * 1i
	}
	k := complex(math.Pi/(2*costaE1), 0)
	c := complex(math.Pi*math.Pi/(4*costaE1), 0)
	e := complex(costaE1, 0)
	log := cmplx.Log((p - e) / (p + e))
	log = complex(real(log), side*math.Abs(imag(log)))
	return [3]complex128{
		(math.Pi*w - zeta + c + k*(right-up)) / 2,
		(-1i*math.Pi*w - 1i*zeta + c - 1i*k*(right-up)) / 2,
		complex(math.Sqrt(2*math.Pi)/4, 0) * log,
	}
}
