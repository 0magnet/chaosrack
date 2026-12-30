package rackhost

import (
	"math"
	"testing"
)

// A solid that is drawn from where the eye is has the camera's place, and not one very
// far off.
func TestASolidIsSeenFromTheCamera(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", r.selector, "mandelbulb", "view-angle-x", "20", "view-angle-y", "30")
	for range 2 {
		if _, err := r.SceneFrame(960, 490); err != nil {
			t.Fatal(err)
		}
	}
	e, toward := r.viewEye, poseOf(r.viewAngle)[2]
	far := math.Sqrt(e[0]*e[0] + e[1]*e[1] + e[2]*e[2])
	if want := r.scene.framing.eye(0); math.Abs(far-want) > 1e-3*want || far < 1 {
		t.Errorf("the eye is %.3f off and the camera %.3f", far, want)
	}
	for i := range e {
		if math.Abs(e[i]/far-toward[i]) > 1e-6 {
			t.Errorf("the eye is toward %v and the camera %v", e, toward)
			break
		}
	}
}
