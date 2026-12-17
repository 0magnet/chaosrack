package attractor

import (
	"math"
	"sort"
	"testing"

	"github.com/0magnet/chaosrack/pkg/analysis"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// duffingSection is the default section of the Duffing ring once it holds n
// crossings, oldest first, face on.
func duffingSection(t *testing.T, n int) (s, u []float64) {
	t.Helper()
	p := NewPoincareSection()
	for range 4000 {
		p.Run("duffing", 1, 1)
		if p.Crossings() >= n {
			break
		}
	}
	if p.Crossings() < n {
		t.Fatalf("only %d crossings", p.Crossings())
	}
	for i := range n {
		h := p.log.At(i)
		if math.Abs(float64(h.P[2])) > 1e-4 || h.P[0] <= 0 {
			t.Fatalf("crossing %d at x=%v z=%v is not on the half plane θ = 0", i, h.P[0], h.P[2])
		}
		s, u = append(s, float64(h.S)), append(u, float64(h.T))
	}
	return s, u
}

// The default section is the stroboscopic map: one crossing a forcing period,
// at (R + x(2πk/ω), x′(2πk/ω)).
func TestTheDuffingSectionIsItsStroboscopicMap(t *testing.T) {
	s, u := duffingSection(t, 64)
	w := float64(dynamics.DuffingOmega)
	period := 2 * math.Pi / w
	const perPeriod = 1000
	h := period / perPeriod
	d, a, b, g := float64(dynamics.DuffingDelta), float64(dynamics.DuffingAlpha), float64(dynamics.DuffingBeta), float64(dynamics.DuffingGamma)
	acc := func(x, v, t float64) float64 { return -d*v - a*x - b*x*x*x + g*math.Cos(w*t) }
	x, v, tm := 1.0, 0.0, 0.0
	var strobe [][2]float64
	for k := 1; len(strobe) < 80; k++ {
		for range perPeriod {
			k1x, k1v := v, acc(x, v, tm)
			k2x, k2v := v+h/2*k1v, acc(x+h/2*k1x, v+h/2*k1v, tm+h/2)
			k3x, k3v := v+h/2*k2v, acc(x+h/2*k2x, v+h/2*k2v, tm+h/2)
			k4x, k4v := v+h*k3v, acc(x+h*k3x, v+h*k3v, tm+h)
			x, v = x+h/6*(k1x+2*k2x+2*k3x+k4x), v+h/6*(k1v+2*k2v+2*k3v+k4v)
			tm += h
		}
		// The section starts recording after its 4000-step run-in.
		if tm > float64(sectTransient)*float64(dynamics.DuffingDT) {
			strobe = append(strobe, [2]float64{x, v})
		}
	}
	for i := range 4 {
		if math.Abs(s[i]-dynamics.DuffingRing-strobe[i][0]) > 1e-2 || math.Abs(u[i]-strobe[i][1]) > 1e-2 {
			t.Errorf("crossing %d is x=%.4f v=%.4f, the stroboscopic sample x=%.4f v=%.4f",
				i, s[i]-dynamics.DuffingRing, u[i], strobe[i][0], strobe[i][1])
		}
	}
}

// The section at the defaults is the strange attractor: over both wells,
// never repeating, stretching (λ > 0, which a closed invariant loop is not),
// and folded into layers that a line across it meets again and again.
func TestTheDuffingSectionIsAStrangeAttractor(t *testing.T) {
	const n = 8000
	s, u := duffingSection(t, n)
	left, right := 0, 0
	seen := map[[2]int64]bool{}
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := range s {
		if s[i] < dynamics.DuffingRing {
			left++
		} else {
			right++
		}
		seen[[2]int64{int64(math.Round(s[i] * 1e6)), int64(math.Round(u[i] * 1e6))}] = true
		lo, hi = min(lo, s[i]), max(hi, s[i])
	}
	if left < n/10 || right < n/10 {
		t.Errorf("the section sits in one well: %d left, %d right", left, right)
	}
	if len(seen) < n*99/100 {
		t.Errorf("only %d distinct points of %d: a periodic orbit", len(seen), n)
	}
	if r := analysis.LyapunovFor("duffing"); r.Verdict != "chaotic" {
		t.Errorf("λ = %.4f reads %q", r.Lambda, r.Verdict)
	}
	most := 0
	for x0 := lo; x0 < hi; x0 += 0.05 {
		var us []float64
		for i := range s {
			if math.Abs(s[i]-x0) < 0.03 {
				us = append(us, u[i])
			}
		}
		sort.Float64s(us)
		layers := 0
		for i := range us {
			if i == 0 || us[i]-us[i-1] > 0.02 {
				layers++
			}
		}
		most = max(most, layers)
	}
	if most < 5 {
		t.Errorf("a line across the section meets at most %d layers: no folded structure", most)
	}
}
