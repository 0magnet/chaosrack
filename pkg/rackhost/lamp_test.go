package rackhost

import "testing"

func TestAPinsTooltipSaysItsGainNow(t *testing.T) {
	const at = "10.1.1 · GEN 1 → SPK L: off — press to let all of it through"
	if got, want := pinTitle(at, -0.5), "10.1.1 · GEN 1 → SPK L: 50% of it, upside down — press to let all of it through"; got != want {
		t.Errorf("%q, not %q", got, want)
	}
	if got := pinTitle("GEN 1 cannot go there", 1); got != "GEN 1 cannot go there" {
		t.Errorf("a title without a gain became %q", got)
	}
}
