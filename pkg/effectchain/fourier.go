package effectchain

import "math"

// fourier is the fast Fourier transform of size points, a power of two.
type fourier struct {
	size     int
	cos, sin []float64
}

func newFourier(size int) *fourier {
	f := &fourier{size: size, cos: make([]float64, size/2), sin: make([]float64, size/2)}
	for i := range f.cos {
		f.cos[i] = math.Cos(turn * float64(i) / float64(size))
		f.sin[i] = -math.Sin(turn * float64(i) / float64(size))
	}
	return f
}

// transform takes re and im to their spectrum in place. With the two swapped
// it goes back, size times as loud.
func (f *fourier) transform(re, im []float64) {
	j := 0
	for i := 1; i < f.size; i++ {
		bit := f.size / 2
		for j&bit != 0 {
			j -= bit
			bit /= 2
		}
		j += bit
		if i < j {
			re[i], re[j] = re[j], re[i]
			im[i], im[j] = im[j], im[i]
		}
	}
	for half := 1; half < f.size; half *= 2 {
		step := f.size / (2 * half)
		for k := range half {
			c := f.cos[k*step]
			s := f.sin[k*step]
			for i := k; i < f.size; i += 2 * half {
				m := i + half
				x := re[m]*c - im[m]*s
				y := re[m]*s + im[m]*c
				re[m] = re[i] - x
				im[m] = im[i] - y
				re[i] += x
				im[i] += y
			}
		}
	}
}
