package outline

import (
	"math"
	"math/bits"
	"math/cmplx"
)

// sampledHarmonics has to be the first harmonics of points, taken at even times, by
// Bluestein's chirp: IEEE Trans. Audio Electroacoust. 18(4), 1970, p. 451. One by one,
// those of a map's long cycle held a frame up.
func sampledHarmonics(to [][3]complex128, points []Point) {
	n, count := len(points), len(to)
	if n == 0 || count == 0 {
		return
	}
	// chirps are half a turn times i squared over n, whole turns left out first.
	chirps := make([]complex128, n+count)
	for i := range chirps {
		chirps[i] = cmplx.Rect(1, -math.Pi*float64(i*i%(2*n))/float64(n))
	}
	size := 1 << bits.Len(uint(n+2*count))
	t := newTransform(size)
	kernel := make([]complex128, size)
	for i, c := range chirps {
		kernel[(size-i)%size] = cmplx.Conj(c)
	}
	for k := range count + 1 {
		kernel[k] = cmplx.Conj(chirps[k])
	}
	t.run(kernel)
	flat := true
	for _, p := range points {
		flat = flat && p[2] == 0
	}
	line := make([]complex128, size)
	scale := complex(1/float64(n)/float64(size), 0)
	// X and Y go through together, as one number's two parts.
	for axis := 0; axis < 2 && (axis == 0 || !flat); axis++ {
		clear(line)
		for i, p := range points {
			at := complex(p[0], p[1])
			if axis == 1 {
				at = complex(p[2], 0)
			}
			line[i] = chirps[i] * at
		}
		t.run(line)
		for i := range line {
			line[i] = cmplx.Conj(line[i] * kernel[i]) // and so the next goes back
		}
		t.run(line)
		for k := range to {
			chirp := chirps[k+1] * scale
			up, down := cmplx.Conj(line[k+1])*chirp, line[size-k-1]*cmplx.Conj(chirp)
			to[k][2*axis] = up + down
			if axis == 0 {
				to[k][1] = (up - down) * -1i
			}
		}
	}
}

// transform is the fast Fourier transform of as many places as twice its turns, a power of two.
type transform struct{ turns []complex128 }

func newTransform(size int) transform {
	t := transform{turns: make([]complex128, size/2)}
	for i := range t.turns {
		t.turns[i] = cmplx.Rect(1, -2*math.Pi*float64(i)/float64(size))
	}
	return t
}

// run takes line to its spectrum in place.
func (t transform) run(line []complex128) {
	size := len(line)
	for i, j := 1, 0; i < size; i++ {
		bit := size / 2
		for ; j&bit != 0; bit /= 2 {
			j -= bit
		}
		if j += bit; i < j {
			line[i], line[j] = line[j], line[i]
		}
	}
	for half := 1; half < size; half *= 2 {
		step := size / (2 * half)
		for from := 0; from < size; from += 2 * half {
			low, high := line[from:from+half], line[from+half:from+2*half]
			for k := range low {
				x := high[k] * t.turns[k*step]
				low[k], high[k] = low[k]+x, low[k]-x
			}
		}
	}
}
