package attractor

import "testing"

func TestMixGainText(t *testing.T) {
	for gain, want := range map[float64]string{0: "off", 1: "all of it", -1: "all of it, upside down", 0.5: "50% of it", -0.05: "5% of it, upside down"} {
		if got := MixGainText(gain); got != want {
			t.Errorf("%g reads %q, not %q", gain, got, want)
		}
	}
}
