package attractor

import "testing"

// The hand is where the magnet goes, on a picture that leaves the screen's sides or its
// top and bottom dark, and off the picture it does not take it.
func TestMagnetHandIsAtThePlaceOnThePicture(t *testing.T) {
	for _, c := range []struct {
		x, y, screenWide, screenHigh, wide, high float64
		at                                       [2]float64
		on                                       bool
	}{
		{50, 30, 100, 60, 640, 360, [2]float64{0, 0}, true},
		{100, 30, 100, 60, 1000, 600, [2]float64{100, 0}, true},
		{50, 0, 100, 60, 1000, 600, [2]float64{0, 100}, true},
		{70, 30, 100, 60, 100, 100, [2]float64{67, 0}, true},
		{90, 30, 100, 60, 100, 100, [2]float64{133, 0}, false},
		{50, 5, 100, 100, 200, 100, [2]float64{0, 150}, false},
	} {
		if at, on := MagnetHand(c.x, c.y, c.screenWide, c.screenHigh, c.wide, c.high); at != c.at || on != c.on {
			t.Errorf("at %g, %g it is %v %v, want %v %v", c.x, c.y, at, on, c.at, c.on)
		}
	}
}
