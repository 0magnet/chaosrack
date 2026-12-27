package rackhost

import "testing"

// With CAM off Rutt-Etra scans the test picture, so it draws something,
// and in the picture's own colors the bars are not all one hue.
func TestRuttEtraDrawsTheTestPictureWithCAMOff(t *testing.T) {
	r := newRack(t)
	if err := r.Set(r.modelControl(), "ruttetra"); err != nil {
		t.Fatal(err)
	}
	if err := r.Set("gradient-source", "14"); err != nil {
		t.Fatal(err)
	}
	m, err := r.Scene(160, 90, 1)
	if err != nil {
		t.Fatal(err)
	}
	var lit, green, blue int
	for i := 0; i+2 < len(m.Px); i += 3 {
		px := m.Px[i : i+3]
		if px[0] < 40 && px[1] < 40 && px[2] < 40 {
			continue
		}
		lit++
		if px[1] > 150 && px[0] < 100 {
			green++
		}
		if px[2] > 150 && px[0] < 100 && px[1] < 100 {
			blue++
		}
	}
	if lit == 0 || green == 0 || blue == 0 {
		t.Fatalf("%d pixels lit, %d green, %d blue", lit, green, blue)
	}
}
