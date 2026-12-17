package attractor

import "testing"

func TestAudioFitLevelFollowsTheFirstPeak(t *testing.T) {
	for _, c := range []struct{ peak, want float32 }{
		{0, 1.0 / 16}, {0.01, 1.0 / 16}, {0.1, 0.3}, {0.316, 0.948}, {0.5, 1}, {2, 1},
	} {
		if got := AudioFitLevel(c.peak); got < c.want-1e-3 || got > c.want+1e-3 {
			t.Errorf("AudioFitLevel(%g) = %g, want %g", c.peak, got, c.want)
		}
	}
}
