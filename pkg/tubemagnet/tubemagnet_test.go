package tubemagnet

import (
	"math"
	"testing"
)

// summed is what a pole does to a beam by the field itself, in small steps of its way.
func summed(p Pole, x, y float64) (dx, dy float64) {
	const steps = 200000
	x, y = x-p.X, y-p.Y
	for i := range steps {
		way := (float64(i) + 0.5) * wayLong / steps
		r := math.Sqrt(x*x + y*y + (p.Distance+way)*(p.Distance+way))
		k := p.Strength * way / (r * r * r) * wayLong / steps
		dx, dy = dx+k*y, dy-k*x
	}
	return dx, dy
}

func TestAPoleThrowsAsItsFieldDoes(t *testing.T) {
	for _, p := range []Pole{{0, 0, 0.3, 1}, {0.4, -0.2, 0.05, -2}, {0, 0, 1.3, 0.5}} {
		for _, at := range [][2]float64{{0.02, 0}, {0.3, 0.1}, {-1, 0.8}, {1.7, -1}} {
			gx, gy := p.push(at[0], at[1])
			wx, wy := summed(p, at[0], at[1])
			if math.Hypot(gx-wx, gy-wy) > 1e-3*(1+math.Hypot(wx, wy)) {
				t.Errorf("%v at %v: thrown by %.5f, %.5f, and by its field by %.5f, %.5f", p, at, gx, gy, wx, wy)
			}
		}
	}
}

func TestTheMagnet(t *testing.T) {
	north := Magnet{Strength: 0.5, Distance: 0.3}
	// Right of a north pole the beam goes down: the picture turns clockwise.
	if dx, dy := Thrown(north.Poles(), 0.4, 0); math.Abs(dx) > 1e-9 || dy >= 0 {
		t.Errorf("a north pole throws the beam at its right by %g, %g", dx, dy)
	}
	south := north
	south.Strength = -0.5
	ax, ay := Thrown(north.Poles(), 0.3, 0.2)
	bx, by := Thrown(south.Poles(), 0.3, 0.2)
	if math.Abs(ax+bx)+math.Abs(ay+by) > 1e-12 {
		t.Errorf("north throws by %g, %g and south by %g, %g", ax, ay, bx, by)
	}
	// Farther off it does less, and lying down it throws the beam under its middle square
	// to itself.
	off := north
	off.Distance = 0.9
	if _, y := Thrown(off.Poles(), 0.4, 0); y >= 0 || y < thrownUp(north, 0.4, 0) {
		t.Errorf("at 0.9 it throws by %g", y)
	}
	lying := Magnet{Strength: 1, Distance: 0.3, Tilt: math.Pi / 2}
	if dx, dy := Thrown(lying.Poles(), 0, 0); math.Abs(dx) > 1e-9 || dy < 0.1 {
		t.Errorf("lying it throws the beam under it by %g, %g", dx, dy)
	}
}

// thrownUp is how far up m throws the beam at x and y.
func thrownUp(m Magnet, x, y float64) float64 {
	_, dy := Thrown(m.Poles(), x, y)
	return dy
}
