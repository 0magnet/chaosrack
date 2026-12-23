package dynamics

import "math"

// stretchings are, at each of the loop's samples, how fast the flow pulls two
// neighbors apart there at most: the largest eigenvalue of the symmetric part
// of its Jacobian, each coordinate measured by the attractor's size in it.
func (l *Loop) stretchings(f Deriv4, dims int) []float64 {
	out := make([]float64, len(l.at))
	for i, p := range l.at {
		var j [4][4]float64
		for k := range dims {
			by := 1e-5 * l.ext[k]
			up, down := p, p
			up[k] += by
			down[k] -= by
			var u, w state4
			u[0], u[1], u[2], u[3] = f(up[0], up[1], up[2], up[3])
			w[0], w[1], w[2], w[3] = f(down[0], down[1], down[2], down[3])
			for r := range dims {
				j[r][k] = (u[r] - w[r]) / (2 * by) * l.ext[k] / l.ext[r]
			}
		}
		var s [4][4]float64
		for r := range dims {
			for k := range dims {
				s[r][k] = (j[r][k] + j[k][r]) / 2
			}
		}
		out[i] = largestEigenvalue(s, dims)
	}
	return out
}

// largestEigenvalue is that of the symmetric n by n matrix a, by Jacobi's
// rotations.
func largestEigenvalue(a [4][4]float64, n int) float64 {
	for range 12 {
		for p := range n {
			for q := p + 1; q < n; q++ {
				if math.Abs(a[p][q]) < 1e-14 {
					continue
				}
				th := (a[q][q] - a[p][p]) / (2 * a[p][q])
				t := math.Copysign(1, th) / (math.Abs(th) + math.Sqrt(th*th+1))
				c := 1 / math.Sqrt(t*t+1)
				s := t * c
				for k := range n {
					x, y := a[k][p], a[k][q]
					a[k][p], a[k][q] = c*x-s*y, s*x+c*y
				}
				for k := range n {
					x, y := a[p][k], a[q][k]
					a[p][k], a[q][k] = c*x-s*y, s*x+c*y
				}
			}
		}
	}
	big := math.Inf(-1)
	for i := range n {
		big = max(big, a[i][i])
	}
	return big
}
