package dynamics

import "math"

// sinFast and cosFast are math.Sin and math.Cos, bit for bit, for a flow's
// field to call each step. They are Go's own algorithm (math/sin.go, from
// the Cephes library) without its checks for zero, NaN and infinity and
// without its reduction past 2^29, which a flow on screen never reaches; any
// such x goes to math.Sin and math.Cos. Under js/wasm, where Go's math is
// software, they take about 20 ns to math.Sin's 28.

// trigFastLimit is where math/trig_reduce.go's reduceThreshold begins.
const trigFastLimit = 1 << 29

// Pi/4 in three parts, and the polynomials, as math/sin.go has them.
const (
	trigPi4A = 7.85398125648498535156e-1
	trigPi4B = 3.77489470793079817668e-8
	trigPi4C = 2.69515142907905952645e-15
)

// trigOctant is |x| less the nearest even multiple of Pi/4, and that
// multiple's octant mod 8.
func trigOctant(ax float64) (z float64, j uint64) {
	j = uint64(ax * (4 / math.Pi))
	y := float64(j)
	if j&1 == 1 {
		j++
		y++
	}
	return ((ax - y*trigPi4A) - y*trigPi4B) - y*trigPi4C, j & 7
}

func trigSinPoly(z, zz float64) float64 {
	return z + z*zz*((((((1.58962301576546568060e-10*zz)+-2.50507477628578072866e-8)*zz+2.75573136213857245213e-6)*zz+-1.98412698295895385996e-4)*zz+8.33333333332211858878e-3)*zz+-1.66666666666666307295e-1)
}

func trigCosPoly(zz float64) float64 {
	return 1.0 - 0.5*zz + zz*zz*((((((-1.13585365213876817300e-11*zz)+2.08757008419747316778e-9)*zz+-2.75573141792967388112e-7)*zz+2.48015872888517045348e-5)*zz+-1.38888888888730564116e-3)*zz+4.16666666666665929218e-2)
}

func sinFast(x float64) float64 {
	ax := math.Abs(x)
	if !(ax > 0 && ax < trigFastLimit) {
		return math.Sin(x)
	}
	sign := x < 0
	z, j := trigOctant(ax)
	if j > 3 {
		sign = !sign
		j -= 4
	}
	zz := z * z
	var y float64
	if j == 1 || j == 2 {
		y = trigCosPoly(zz)
	} else {
		y = trigSinPoly(z, zz)
	}
	if sign {
		return -y
	}
	return y
}

func cosFast(x float64) float64 {
	ax := math.Abs(x)
	if !(ax < trigFastLimit) {
		return math.Cos(x)
	}
	z, j := trigOctant(ax)
	sign := false
	if j > 3 {
		j -= 4
		sign = !sign
	}
	if j > 1 {
		sign = !sign
	}
	zz := z * z
	var y float64
	if j == 1 || j == 2 {
		y = trigSinPoly(z, zz)
	} else {
		y = trigCosPoly(zz)
	}
	if sign {
		return -y
	}
	return y
}
