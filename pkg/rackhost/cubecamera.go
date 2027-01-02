package rackhost

import (
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The native half of the camera at the Video Solids (attractor.CubeCamera).

// cubeCameraHand is a drag of it.
type cubeCameraHand struct {
	attractor.InsideHand
	held bool
}

// cubeCameraSet has its knobs stand at deg. Called with r.mu held.
func (r *Rack) cubeCameraSet(deg [3]float64) { r.anglesSet(attractor.CubeCameraAngles, deg) }

// anglesSet has the angles ids stand at deg. Called with r.mu held.
func (r *Rack) anglesSet(ids [3]string, deg [3]float64) {
	for i, id := range ids {
		if at, ok := r.byID[id]; ok {
			r.ctls[at].Value = strconv.FormatFloat(deg[i], 'f', -1, 64)
			r.turn(&r.ctls[at])
		}
	}
}

// cubeCameraSeen is the angles the scene has the cube at, where it is what the camera
// sees. Called with r.mu held.
func (r *Rack) cubeCameraSeen() (angle [3]float64, seen bool) {
	t, seen := r.cubeCamera.Seen(r.model(), r.videoIn.inside.on, r.value(attractor.CubeCameraScreen), r.number)
	if !seen {
		return angle, false
	}
	return eulerOf(mat3(t)), true
}

// cubeCameraShown is the angles that the scene is at and is drawn at, which are the
// camera's where it is what it sees. Called with r.mu held.
func (r *Rack) cubeCameraShown(angle, drawn [3]float64) (at, as [3]float64) {
	seen, on := r.cubeCameraSeen()
	if !on {
		return angle, drawn
	}
	r.viewAngle = seen
	return seen, seen
}

// cubeCameraHanded does kind at x, y of a scene w by h to the camera, where the scene is
// what it sees, and reports whether it did.
func (r *Rack) cubeCameraHanded(w, h int, x, y float64, kind string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	d := &r.cubeHand
	if _, seen := r.cubeCameraSeen(); !seen || w <= 0 || h <= 0 {
		d.held = false
		return false
	}
	switch kind {
	case "down":
		d.Begin(attractor.CubeCameraView(r.knob), x, y, float64(w), float64(h))
		d.held = true
	case "move", "move-shift":
		if d.held {
			r.cubeCameraSet(d.Turned(attractor.CubeCameraView(r.knob), r.model(), attractor.TurnOf([3]float64{}), x, y))
		}
	case "up", "up-shift":
		d.held = false
	default:
		return false
	}
	return true
}

// linkCubeCameraSet takes where it stands out of a link's parts, which leaves it alone
// among the defaults.
func (r *Rack) linkCubeCameraSet(parts []string, defaults map[string]string) (applied []string) {
	at := ""
	for _, p := range parts {
		if v, ok := strings.CutPrefix(p, attractor.LinkCubeCamera+"="); ok {
			at, applied = v, []string{p}
		}
	}
	for _, id := range attractor.CubeCameraAngles {
		delete(defaults, id)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cubeCamera.LinkSet(at, r.cubeCameraSet)
	return applied
}
