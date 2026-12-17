package attractor

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/controlspec"
)

// The view's pose as controls, so an agent, a scene or `chaosrack ctl` can
// frame a shot: the X, Y and Z angles the rotation knobs show, in degrees,
// and a switch that puts the model face-on and still. The rate knobs only
// turned it, so a flat figure left edge-on could not be squared up. They are
// not on the panel, whose rotation knobs are pointers and not inputs; the
// page's rack link and the native rack offer them. A permalink keeps the
// pose as rot=.

// ViewAngleIDs are the angle controls, X, Y and Z.
var ViewAngleIDs = [3]string{"view-angle-x", "view-angle-y", "view-angle-z"}

// ViewFaceOnID is the switch that puts the model face-on and still. It reads
// 0 again once it has.
const ViewFaceOnID = "view-face-on"

// ViewControlsOf are the view controls, in module (the rotation knobs').
func ViewControlsOf(module string) []controlspec.ControlInfo {
	out := make([]controlspec.ControlInfo, 0, 4)
	for i, id := range ViewAngleIDs {
		out = append(out, controlspec.ControlInfo{ID: id, Label: string("XYZ"[i]) + " angle", Min: 0, Max: 360, Step: 0.1, Module: module})
	}
	return append(out, controlspec.ControlInfo{ID: ViewFaceOnID, Label: "face on", IsSwitch: true, Module: module})
}

// ViewControlModuleOf is the module of the X rate knob among ctls, which
// the view controls are put in.
func ViewControlModuleOf(ctls []controlspec.ControlInfo) string {
	for _, c := range ctls {
		if c.ID == "rotation-controls-x" {
			return c.Module
		}
	}
	return ""
}

// ViewAngleAxis is the axis angle control id turns, 0 to 2, or -1.
func ViewAngleAxis(id string) int {
	for i, a := range ViewAngleIDs {
		if id == a {
			return i
		}
	}
	return -1
}

// ViewAngleText is an angle in radians as its control reads: degrees from
// 0 to 360, to a tenth.
func ViewAngleText(rad float64) string {
	deg := math.Mod(rad*180/math.Pi, 360)
	if deg < 0 {
		deg += 360
	}
	deg = math.Round(deg*10) / 10
	if deg >= 360 {
		deg = 0
	}
	return strconv.FormatFloat(deg, 'f', -1, 64)
}

// ViewAngleParse is an angle control's value in radians. Any number of
// degrees is taken, and turns past 360 wrap.
func ViewAngleParse(v string) (float64, error) {
	deg, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(deg) || math.IsInf(deg, 0) {
		return 0, strconv.ErrSyntax
	}
	return math.Mod(deg, 360) * math.Pi / 180, nil
}
