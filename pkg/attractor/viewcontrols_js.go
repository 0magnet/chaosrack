//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/go-gl/mathgl/mgl32"
)

// viewControlValue is a view control's value now (viewcontrols.go): an
// angle of the whole pose, the knobs' and a drag's, or the face-on switch,
// which reads 0. Not ok for any other id.
func viewControlValue(id string) (string, bool) {
	if id == ViewFaceOnID {
		return "0", true
	}
	axis := ViewAngleAxis(id)
	if axis < 0 {
		return "", false
	}
	x, y, z := decomposeXYZ(view.modelMat)
	return ViewAngleText(float64([3]float32{x, y, z}[axis])), true
}

// viewControlSet sets a view control: an angle turns the model to it about
// that axis, keeping the other two as they are, and the face-on switch at 1
// puts it face-on and still. handled is false for any other id; problem
// says why v could not be taken.
func viewControlSet(id, v string) (handled bool, problem string) {
	if id == ViewFaceOnID {
		switch v {
		case "1", "true", "on":
			normalizeOrientation()
		case "0", "false", "off":
		default:
			return true, "a switch takes 1 or 0"
		}
		return true, ""
	}
	axis := ViewAngleAxis(id)
	if axis < 0 {
		return false, ""
	}
	rad, err := ViewAngleParse(v)
	if err != nil {
		return true, "an angle takes a number of degrees"
	}
	// The pose is the drag's turn and the knobs' angles together; fold the
	// drag into the angles so the one asked for is the whole pose's.
	x, y, z := decomposeXYZ(view.modelMat)
	a := [3]float32{x, y, z}
	a[axis] = float32(rad)
	view.angleX, view.angleY, view.angleZ = wrapTwoPi(a[0]), wrapTwoPi(a[1]), wrapTwoPi(a[2])
	view.ball.orient = mgl32.Ident4()
	view.rebuildModelMatrix()
	view.updateModelMatrix()
	rotKnobs.update()
	perma.syncPermalinkNow()
	return true, ""
}
