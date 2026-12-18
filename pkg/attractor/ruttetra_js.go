//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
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
	// testTex is the test picture as a texture, for color=image with no
	// camera; testCanvas is what it is uploaded from.
	testTex, testCanvas, testCtx js.Value
}

var rutt = ruttModel{linesF: ruttLinesDef, dispF: ruttDispDef, threshF: ruttThreshDef, contrastF: ruttContrastDef}

// The knobs' starting values.
const (
	ruttLinesDef    = 60
	ruttDispDef     = 0.6
	ruttThreshDef   = 0.05
	ruttContrastDef = 1
)

// ruttModelRegister puts the model and its knobs in the registry, as Run
// does before the panel is built.
func ruttModelRegister() {
	registerGenerate("ruttetra", rutt.generate)
	attractorParams["ruttetra"] = []paramDef{
		{RuttLines, "line", &rutt.linesF, ruttLinesDef, videoin.RuttEtraLinesMin, videoin.RuttEtraLinesMax, 1},
		{RuttDisplace, "disp", &rutt.dispF, ruttDispDef, 0, 2, 0.05},
		{RuttThresh, "thr", &rutt.threshF, ruttThreshDef, 0, 1, 0.01},
		{RuttContrast, "cont", &rutt.contrastF, ruttContrastDef, 0.2, 4, 0.05},
		{RuttColor, "col", &rutt.colorF, 0, 0, float32(len(RuttColorNames) - 1), 1},
	}
	paramLabels[RuttColor] = RuttColorNames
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
	}
	return 0
}

// generate scans this frame's picture and draws it.
func (m *ruttModel) generate() {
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
