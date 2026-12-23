// Package zetapath is the Riemann zeta function along a line up the complex
// plane, as the path of a beam that goes through the middle at every zero.
package zetapath

import (
	"math"
	"math/cmplx"
)

const (
	// HeightMax is how high up the line a value can be asked for.
	HeightMax = 1060
	// ErrorMax is how far a value may be off, for a real part from 0 to 1.5 and
	// a height from 0 to HeightMax. The sum's own error is bounded by a tenth of
	// it (sumError), and the rest is left to rounding.
	ErrorMax = 1e-9
	// sumCorrections is how many of the sum's correction terms are taken.
	sumCorrections = 20
)

// sumFactors are the correction terms' factors, the Bernoulli number of 2k over
// the factorial of 2k, for k from 1. By Euler that is twice the function's own
// value at 2k over 2 pi to the 2k, the signs taking turns.
var sumFactors = func() (out [sumCorrections + 1]float64) {
	sign, power := 2.0, 1.0
	for i := range out {
		power *= 4 * math.Pi * math.Pi
		value := 0.0
		switch i {
		case 0:
			value = math.Pi * math.Pi / 6
		case 1:
			value = math.Pow(math.Pi, 4) / 90
		default:
			for n := 1000; n > 0; n-- {
				value += math.Pow(float64(n), -2*float64(i+1))
			}
		}
		out[i] = sign * value / power
		sign = -sign
	}
	return out
}()

// sumLength is how many terms are added up for heights up to t.
func sumLength(t float64) int { return 14 + int(0.35*math.Abs(t)) }

// sumRest is what the first length-1 terms at s leave out: half of the next, the
// integral of the rest, and the Euler-Maclaurin corrections, whose last is the
// first one not taken (H. M. Edwards, Riemann's Zeta Function, section 6.4).
func sumRest(s complex128, length int) (rest, untaken complex128) {
	n := float64(length)
	next := cmplx.Exp(-s * complex(math.Log(n), 0))
	rest = next*complex(n, 0)/(s-1) + next/2
	term := next * s / complex(n, 0)
	for k := range sumCorrections {
		rest += complex(sumFactors[k], 0) * term
		j := float64(2 * k)
		term *= (s + complex(j+1, 0)) * (s + complex(j+2, 0)) / complex(n*n, 0)
	}
	return rest, complex(sumFactors[sumCorrections], 0) * term
}

// sumError is the most the sum at s can be off, rounding aside: the first
// correction not taken, times |s+2K+1| over its real part (Edwards, section
// 6.4, after Backlund).
func sumError(s complex128, length int) float64 {
	_, untaken := sumRest(s, length)
	after := s + complex(2*sumCorrections+1, 0)
	return cmplx.Abs(untaken) * cmplx.Abs(after) / real(after)
}

// Zeta is the function's value at sigma+it, to ErrorMax. At 1 it has none.
func Zeta(sigma, t float64) complex128 {
	return zetaAlong(nil, sigma, t, 0, 1, nil)[0]
}

// zetaAlong is the value at count heights from t on, a step apart, and then at
// the heights of also, which are among them, in out's room. Each term of the
// sum only turns from one height to the next.
func zetaAlong(out []complex128, sigma, t, step float64, count int, also []float64) []complex128 {
	if cap(out) < count+len(also) {
		out = make([]complex128, count+len(also))
	}
	out = out[:count+len(also)]
	length := sumLength(t + step*float64(count-1))
	for i := range out {
		at := t + step*float64(i)
		if i >= count {
			at = also[i-count]
		}
		out[i], _ = sumRest(complex(sigma, at), length)
	}
	for n := 1; n < length; n++ {
		log := math.Log(float64(n))
		size := math.Exp(-sigma * log)
		sin, cos := math.Sincos(t * log)
		x, y := size*cos, -size*sin
		sin, cos = math.Sincos(step * log)
		for i := range out[:count] {
			out[i] += complex(x, y)
			x, y = x*cos+y*sin, y*cos-x*sin
		}
		for i, at := range also {
			sin, cos := math.Sincos(at * log)
			out[count+i] += complex(size*cos, -size*sin)
		}
	}
	return out
}

// ZerosWithin are the heights of the zeros on the line of real part one half
// from low to high.
func ZerosWithin(low, high float64) []float64 {
	from := 0
	for from < len(zeros) && zeros[from] < low {
		from++
	}
	to := from
	for to < len(zeros) && zeros[to] <= high {
		to++
	}
	return zeros[from:to:to]
}
