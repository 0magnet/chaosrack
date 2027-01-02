package attractor

import (
	"math"
	"testing"
)

func TestTheCubesPictureIsHeldFromWhereTheKnobCameToIt(t *testing.T) {
	faces := float64(VideoCubeWindow)
	knob := func(string) float64 { return faces }
	first, second := TurnOf([3]float64{0.4, -0.7, 0.2}), TurnOf([3]float64{1, 2, 3})
	var eye VideoCubeEye
	if eye.Turn(VideoCubeModel, knob, first) != first || eye.LinkText(knob) != "" {
		t.Error("window is not of where the cube is seen from")
	}
	faces = videoCubeHeld
	if eye.Turn(VideoCubeModel, knob, first) != first || eye.Turn(VideoCubeModel, knob, second) != first {
		t.Error("held follows the cube")
	}
	var linked VideoCubeEye
	linked.LinkSet(eye.LinkText(knob))
	got := linked.Turn(VideoCubeModel, knob, second)
	for i := range 3 {
		for j := range 3 {
			if math.Abs(got[i][j]-first[i][j]) > 1e-4 {
				t.Fatalf("a link of %s holds %v, want %v", eye.LinkText(knob), got, first)
			}
		}
	}
	faces = VideoCubeWindow
	eye.Turn(VideoCubeModel, knob, second)
	faces = videoCubeHeld
	if eye.Turn(VideoCubeModel, knob, second) != second {
		t.Error("it is not held anew")
	}
	for _, bad := range []string{"", "1,2", "a,b,c", "NaN,0,0"} {
		linked.LinkSet(bad)
		if linked.held {
			t.Errorf("%q holds it", bad)
		}
	}
	if VideoCubeShows(VideoCubeModel, true, knob) != VideoCubeWindow || VideoCubeShows(VideoCubeModel, false, knob) != VideoCubeSame {
		t.Error("held does not show as the window does")
	}
}
