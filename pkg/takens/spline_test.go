package takens

import (
	"math"
	"math/rand/v2"
	"testing"
)

// Every vertex is where the curve's formula has it, and the last one is there.
func TestSplineIsTheCatmullRomCurve(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // points for a test
	for _, n := range []int{2, 3, 50} {
		points := make([][3]float32, n)
		for i := range points {
			for c := range points[i] {
				points[i][c] = 2*r.Float32() - 1
			}
		}
		at := func(k int) [3]float32 { return points[min(max(k, 0), n-1)] }
		for _, smooth := range []int{1, 4, 8} {
			nv := Verts(n, smooth)
			got := make([]float32, 4*nv)
			Spline(got, points, smooth, 3)
			for m := range nv {
				i, f := m/smooth, float32(m%smooth)/float32(smooth)
				q0, q1, q2, q3 := at(i-1), at(i), at(i+1), at(i+2)
				want := [4]float32{3: float32(m) / float32(nv-1)}
				for c := range 3 {
					p0, p1, p2, p3 := q0[c], q1[c], q2[c], q3[c]
					want[c] = 0.5 * (2*p1 + (-p0+p2)*f + (2*p0-5*p1+4*p2-p3)*f*f + (-p0+3*p1-3*p2+p3)*f*f*f) * 3
				}
				for c := range want {
					if d := math.Abs(float64(got[4*m+c] - want[c])); d > 2e-6 {
						t.Fatalf("%d points by %d: vertex %d's %d is %v, want %v", n, smooth, m, c, got[4*m+c], want[c])
					}
				}
			}
		}
	}
}
