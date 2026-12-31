package attractor

import "math"

// TurnBetween is the least turn that takes direction from onto direction to.
func TurnBetween(from, to [3]float64) (m Turn) {
	f, t := unit(from), unit(to)
	v := cross(f, t)
	c := f[0]*t[0] + f[1]*t[1] + f[2]*t[2]
	if c < -1+1e-9 {
		// Opposite: half a turn about any axis square to both.
		p := cross(f, [3]float64{1, 0, 0})
		if p == ([3]float64{}) || math.Abs(f[0]) > 0.9 {
			p = cross(f, [3]float64{0, 1, 0})
		}
		p = unit(p)
		for i := range 3 {
			for j := range 3 {
				m[i][j] = 2 * p[i] * p[j]
				if i == j {
					m[i][j]--
				}
			}
		}
	} else {
		// Rodrigues: I + [v]x + [v]x² / (1 + c).
		k := [3][3]float64{{0, -v[2], v[1]}, {v[2], 0, -v[0]}, {-v[1], v[0], 0}}
		for i := range 3 {
			for j := range 3 {
				kk := 0.0
				for n := range 3 {
					kk += k[i][n] * k[n][j]
				}
				m[i][j] = k[i][j] + kk/(1+c)
				if i == j {
					m[i][j]++
				}
			}
		}
	}
	return m
}

func cross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func unit(v [3]float64) [3]float64 {
	n := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if n == 0 {
		return v
	}
	return [3]float64{v[0] / n, v[1] / n, v[2] / n}
}
