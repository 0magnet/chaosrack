package dynamics

import (
	"math"
	"testing"
)

// duffingTextbook is x″ + δx′ + αx + βx³ = γ cos ωt stepped by RK4 in (x, v)
// with t carried exactly, the form the ring's field must agree with.
func duffingTextbook(x, v, t, h float64) (float64, float64) {
	d, a, b, g, w := float64(DuffingDelta), float64(DuffingAlpha), float64(DuffingBeta), float64(DuffingGamma), float64(DuffingOmega)
	acc := func(x, v, t float64) float64 { return -d*v - a*x - b*x*x*x + g*math.Cos(w*t) }
	k1x, k1v := v, acc(x, v, t)
	k2x, k2v := v+h/2*k1v, acc(x+h/2*k1x, v+h/2*k1v, t+h/2)
	k3x, k3v := v+h/2*k2v, acc(x+h/2*k2x, v+h/2*k2v, t+h/2)
	k4x, k4v := v+h*k3v, acc(x+h*k3x, v+h*k3v, t+h)
	return x + h/6*(k1x+2*k2x+2*k3x+k4x), v + h/6*(k1v+2*k2v+2*k3v+k4v)
}

func TestDuffingRingIsTheTextbookOscillator(t *testing.T) {
	h := float64(DuffingDT)
	px, py, pz := float64(DuffingRing+1), 0.0, 0.0
	x, v := 1.0, 0.0
	for i := range int(20 / h) {
		px, py, pz = RK4(duffingDeriv, h, px, py, pz)
		x, v = duffingTextbook(x, v, float64(i)*h, h)
	}
	r, theta := math.Hypot(px, pz), math.Atan2(pz, px)
	wantTheta := math.Remainder(float64(DuffingOmega)*20, 2*math.Pi)
	if math.Abs(r-DuffingRing-x) > 1e-4 || math.Abs(py-v) > 1e-4 || math.Abs(math.Remainder(theta-wantTheta, 2*math.Pi)) > 1e-4 {
		t.Errorf("at t=20 the ring holds x=%.8f v=%.8f θ=%.8f, the textbook x=%.8f v=%.8f θ=%.8f",
			r-DuffingRing, py, theta, x, v, wantTheta)
	}
}

func TestDuffingStaysOnItsRingAtTheDefaults(t *testing.T) {
	h := float64(DuffingDT)
	px, py, pz := float64(DuffingRing+1), 0.0, 0.0
	wells := [2]bool{}
	for i := range int(20000 / h) {
		px, py, pz = RK4(duffingDeriv, h, px, py, pz)
		x := math.Hypot(px, pz) - DuffingRing
		if !(math.Abs(x) < 3 && math.Abs(py) < 3) {
			t.Fatalf("left the double well at t=%.1f: x=%v v=%v", float64(i)*h, x, py)
		}
		if x > 0 {
			wells[1] = true
		} else {
			wells[0] = true
		}
	}
	if !wells[0] || !wells[1] {
		t.Errorf("visited only one well: %v", wells)
	}
}
