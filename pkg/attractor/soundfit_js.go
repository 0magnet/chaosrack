//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/go-gl/mathgl/mgl32"
)

// soundViewing fits the page's view to what a model draws from the sound
// (SoundFit), and the spectrogram's to the part of it that sounds.
type soundViewing struct {
	// framed is that a link or the scene playing framed the model by hand.
	framed bool

	fit SoundFit
	of  string // what fit was measured of
	at  float64

	spect   SpectroView
	spectAt float64
	plane   js.Value // the spectrogram's quad, with its buffer
	buffer  js.Value
}

var soundView soundViewing

// soundViewDist is how far the camera stands from a figure enlarged to fill the
// view: a quiet one is too small to be stood near enough to.
const soundViewDist = 40

// soundViewPoints is about how many points of a figure are measured.
const soundViewPoints = 800

// fits reports whether mode is a figure on its own fitted to its sound.
func (s *soundViewing) fits(mode string) bool {
	return !s.framed && SoundFitted(mode) && grid.n() == 1 && !latticeDraws(mode)
}

// linked takes a link's word for how its model is framed.
func (s *soundViewing) linked(h string) { s.framed = SoundFitStated(strings.TrimPrefix(h, "#")) }

// sceneSet takes note of the controls a scene has set on mode.
func (s *soundViewing) sceneSet(mode, id string) {
	if SoundFitted(mode) && SoundFitStates(mode, id) {
		s.framed = true
	}
}

// room is the room a figure of mode is given that takes up now, its gain taken
// out, with a peak of so much of full scale, in a view of this shape.
func (s *soundViewing) room(mode string, now, peak, aspect float32) float32 {
	of := mode + strconv.FormatFloat(float64(aspect), 'f', 3, 32)
	if s.of != of {
		s.of, s.fit = of, SoundFit{}
	}
	if peak < SoundFitQuiet {
		now = 0
	}
	at := perfNowMS()
	frames := FramesElapsed(at - s.at)
	s.at = at
	if run.paused {
		frames = 0
	}
	return float32(s.fit.Follow(float64(now), frames))
}

// snug has the camera show the figure of mode, last drawn, as large as its view
// holds it, and reports whether it does.
func (s *soundViewing) snug(mode string) bool {
	if !s.fits(mode) || isTexturePlane(mode) || mode == "xy" {
		s.enlarge(0)
		return false
	}
	knobs := map[string]float32{mode + "-vg": 1}
	for _, p := range attractorParams[mode] {
		knobs[p.ID] = *p.Value
	}
	drawn, full := SoundFitGains(mode, float64(knobs[mode+"-gain"]), float64(knobs[mode+"-vg"]))
	gain := float32(drawn)
	aspect := stageAspect(gpu.width, gpu.height)
	span := viewSpan(aspect, GridFill)
	v, stride := gpu.verts, max(gpu.stride, 3)
	peak := float32(0)
	for i, step := 0, max(len(v)/stride/soundViewPoints, 1)*stride; i+2 < len(v); i += step {
		span.Add(v[i], v[i+1], v[i+2])
		peak = max(peak, abs32(v[i]), abs32(v[i+1]), abs32(v[i+2]))
	}
	room := s.room(mode, span.Span()/gain, peak/gain, aspect) * float32(full)
	if room <= 0 {
		s.enlarge(0)
		return false
	}
	view.snug, view.initDist, view.middle = soundViewDist, soundViewDist, mgl32.Vec3{}
	grid.snug.of = ""
	s.enlarge(soundViewDist * GridFill * fovTan / room)
	return true
}

// enlarge has the view show its figure k times as large, 0 for as it is.
func (s *soundViewing) enlarge(k float32) {
	if view.enlarge != k {
		view.enlarge = k
		view.updateViewMatrix()
	}
}

// deflection is how much larger the XY scope's trace of the window l and r is
// drawn for the loudness of it.
func (s *soundViewing) deflection(at func(i int) (x, y float32), n int) float32 {
	if !s.fits("xy") {
		return 1
	}
	peak := float32(0)
	for i := range n {
		x, y := at(i)
		peak = max(peak, abs32(x), abs32(y))
	}
	if room := s.room("xy", peak, peak, 1); room > 0 {
		return 1 / room
	}
	return 1
}

// column takes in a column of the spectrogram's picture.
func (s *soundViewing) column(col []byte) {
	r, g, b, _ := spectrogramPixel(0).RGBA()
	s.spect.Column(col, [3]byte{byte(r >> 8), byte(g >> 8), byte(b >> 8)}) //nolint:gosec // RGBA is 16 bits
}

// spectroDraw draws the part of the spectrogram its opening view shows, as wide
// as the view is, and reports whether it did.
func (s *soundViewing) spectroDraw() bool {
	if opening.off || spect.fill || grid.n() != 1 || !texp.ready {
		return false
	}
	sr := 24000
	if src := aud.activeAudioSource(); src.SampleRate() > 0 {
		sr = src.SampleRate()
	}
	frames := FramesElapsed(frameNowMs - s.spectAt)
	s.spectAt = frameNowMs
	wide, high := s.spect.Part(&spectCtl, spectTexW, spect.texH, sr, frames)
	hw, hh := float32(planeHalfH)*stageAspect(gpu.width, gpu.height), float32(planeHalfH)
	u, v := float32(1-wide), float32(high)
	corners := []float32{
		-hw, -hh, 0, u, 0,
		hw, -hh, 0, 1, 0,
		-hw, hh, 0, u, v,
		hw, hh, 0, 1, v,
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
