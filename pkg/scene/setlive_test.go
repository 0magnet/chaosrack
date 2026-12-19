package scene

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

func TestSetPlaySecondsTakesEachThenTheLoopThenTheTrack(t *testing.T) {
	loop := scenekit.Plan{LoopSeconds: 12}
	for _, c := range []struct {
		plan        scenekit.Plan
		track, each float64
		want        float64
	}{
		{loop, 30, 20, 20},
		{loop, 30, 0, 12},
		{scenekit.Plan{}, 30, 0, 30},
	} {
		if got, err := SetPlaySeconds(c.plan, "s", c.track, c.each); err != nil || got != c.want {
			t.Errorf("SetPlaySeconds(%+v, %v, %v) = %v, %v, want %v", c.plan, c.track, c.each, got, err, c.want)
		}
	}
	if _, err := SetPlaySeconds(scenekit.Plan{}, "s", 0, 0); err == nil {
		t.Error("a scene with no loop, track or each was given a length")
	}
}

func TestSetVoiceGainCrossesByEqualPower(t *testing.T) {
	const fade = 2
	// A scene fading in at 10 and out at 20.
	for _, c := range []struct{ t, want float64 }{
		{9, 0},
		{11, math.Sqrt(0.5)},
		{15, 1},
		{21, math.Sqrt(0.5)},
		{23, 0},
	} {
		if got := SetVoiceGain(c.t, 10, 20, fade); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("at %v the gain is %v, want %v", c.t, got, c.want)
		}
	}
	// The two sides of one crossfade add to the same power throughout.
	for x := 0.0; x <= 1; x += 0.1 {
		out := SetVoiceGain(20+x*fade, 0, 20, fade)
		in := SetVoiceGain(20+x*fade, 20, 40, fade)
		if p := out*out + in*in; math.Abs(p-1) > 1e-9 {
			t.Errorf("%v through the crossfade the power is %v", x, p)
		}
	}
	if g := SetVoiceGain(5, math.Inf(-1), 20, fade); g != 1 {
		t.Errorf("the first scene, with no fade in, plays at %v", g)
	}
}
