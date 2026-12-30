package attractor

import (
	"slices"
	"testing"
)

// The Colors module colors the model inside under Video, and under the Rutt-Etra as its
// COLOR says, whatever HEIGHT is at.
func TestWhatTheColorsModuleColors(t *testing.T) {
	for _, c := range []struct {
		shown, inside string
		knobs         map[string]float64
		want          string
	}{
		{"video", "takens", nil, "takens"},
		{"video", "takens", map[string]float64{RuttColor: 1}, "takens"},
		{"video", "", nil, "video"},
		{"ruttetra", "takens", nil, "takens"},
		{"ruttetra", "takens", map[string]float64{RuttHeight: 1}, "takens"},
		{"ruttetra", "takens", map[string]float64{RuttHeight: 2}, "takens"},
		{"ruttetra", "takens", map[string]float64{RuttHeight: 2, RuttColor: 1}, "ruttetra"},
		{"ruttetra", "takens", map[string]float64{RuttSource: 1}, "ruttetra"},
		{"ruttetra", "", nil, "ruttetra"},
		{"globe", "takens", nil, "globe"},
	} {
		if got := ColorsModel(c.shown, c.inside, ruttKnobs(c.knobs)); got != c.want {
			t.Errorf("with %s on the screen, %q inside and %v they color %s, want %s", c.shown, c.inside, c.knobs, got, c.want)
		}
	}
	if RuttColored(ruttKnobs(map[string]float64{RuttHeight: 1}), RuttLineSource(2, true)) {
		t.Error("lines with the picture's colors are lifted by a ramp")
	}
	if InsideSourced(gradientSourceCamera) || !InsideSourced(gradientSourceNote) {
		t.Error("SRC colors the model inside by its own picture, or not by its notes")
	}
}

// The Rutt-Etra's COLOR stands after FRAME, and not among its own knobs.
func TestTheColorOfTheRuttEtraStandsWithTheModelInside(t *testing.T) {
	at := slices.Index(BankPoseControls, InsideFrame)
	if BankPoseControls[at+1] != RuttColor || BankPosed("ruttetra") != 1 || BankPosed("video") != 0 {
		t.Errorf("after FRAME stands %v", BankPoseControls[at+1:])
	}
}
