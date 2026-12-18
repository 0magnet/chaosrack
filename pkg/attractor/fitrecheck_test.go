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
