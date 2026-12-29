package acoustics

import (
	"math"
	"math/bits"
	"math/cmplx"
)

// fftRestEvery is how many butterflies are done between two rests.
const fftRestEvery = 4096

// fftPausing transforms x, a power of two long, in place, calling rest often enough for
// a page to go on drawing. inverse is the transform back, with its 1/n.
func fftPausing(x []complex128, inverse bool, rest func()) {
	n := len(x)
	if n < 2 {
		return
	}
	shift := 64 - bits.TrailingZeros(uint(n))
	for i := range x {
		if j := int(bits.Reverse64(uint64(i)) >> shift); j > i { //nolint:gosec // an index and back
			x[i], x[j] = x[j], x[i]
		}
		if i%fftRestEvery == 0 {
			rest()
		}
	}
	sign := -2 * math.Pi
	if inverse {
		sign = -sign
	}
	turns := make([]complex128, n/2)
	for i := range turns {
		s, c := math.Sincos(sign * float64(i) / float64(n))
		turns[i] = complex(c, s)
		if i%fftRestEvery == 0 {
			rest()
		}
	}
	spent := 0
	for half := 1; half < n; half *= 2 {
		stride := n / (2 * half)
		for from := 0; from < n; from += 2 * half {
			low, high := x[from:from+half], x[from+half:from+2*half]
			for part := 0; part < half; part += fftRestEvery {
				for i := part; i < min(half, part+fftRestEvery); i++ {
					t := high[i] * turns[i*stride]
					low[i], high[i] = low[i]+t, low[i]-t
				}
				if spent += min(half, fftRestEvery); spent >= fftRestEvery {
					spent = 0
					rest()
				}
			}
		}
	}
	if inverse {
		k := complex(1/float64(n), 0)
		for i := range x {
			x[i] *= k
		}
	}
}

// spectraOfPair takes apart bin k of the transform of x + iy, both of them real.
func spectraOfPair(z []complex128, k int) (x, y complex128) {
	a, b := z[k], cmplx.Conj(z[(len(z)-k)%len(z)])
	return (a + b) / 2, (a - b) / 2i
}

// spectrumPairPut puts bin k of the spectra of two real signals, k up to half, in the
// spectrum of x + iy.
func spectrumPairPut(z []complex128, k int, x, y complex128) {
	n := len(z)
	z[k] = x + 1i*y
	if k > 0 && k < n/2 {
		z[n-k] = cmplx.Conj(x) + 1i*cmplx.Conj(y)
	}
}

// powerOfTwoFrom is the smallest power of two that is n or more.
func powerOfTwoFrom(n int) int { return 1 << bits.Len(uint(max(n, 1)-1)) } //nolint:gosec // a length
