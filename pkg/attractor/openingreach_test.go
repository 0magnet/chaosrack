package attractor

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// inside reports whether f holds p, but for a share of its size.
func inside(f *OpeningFrame, p [3]float64, but float64) bool {
	for a := range 3 {
		room := but*(f.High[a]-f.Low[a]) + 1e-9
		if p[a] < f.Low[a]-room || p[a] > f.High[a]+room {
			return false
		}
	}
	return true
}

func TestTheReachHoldsTheFigure(t *testing.T) {
	g := NewGraphicArtist()
	liss := NewLissajousBeam()
	frameGA, frameLiss := NewOpeningWhole(g.Reach()), NewOpeningWhole(liss.Reach(false))
	for range 1500 {
		g.Drift(2, 1)
		g.Trace(300, func(_ int, x, y, z float64) {
			if !inside(frameGA, [3]float64{x, y, z}, 0.02) {
				t.Fatalf("the Graphic Artist reached %v, out of %v to %v", [3]float64{x, y, z}, frameGA.Low, frameGA.High)
			}
		})
		liss.Advance(2, 1)
		for i := range 300 {
			if x, y, z := liss.At(i, 300); !inside(frameLiss, [3]float64{float64(x), float64(y), float64(z)}, 0.01) {
				t.Fatalf("the Lissajous reached %v, %v, %v", x, y, z)
			}
		}
	}
	if g.phase == 0 {
		t.Error("Reach moved the Graphic Artist")
	}
}

// Hopalong's orbit goes out for as long as it runs, so a cloud is its first
// iterates, and stands still.
func TestHopalongStaysInItsFrame(t *testing.T) {
	const trail = 20_000
	f := NewOpeningMap("hopalong", trail)
	m, _ := dynamics.MapFor("hopalong")
	var o dynamics.Orbits
	o.Ensure("hopalong", m)
	first := o.Next(0, m, trail)
	again := 0
	for range 3 * trail {
		p := o.Next(0, m, trail)
		if !inside(f, p, 0.01) {
			t.Fatalf("the orbit reached %v, out of %v to %v", p, f.Low, f.High)
		}
		if p == first {
			again++
		}
	}
	if again != 3 {
		t.Errorf("the orbit began again %d times, want 3", again)
	}
}
