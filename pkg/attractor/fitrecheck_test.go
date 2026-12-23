package attractor

import "testing"

// Lorenz chosen at ρ 22 has its camera fitted to a trail collapsed onto a
// fixed point, about 1 across; at ρ 28 the butterfly reaches about 25.
func TestFitOutgrown(t *testing.T) {
	cases := []struct {
		name                    string
		extent, fitExtent, zoom float32
		want                    bool
	}{
		{"collapsed fit, butterfly now", 25, 1, 0, true},
		{"a figure that breathes", 30, 25, 0, false},
		{"just past the margin", 50.5, 25, 0, true},
		{"zoom turned by hand", 25, 1, 10, false},
		{"not fitted yet", 25, 0, 0, false},
		{"figure shrank", 1, 25, 0, false},
	}
	for _, c := range cases {
		if got := fitOutgrown(c.extent, c.fitExtent, c.zoom); got != c.want {
			t.Errorf("%s: fitOutgrown(%g, %g, %g) = %v, want %v", c.name, c.extent, c.fitExtent, c.zoom, got, c.want)
		}
	}
}

// Turning a constant far enough for the orbit to run off, and back, brings
// the camera back, and turning it so the figure shrinks leaves it.
func TestTheFitComesBackWithTheFigure(t *testing.T) {
	var g fitGrown
	fit := float32(20)
	for _, step := range []struct{ extent, want float32 }{
		{18, 0}, {5, 0}, {900, 900}, {4000, 4000}, {500, 500}, {22, 22}, {3, 20}, {1, 0}, {21, 0},
	} {
		got := g.next(step.extent, fit, 0)
		if got != step.want {
			t.Fatalf("a figure that reaches %g on a fit to %g: %g, want %g", step.extent, fit, got, step.want)
		}
		if got > 0 {
			fit = got
		}
	}
	g.next(900, fit, 0)
	if g.next(5, 40, 0) != 0 {
		t.Error("a camera fitted since by something else was moved")
	}
}
