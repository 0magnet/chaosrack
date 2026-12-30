package outline

import (
	"math"
	"math/cmplx"
	"testing"
)

// TestSampledHarmonicsAreTheSums holds the fast way to the plain sums.
func TestSampledHarmonicsAreTheSums(t *testing.T) {
	for _, n := range []int{3, 7, 64, 200, 515, 2575} {
		points := make([]Point, n)
		for i := range points {
			at := float64(i) / float64(n)
			points[i] = Point{math.Sin(9*at) + at, math.Mod(7*at, 1), math.Cos(40 * at * at)}
		}
		c := CycleSampled(points)
		for k, h := range c.Harmonics {
			var want [3]complex128
			for i, p := range points {
				turn := cmplx.Rect(2/float64(n), -2*math.Pi*float64((k+1)*i%n)/float64(n))
				for a, x := range p {
					want[a] += turn * complex(x, 0)
				}
			}
			for a := range h {
				if cmplx.Abs(h[a]-want[a]) > 1e-12 {
					t.Fatalf("%d points, harmonic %d, axis %d: %v, want %v", n, k+1, a, h[a], want[a])
				}
			}
		}
	}
}

func BenchmarkCycleSampledOfAMap(b *testing.B) {
	points := make([]Point, 16500)
	for i := range points {
		points[i] = Point{math.Sin(float64(i)), math.Cos(float64(i) / 3), 0}
	}
	for b.Loop() {
		CycleSampled(points)
	}
}
