package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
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

// A model that holds still opens on its own side with auto-rotate off too, and one that
// turns stays as it was turned.
func TestAStillModelOpensOnItsSide(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0")
	for mode, want := range map[string]bool{"hindmarshrose": true, "lorenz": false} {
		set(t, r, "view-angle-x", "33", r.selector, mode)
		if _, err := r.SceneFrame(960, 490); err != nil {
			t.Fatal(err)
		}
		pose := attractor.ModelOf(mode).Opens.Pose
		at := r.scene.angle[0] * 180 / math.Pi
		if (math.Abs(at-pose[0]) < 1) != want {
			t.Errorf("%s stands at %.0f about X and opens at %.0f", mode, at, pose[0])
		}
	}
}
