package linedraw

import (
	"math"
	"testing"
)

func TestTransitionUniformsOfWipeCrossesTheWholeFrame(t *testing.T) {
	for _, angle := range []float64{0, math.Pi / 2, 0.7} {
		start := TransitionUniformsOf(TransitionKindWipe, 0, 200, 100, [3]byte{}, angle, 0)
		end := TransitionUniformsOf(TransitionKindWipe, 1, 200, 100, [3]byte{}, angle, 0)
		dx, dy := float64(start.Dir[0]), float64(start.Dir[1])
		// The frame's corners, as far along Dir as any pixel goes.
		reach := 0.0
		for _, c := range [][2]float64{{-100, -50}, {100, -50}, {-100, 50}, {100, 50}} {
			reach = math.Max(reach, math.Abs(c[0]*dx+c[1]*dy))
		}
		if float64(start.Edge+start.Soft) > -reach+1e-3 || float64(end.Edge-end.Soft) < reach-1e-3 {
			t.Errorf("at %v the wipe runs %v to %v, inside the frame's ±%v", angle, start.Edge, end.Edge, reach)
		}
	}
}

func TestTransitionUniformsOfZoomGrowsToItsEnd(t *testing.T) {
	if u := TransitionUniformsOf(TransitionKindZoom, 0.5, 10, 10, [3]byte{}, 0, 9); math.Abs(float64(u.Zoom)-3) > 1e-6 {
		t.Errorf("halfway a zoom to 9 is %v, want 3", u.Zoom)
	}
	if u := TransitionUniformsOf(TransitionKindFade, 2, 10, 10, [3]byte{255, 0, 51}, 0, 0); u.Mix != 1 || u.Color != [3]float32{1, 0, 0.2} {
		t.Errorf("a fade's uniforms are %+v", u)
	}
}
