package attractor

import (
	"math"
	"strconv"
	"strings"
)

// The camera at the Video Solids. With FACES on held it films the model inside, and what
// it sees is thrown on the faces from where it stands, so that the picture is right from
// there alone. It goes round with the cube, and X, Y and Z move it about it.

// The module's controls.
const (
	CubeCameraScreen = "cubecam-screen"
	CubeCameraX      = "cubecam-x"
	CubeCameraY      = "cubecam-y"
	CubeCameraZ      = "cubecam-z"
	CubeCameraRateX  = "cubecam-rate-x"
	CubeCameraRateY  = "cubecam-rate-y"
	CubeCameraRateZ  = "cubecam-rate-z"
)

// The positions of CubeCameraScreen.
const (
	cubeCameraRoom = "room"
	CubeCameraSeen = "camera"
)

// CubeCameraAngles are its angles, and CubeCameraRates the speed of each.
var (
	CubeCameraAngles = [3]string{CubeCameraX, CubeCameraY, CubeCameraZ}
	CubeCameraRates  = [3]string{CubeCameraRateX, CubeCameraRateY, CubeCameraRateZ}
)

var moduleCubeCamera = RackModule{
	Title: "Camera", Section: secInside, Page: "play", ID: "cubecam-module", Doc: "cubecam", Standard: true,
	Cells: []ControlDesc{
		{ID: CubeCameraScreen, Label: "screen", IsSelect: true, SelectDef: cubeCameraRoom, PermaKey: "vcv", Options: []ControlOption{
			{Value: cubeCameraRoom, Text: "room"}, {Value: CubeCameraSeen, Text: "camera"},
		}},
		angleControl(CubeCameraX, "x", "", "vcrx"), // LinkCubeCamera has all three
		angleControl(CubeCameraY, "y", "", "vcry"),
		angleControl(CubeCameraZ, "z", "", "vcrz"),
	},
}

// CubeCamera is whether it stands somewhere, and not yet where the cube is seen from.
type CubeCamera struct{ stands bool }

// cubeCameraFilms reports whether the faces of model have its picture. The channels that
// stand free always face the viewer.
func cubeCameraFilms(model string, knob func(id string) float64) bool {
	return model == VideoCubeModel && knobInt(knob(VideoCubeFaces)) == videoCubeHeld && !videoSolidFree(knobInt(knob(VideoCubeSolid)))
}

// Turn is how the cube is seen from where the picture on its faces is right, which is
// from now with any other FACES. The camera starts from there too: set puts its knobs so.
func (c *CubeCamera) Turn(model string, knob func(id string) float64, now Turn, set func(deg [3]float64)) Turn {
	if !cubeCameraFilms(model, knob) {
		c.stands = false
		return now
	}
	if !c.stands {
		c.stands = true
		var deg [3]float64
		for i, rad := range now.angles() {
			deg[i] = insideDegrees(rad)
		}
		set(deg)
	}
	return cubeCameraTurn(knob)
}

// Seen is how the scene has the cube with SCREEN at screen, where that is as the camera
// has it: with a model inside to film.
func (c *CubeCamera) Seen(model string, inside bool, screen string, knob func(id string) float64) (t Turn, seen bool) {
	if !c.stands || !inside || screen != CubeCameraSeen || !cubeCameraFilms(model, knob) {
		return t, false
	}
	return cubeCameraTurn(knob), true
}

func cubeCameraTurn(knob func(id string) float64) Turn {
	var deg [3]float64
	for i, id := range CubeCameraAngles {
		deg[i] = knob(id)
	}
	return TurnOf(radiansOf(deg))
}

// CubeCameraView is its turn as the view of a model in the room, for the hand that moves it.
func CubeCameraView(knob func(id string) float64) InsideView {
	v := InsideView{}
	for i, id := range CubeCameraAngles {
		v.Angles[i] = knob(id)
	}
	return v
}

// LinkText is what a link says of where it stands: X, Y and Z, or "" where it films nothing.
func (c *CubeCamera) LinkText(model string, knob func(id string) float64) string {
	if !c.stands || !cubeCameraFilms(model, knob) {
		return ""
	}
	var deg [3]string
	for i, id := range CubeCameraAngles {
		deg[i] = strconv.FormatFloat(math.Round(knob(id)*1000)/1000+0, 'f', -1, 64)
	}
	return strings.Join(deg[:], ",")
}

// LinkSet takes that text. Without it the camera starts from where the cube is seen next.
func (c *CubeCamera) LinkSet(text string, set func(deg [3]float64)) {
	c.stands = false
	parts := strings.Split(text, ",")
	var deg [3]float64
	if len(parts) != len(deg) {
		return
	}
	for i, p := range parts {
		v, err := strconv.ParseFloat(p, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		deg[i] = math.Remainder(v, 360)
	}
	c.stands = true
	set(deg)
}
