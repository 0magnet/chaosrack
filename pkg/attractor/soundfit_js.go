//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
)

// soundViewing is how the page shows what a model draws from the sound.
type soundViewing struct {
	// stated is that a link or the scene playing leveled the model by hand.
	stated bool

	frame SoundFrame
	of    string // the model frame is of
	at    float64
	shown float32 // the level the figure on show is drawn for

	plane  js.Value // the spectrogram's quad, with its buffer
	buffer js.Value
}

var soundView soundViewing

// linked takes a link's word for how its model is leveled.
func (s *soundViewing) linked(h string) { s.stated = SoundLevelStated(strings.TrimPrefix(h, "#")) }

// sceneSet takes note of the controls a scene has set on mode.
func (s *soundViewing) sceneSet(mode, id string) {
	if SoundLeveled(mode) && SoundLevelStates(mode, id) {
		s.stated = true
	}
}

// level is the share of full scale that mode's figure is framed for, peaking at
// peak now. One zoomed by hand stays as it is.
func (s *soundViewing) level(mode string, peak float32) float32 {
	if opening.off || latticeDraws(mode) {
		s.shown = 1
		return 1
	}
	if s.of != mode {
		s.of, s.frame = mode, SoundFrame{}
	}
	now := perfNowMS()
	frames := min(FramesElapsed(now-s.at), 6)
	s.at = now
	if run.paused || view.defaultDist != view.initDist {
		frames, peak = 0, 0
	}
	s.shown = s.frame.Take(peak, float32(frames))
	return s.shown
}

// soundUpload draws a sound's figure, made at GAIN gain. With the beam at rest
// that is a spot if Z on LINE shows it, and nothing if not.
func (r *renderer) soundUpload(vertices []float32, gain float32) {
	mode, n := r.drawMode, len(vertices)/4
	if BeamRests(vertsPeak(vertices) / max(gain, 1e-3)) {
		mode, n = glctx.Types.Points, 0
		if style.beamRest {
			n = 1
		}
	}
	r.uploadVerticesOnly(vertices, mode, n)
}

// vertsPeak is the largest coordinate of vertices, of four numbers each.
func vertsPeak(vertices []float32) float32 {
	peak := float32(0)
	for i := 0; i+3 < len(vertices); i += 4 {
		// Not max, which is a call for each number on wasm.
		for _, v := range vertices[i : i+3] {
			if v < 0 {
				v = -v
			}
			if v > peak {
				peak = v
			}
		}
	}
	return peak
}

// spectroDraw draws the part of the spectrogram its opening view shows, as wide
// as the view is, and reports whether it did.
func (s *soundViewing) spectroDraw() bool {
	if opening.off || spect.fill || grid.n() != 1 || !texp.ready {
		return false
	}
	hw, hh := float32(planeHalfH)*stageAspect(gpu.width, gpu.height), float32(planeHalfH)
	sx, _, _, _ := stageClip()
	// The pixels across the plane, at the camera's distance and 45 degrees.
	pixels := float64(gpu.width) * float64(sx) * planeHalfH / (float64(view.initDist) * math.Tan(math.Pi/8))
	u := float32(1 - SpectroOpened(spectTexW, int(math.Round(pixels))))
	corners := []float32{
		-hw, -hh, 0, u, 0,
		hw, -hh, 0, 1, 0,
		-hw, hh, 0, u, 1,
		hw, hh, 0, 1, 1,
	}
	if !s.plane.Truthy() {
		s.plane = glctx.VertexArrayCreate()
		s.buffer = glctx.GL.Call("createBuffer")
		glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, s.buffer)
		texp.pointAttributes()
	}
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, s.buffer)
	glctx.GL.Call("bufferData", glctx.Types.ArrayBuffer, glctx.SliceToTypedArray(corners), glctx.Types.DynamicDraw)
	texp.useTexProgram()
	texp.drawTexQuad(s.plane, spect.texture, float32(spect.texCol)/spectTexW)
	return true
}
