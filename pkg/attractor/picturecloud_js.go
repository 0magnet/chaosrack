//go:build js && wasm && !canvasonly

package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Color Cloud and the Waveform 3-D on the page (picturecloud.go): points made anew
// from the camera's pixels, through the trails' pipeline.

// cloudModel is one of the two in the rack's own view.
type cloudModel struct {
	*PictureCloud
	verts  []float32
	caged  float32 // CAGE as they have it
	at     float64 // the frame it was last drawn in
	fitted bool
}

// cloudKnobs are what their controls write.
var cloudKnobs = struct {
	gain, ways, cage, cloudMatrix, depth, waveMatrix float32
}{gain: modelColorCloud.Knobs[0].Def, ways: modelColorCloud.Knobs[1].Def, cage: modelColorCloud.Knobs[2].Def}

var cloudModels = map[string]*cloudModel{modelColorCloud.Key: {}, modelWaveform3D.Key: {}}

// cloudModelsRegister puts them in the registry.
func cloudModelsRegister() {
	for key, c := range cloudModels {
		c.PictureCloud = NewPictureCloud(key)
		registerGenerate(key, c.generate)
	}
}

// generate draws the picture there is now.
func (c *cloudModel) generate() {
	f, live := cam.picture()
	if !live {
		cam.offSay(ModelOf(c.model).Label)
	}
	for _, k := range ModelOf(c.model).Knobs {
		c.Set(k.ID, *paramValues[k.ID])
	}
	seconds := min(max(frameNowMs-c.at, 0)/1000, 0.25)
	c.at = frameNowMs
	if run.paused {
		seconds = 0
	}
	if caged := *paramValues[ColorCloudCage]; c.Take(f, seconds) || caged != c.caged || len(c.verts) == 0 {
		c.verts, c.caged = c.Vertices(c.verts), caged
	}
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	gpu.dwell.even, gpu.ownColorsNext = true, true
	gpu.uploadVerticesOnly(c.verts, glctx.Types.Points, len(c.verts)/4)
	gpu.dwell.even = false
	if !c.fitted {
		c.fitted = true
		view.fitOverride = pictureCloudRoom * float32(pictureCloudReach(c.model))
		view.autoFitCamera()
	}
}

// ownColorsBegin has each vertex drawn in its own color (colorPacked) until the function
// it returns is called. On a phosphor they are all of its color.
func (r *renderer) ownColorsBegin() (end func()) {
	size := linedraw.PointSize(r.lineWidth)
	glctx.GL.Call("uniform1f", r.u.pointSize, size*linedraw.OwnColorDot)
	source := linedraw.OwnColorSource
	if passTint != nil || phos.active() {
		source = 2
	}
	r.u.gradientSource.set1i(source)
	r.u.dashDuty.set1f(1)
	return func() {
		r.u.gradientSource.set1i(style.gradientSource)
		r.u.dashDuty.set1f(dashDuty)
		glctx.GL.Call("uniform1f", r.u.pointSize, size)
	}
}

// cloudModelsFit makes the next frame frame the camera on them.
func cloudModelsFit() {
	for _, c := range cloudModels {
		c.fitted = false
	}
}

// cameraPicture is the camera's picture, or the test picture, for the Grid's cells.
func cameraPicture() *videoin.Frame {
	f, _ := cam.picture()
	return f
}

// pictureCloudRoom is what the view leaves about them: a corner near the eye is drawn
// farther out than one in the middle.
const pictureCloudRoom = 1.12

// pictureCloudReach is how far model's outline goes from the middle, 0 for any but the two.
func pictureCloudReach(model string) (reach float64) {
	for _, p := range PictureCloudOutline(model) {
		reach = max(reach, math.Hypot(math.Hypot(p[0], p[1]), p[2]))
	}
	return reach
}
