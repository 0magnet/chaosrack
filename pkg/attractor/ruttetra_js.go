//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/soundraster"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Rutt-Etra model on the page (ruttetra.go): the camera read back as
// pixels each frame, scanned into lines, and drawn as static geometry
// remade every frame, so it turns, persists and exports as the globe does.

// ruttModel is the Rutt-Etra knobs and what the last scan made.
type ruttModel struct {
	linesF, dispF, threshF, contrastF, colorF float32
	lines                                     videoin.RuttEtraLines
	fitted                                    bool

	// With SRC on the sound (soundLines): its knobs, its lines, its place in
	// the tap, and the lines as the trails' vertices.
	srcF, winF, stepF float32
	sound             *soundraster.Raster
	cursor            int
	last              float64 // when the last frame was, in milliseconds
	buf, verts        []float32
	listened          bool

	// testTex is the test picture as a texture, for color=image with no
	// camera; testCanvas is what it is uploaded from.
	testTex, testCanvas, testCtx js.Value
}

var rutt = ruttModel{linesF: ruttLinesDef, dispF: ruttDispDef, threshF: ruttThreshDef, contrastF: ruttContrastDef,
	winF: ruttWindowDef, stepF: ruttStepDef, cursor: tapUnjoined}

// ruttModelRegister puts the model and its knobs in the registry, as Run
// does before the panel is built.
func ruttModelRegister() {
	registerGenerate("ruttetra", rutt.generate)
}

// knob is a Rutt-Etra knob's value, for RuttEtraOf.
func (m *ruttModel) knob(id string) float64 {
	switch id {
	case RuttLines:
		return float64(m.linesF)
	case RuttDisplace:
		return float64(m.dispF)
	case RuttThresh:
		return float64(m.threshF)
	case RuttContrast:
		return float64(m.contrastF)
	case RuttSource:
		return float64(m.srcF)
	case RuttWindow:
		return float64(m.winF)
	case RuttStep:
		return float64(m.stepF)
	}
	return 0
}

// generate scans this frame's picture and draws it.
func (m *ruttModel) generate() {
	if listens := RuttListens(m.knob); listens != m.listened {
		m.listened, m.fitted = listens, false
	}
	if m.listened {
		m.soundLines()
		return
	}
	f, live := cam.picture()
	if !live {
		cam.offSay("Rutt-Etra")
	}
	l := RuttEtraOf(m.knob).Scan(f, &m.lines)
	a, z := l.Aspect, max(m.dispF/2, 0.05)
	if m.colorF >= RuttColorImage-0.5 && m.colorBind(f, live) {
		gpu.u.gradientSource.set1i(linedraw.CameraSource)
		glctx.GL.Call("uniform3f", gpu.u.cameraMap, 0.5/a, 0.5, 1)
		glctx.GL.Call("uniform3f", gpu.u.cameraShift, 0.5, 0.5, 0)
	} else {
		gpu.setGradientRange(-a, a, -1, 1, -z, z)
	}
	// Drawn once its colors are set: the upload draws it.
	gpu.staticDirty = true
	gpu.uploadBuffersIndexed(l.Vertices, l.Indices, glctx.Types.Line)
	if !m.fitted && a > 0 {
		m.fitted = true
		view.fitOverride = a
		view.autoFitCamera()
	}
}

// soundLines is the frame with SRC on the sound: its lines, through the
// trails' pipeline, since a line's age is what colors it.
func (m *ruttModel) soundLines() {
	if m.sound == nil {
		m.sound, m.buf = soundraster.New(), make([]float32, 4096)
	}
	RuttRasterSet(m.sound, m.knob)
	for tap.ready() {
		n := tap.readChan(&m.cursor, m.buf, tapChanSel(0))
		if n <= 0 {
			break
		}
		m.sound.Hear(m.buf[:n], takensSourceRate())
		if n < len(m.buf) {
			break
		}
	}
	m.sound.Advance(max(frameNowMs-m.last, 0) / 1000)
	m.last = frameNowMs
	l := m.sound.Scan(RuttEtraOf(m.knob), &m.lines)
	image := m.colorF >= RuttColorImage-0.5
	m.verts = m.verts[:0]
	for _, i := range l.Indices {
		age := l.Ages[i]
		if image {
			age = l.Hues[i]
		}
		m.verts = append(m.verts, l.Vertices[3*i], l.Vertices[3*i+1], l.Vertices[3*i+2], age)
	}
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	const size = soundraster.Size
	z := size * max(m.dispF/2, 0.05)
	gpu.setGradientRange(-size*l.Aspect, size*l.Aspect, -size, size, -z, z)
	if image {
		// Each note its own hue, as the note source has them.
		gpu.u.gradientSource.set1i(3)
		gpu.u.gradientColors.set1i(4)
		gpu.u.gradientFreq.set1f(1)
		gpu.u.gradientPhase.set1f(0)
		gpu.u.paletteDrift.set1f(0)
		gpu.u.gradientReverse.set1i(0)
	}
	gpu.dwell.even = true
	gpu.uploadVerticesOnly(m.verts, glctx.Types.Lines, len(m.verts)/4)
	gpu.dwell.even = false
	if !m.fitted {
		m.fitted = true
		view.fitOverride = size * l.Aspect
		view.autoFitCamera()
	}
}

// colorBind binds what color=image reads to camUnit: the camera, or the
// test picture f while there is none.
func (m *ruttModel) colorBind(f *videoin.Frame, live bool) bool {
	if live {
		return cam.traceBind()
	}
	if !m.testCanvas.Truthy() {
		m.testCanvas = dom.Doc.Call("createElement", "canvas")
		m.testCtx = m.testCanvas.Call("getContext", "2d")
	}
	if m.testCanvas.Get("width").Int() != f.W || m.testCanvas.Get("height").Int() != f.H {
		m.testCanvas.Set("width", f.W)
		m.testCanvas.Set("height", f.H)
	}
	px := js.Global().Get("Uint8ClampedArray").New(len(f.Pix))
	js.CopyBytesToJS(px, f.Pix)
	m.testCtx.Call("putImageData", js.Global().Get("ImageData").New(px, f.W, f.H), 0, 0)
	gl := glctx.GL
	gl.Call("activeTexture", glctx.Types.Texture0.Int()+camUnit)
	uploadCanvasTexture(&m.testTex, m.testCanvas)
	gl.Call("activeTexture", glctx.Types.Texture0)
	return true
}

// armFit makes the next frame frame the camera on the picture.
func (m *ruttModel) armFit() { m.fitted = false }
