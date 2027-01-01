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
	if InsideSourced(gradientSourceCamera, false) || !InsideSourced(gradientSourceCamera, true) || !InsideSourced(gradientSourceNote, false) {
		t.Error("SRC colors the model inside by its own picture, or not by its notes")
	}
}

// The Rutt-Etra's COLOR stands after POS, and not among its own knobs.
func TestTheColorOfTheRuttEtraStandsWithTheModelInside(t *testing.T) {
	at := slices.Index(BankPoseControls, InsideFrame)
	if BankPoseControls[at+1] != RuttColor || BankPosed("ruttetra") != 1 || BankPosed("video") != 0 {
		t.Errorf("after FRAME stands %v", BankPoseControls[at+1:])
	}
}

// The picture that colors the model inside is as large on it as PERIOD says, unstretched.
func TestInsideVideoKeepsThePicturesShape(t *testing.T) {
	for _, c := range []struct {
		wide, high int
		scale      [2]float32
	}{{200, 100, [2]float32{1, 2}}, {100, 200, [2]float32{2, 1}}, {100, 100, [2]float32{2, 2}}} {
		scale, middle := InsideVideo(c.wide, c.high, 2, 0.25)
		if scale != c.scale || middle != [2]float32{0.75, 0.5} {
			t.Errorf("%d by %d is %v about %v, want %v", c.wide, c.high, scale, middle, c.scale)
		}
	}
}

// It is the next channel's that has one, never the model's own.
func TestVideoChannelNext(t *testing.T) {
	for _, c := range []struct {
		at, want int
		on       []int
	}{{0, 1, []int{0, 1, 4}}, {4, 1, []int{1, 4}}, {5, 0, []int{0, 5}}, {2, -1, []int{2}}} {
		if got := VideoChannelNext(c.at, func(i int) bool { return slices.Contains(c.on, i) }); got != c.want {
			t.Errorf("with %v on, channel %d is colored by %d, want %d", c.on, c.at, got, c.want)
		}
	}
}
