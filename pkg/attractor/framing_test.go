package attractor

import "testing"

func TestALinksFigureIsFittedForItself(t *testing.T) {
	for _, c := range []struct {
		name                    string
		extent, fitExtent, zoom float32
		want                    bool
	}{
		{"Lorenz at rho 28, fitted at 22", 44, 3, 0, true},
		{"about as large as it was fitted", 44, 40, 0, false},
		{"zoomed by hand", 44, 3, 5, false},
		{"not fitted yet", 44, 0, 0, false},
	} {
		if got := fitOutgrown(c.extent, c.fitExtent, c.zoom); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
