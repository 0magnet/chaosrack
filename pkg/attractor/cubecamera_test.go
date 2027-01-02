package attractor

import (
	"math"
	"testing"
)

func TestTheCubesCameraStandsWhereTheKnobCameToHeld(t *testing.T) {
	knobs := map[string]float64{VideoCubeFaces: VideoCubeWindow}
	knob := func(id string) float64 { return knobs[id] }
	set := func(deg [3]float64) {
		for i, id := range CubeCameraAngles {
			knobs[id] = deg[i]
		}
	}
	same := func(a, b Turn) bool {
		for i := range 3 {
			for j := range 3 {
				if math.Abs(a[i][j]-b[i][j]) > 1e-4 {
					return false
				}
			}
		}
		return true
	}
	first, second := TurnOf([3]float64{0.4, -0.7, 0.2}), TurnOf([3]float64{1, 2, 3})
	var c CubeCamera
	from := func(now Turn) Turn { return c.Turn(VideoCubeModel, knob, now, set) }
	if from(first) != first || c.LinkText(VideoCubeModel, knob) != "" {
		t.Error("window is not of where the cube is seen from")
	}
	knobs[VideoCubeFaces] = videoCubeHeld
	if !same(from(first), first) || !same(from(second), first) {
		t.Error("held follows the cube")
	}
	if _, seen := c.Seen(VideoCubeModel, true, cubeCameraRoom, knob); seen {
		t.Error("the camera is on the screen with SCREEN on room")
	}
	if got, seen := c.Seen(VideoCubeModel, true, CubeCameraSeen, knob); !seen || !same(got, first) {
		t.Error("the camera is not on the screen")
	}
	link := c.LinkText(VideoCubeModel, knob)
	set([3]float64{10, 20, 30})
	if same(from(second), first) {
		t.Error("its knobs do not move it")
	}
	c.LinkSet(link, set)
	if !same(from(second), first) {
		t.Errorf("a link of %s does not put it back", link)
	}
	knobs[VideoCubeFaces] = VideoCubeWindow
	from(second)
	knobs[VideoCubeFaces] = videoCubeHeld
	if !same(from(second), second) {
		t.Error("it does not start anew")
	}
	for _, bad := range []string{"", "1,2", "a,b,c", "NaN,0,0"} {
		c.LinkSet(bad, set)
		if c.stands {
			t.Errorf("%q places it", bad)
		}
	}
	if VideoCubeShows(VideoCubeModel, true, knob) != VideoCubeWindow || VideoCubeShows(VideoCubeModel, false, knob) != VideoCubeSame {
		t.Error("held does not show as the window does")
	}
}
