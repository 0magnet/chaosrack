package rackhost

import "testing"

// Turning a color knob recolors its swatch to the color dialed and its
// Level dial's middle to the pure hue.
func TestAColorKnobRecolorsItsSwatchAndDial(t *testing.T) {
	r := newRack(t)
	set(t, r, "ck-color-top-hue", "120")
	set(t, r, "ck-color-top-lvl", "50")
	var swatch, dial bool
	for _, it := range r.pic.Items {
		switch {
		case it == nil:
		case it.Mark == "swatch color-top":
			swatch = it.Fill != nil && *it.Fill == 0x00ff00
		case it.Mark == "cklevel ck-color-top":
			dial = len(it.Conic) >= 5 && it.Conic[3] == 0x00ff00
		}
	}
	if !swatch || !dial {
		t.Errorf("green: swatch %v, dial %v", swatch, dial)
	}
}
