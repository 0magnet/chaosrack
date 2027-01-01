//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/go-gl/mathgl/mgl32"
	"strconv"
	"syscall/js"
)

// ── WebGL state ──────────────────────────────────────────────────────────────

// renderer is the main line/point pipeline: the program every attractor,
// curve and polyhedron is drawn with, its buffers and the locations it was
// linked with, and the scratch the per-frame upload reuses. The textured,
// vertex-color, water and XY passes are their own programs and keep their
// own state beside the file that draws them.
//
// Nothing in it may be filled at package-init time. When attractor is
// imported as a library (m2/wasm/stl2), package init runs before the host's
// DOM is ready, getElementById("gocanvas") returns null and getContext
// panics with "syscall/js: call of Value.Call on null". gpu.initWebGL, called
// from Run once the canvas exists, fills it.
type renderer struct {
	// width and height are the canvas BACKING STORE size in device pixels,
	// which is not the element's CSS size — see sizeCanvasToViewport.
	width, height int

	program js.Value
	// lines is pkg/linedraw on the page's GL: the trace program, and the
	// passes a wide line is drawn in. lineWidth is the Line knob, and vpW and
	// vpH the viewport the trace draws in, which a pass is moved across.
	lines     *linedraw.Drawer
	lgl       *linedraw.WebGL
	lineWidth int
	vpW, vpH  int
	vpX, vpY  int
	vbuf      js.Value // vertex buffer
	ibuf      js.Value // index buffer, for the indexed geometry path

	// verts and indices are the geometry last uploaded, kept for the
	// gradient-range scan and for anything that re-reads the frame.
	verts   []float32
	indices []uint16
	// indexMode is how the last indexed draw joined indices — lines,
	// triangles — which is what says which of its vertices make an edge.
	indexMode js.Value

	// stride is the number of floats per vertex in verts, set by whichever
	// upload path last ran: 4 for interleaved attractor data (x,y,z,t) via
	// gpu.uploadVerticesOnly, 3 for packed xyz indexed geometry via
	// uploadBuffersIndexed. updateGradientRange reads it so it scans the
	// right stride instead of assuming 4, which would misread the range for
	// polyhedra and the other indexed modes.
	stride int

	// uploadSeq counts uploads into the vertex buffer.
	//
	// The gradient's extents are the only reader, and what they need to know
	// is whether the buffer they are about to scan belongs to the mode now on
	// screen or to the one before it. A mode name cannot answer that — the
	// mode has changed and the buffer has not — and emptiness cannot either,
	// because a mode that draws nothing on its first frames leaves the
	// previous model's vertices in place rather than clearing them. An upload
	// count answers it exactly.
	uploadSeq uint64

	// lastDrawn is how many vertices the last drawArrays actually asked for.
	// Pausing redraws without regenerating, and most modes fill the whole
	// trail buffer so `steps` is the same number — but a mode that draws
	// fewer (a turtle path shorter than its trail, a scatter still filling
	// up) would otherwise have the paused frame draw whatever stale vertices
	// were left beyond its own.
	lastDrawn int

	// ownColors is set while the vertices have colors of their own (linedraw.OwnColorSource),
	// and ownColorsNext by a model that is about to upload such.
	ownColors, ownColorsNext bool

	// lastTrace is the last trace drawn from uploadVerticesOnly: what a Grid
	// cell redraws when it shows the frame another cell just drew
	// (drawViewPasses). ok is cleared before the cells are drawn.
	lastTrace struct {
		mode     js.Value
		first, n int
		ok       bool
	}

	// staticDirty is set when a non-attractor mode's geometry needs
	// re-uploading (mode change or param change). uploadBuffersIndexed
	// clears it after the upload; the frames after that skip the
	// SliceToTypedArray and bufferData work and go straight to drawElements
	// with the still-bound buffers.
	staticDirty bool

	// gradientRange is what the gradient runs between: x, y and z, each from
	// and to, as last written to the program.
	gradientRange [6]float32

	// drawMode is the GL draw mode (LineStrip or Points), set once the GL
	// type constants are known.
	drawMode js.Value

	// vertU8 and vertF32 are one JS ArrayBuffer seen two ways, allocated
	// once and reused every frame to avoid GC pressure: CopyBytesToJS writes
	// through the bytes, bufferData reads the floats.
	vertU8  js.Value
	vertF32 js.Value
	// vertRoom is how many floats they hold.
	vertRoom int

	// dwell is the beam-dwell attribute; see uploadDwell.
	dwell dwellAttr
	// lights are the figure's own brightness at each vertex, for a beam's path
	// (uploadPath), or nil; lightsNext are the next upload's.
	lights, lightsNext []float32

	// proj is the projection matrix, kept so the textured program can be
	// fed the one the attractor program uses.
	proj mgl32.Mat4

	aPosition, aTrailT, aDwell js.Value // attribute locations
	u                          uniforms

	// The trace program's vertex arrays (setupVertexArrays): the trail, its
	// x,y,z,t with the dwell beside it; the beam, the same without the dwell;
	// and a static mesh, packed x,y,z with its index buffer. traceArray is
	// the one the last trail or beam draw used, which a pass drawing that
	// frame again binds.
	vaoTrail, vaoBeam, vaoStatic js.Value
	traceArray                   js.Value

	// ready is set once the shaders are linked and the uniforms located.
	ready bool
}

// uniforms are the main program's uniform locations, named for the GLSL
// uniform each one addresses (Mmatrix and Vmatrix become model and view).
//
// The ones written every frame, or by several passes in one, remember what
// they hold (uniformCached), so a write of the same value is not a call.
type uniforms struct {
	baseColor           uniformCached
	topColor, midColor  js.Value
	minX, maxX          js.Value
	minY, maxY          js.Value
	minZ, maxZ          js.Value
	gradientSource      uniformCached
	gradientColors      uniformCached
	gradientFreq        uniformCached
	gradientPhase       uniformCached
	gradientReverse     uniformCached
	palette             js.Value
	paletteShift        uniformCached
	paletteDrift        uniformCached
	audioLUT            js.Value
	dashDuty, dashCount uniformCached
	pointSize           js.Value
	depthCue            js.Value
	depthExtent         js.Value
	model, view, proj   js.Value
	trailHead           uniformCached
	splitZ, splitSide   js.Value
	// camera and cameraMap are the trace's camera source (linedraw
	// CameraSource): its sampler and how a point finds its place in it.
	camera, cameraMap, cameraShift js.Value
	backNegative                   uniformCached
}

// uniformCached is a uniform of the trace program and the value last written
// to it. A write of the value it already holds is skipped: each write is a
// call into JS, and most frames write what the last one did. Every write to
// one of these goes through its methods, or the value kept here is wrong.
type uniformCached struct {
	loc     js.Value
	v       [3]float32
	written bool
}

func (u *uniformCached) set1i(v int) {
	f := float32(v)
	if u.written && u.v[0] == f {
		return
	}
	u.v, u.written = [3]float32{f}, true
	glctx.GL.Call("uniform1i", u.loc, v)
}

func (u *uniformCached) set1f(v float32) {
	if u.written && u.v[0] == v {
		return
	}
	u.v, u.written = [3]float32{v}, true
	glctx.GL.Call("uniform1f", u.loc, v)
}

func (u *uniformCached) set3f(a, b, c float32) {
	if u.written && u.v == [3]float32{a, b, c} {
		return
	}
	u.v, u.written = [3]float32{a, b, c}, true
	glctx.GL.Call("uniform3f", u.loc, a, b, c)
}

// dwellAttr is the per-vertex beam-dwell brightness: how long the beam
// lingered at each point — mean step distance over local step distance,
// soft-clamped, so the trail reads like a real CRT trace (slow arcs glow,
// fast excursions ghost).
type dwellAttr struct {
	even bool // every vertex as bright, for lines that are no beam's path
	buf  []float32
	gl   js.Value // the GL buffer
	u8   js.Value // the JS copy, as bytes and as floats
	f32  js.Value
}

// gpu is the one main pipeline.
var gpu = renderer{stride: 4, staticDirty: true}

// sizeCanvasToViewport sizes the canvas BACKING STORE to CSS-viewport ×
// devicePixelRatio (capped at 3) while pinning the element's CSS size to CSS
// pixels — so HiDPI displays render the scope traces at native resolution
// instead of a soft 1× upscale. Reports whether a valid size was applied.
// width/height globals are backing-store pixels (aspect and NDC math are
// ratio-based, so both stay correct).
// canvasBox, when set, is the box the canvas is drawn in instead of the
// viewport: a window of its own, on the manual page.
var canvasBox func() (w, h int)

func (r *renderer) sizeCanvasToViewport() bool {
	// The VIEWPORT, not the body.
	//
	// documentElement.clientWidth/Height is the viewport minus any scrollbars,
	// which is exactly what a full-window backdrop wants. body.clientHeight is
	// the body's own content height, and the two are only equal while the page
	// cannot scroll. On a host whose document is taller than the window — a
	// catalog under the model — the body measurement sized the drawing buffer to
	// the whole document: a 2364x7908 canvas, six times the pixels needed, for a
	// picture that is only ever a window tall.
	cssW := dom.Doc.Get("documentElement").Get("clientWidth").Int()
	cssH := dom.Doc.Get("documentElement").Get("clientHeight").Int()
	if canvasBox != nil { // the canvas is in a window (manualwin_js.go)
		cssW, cssH = canvasBox()
	}
	if cssW <= 0 || cssH <= 0 {
		// A document with no layout yet; the body is the older fallback.
		cssW = dom.Doc.Get("body").Get("clientWidth").Int()
		cssH = dom.Doc.Get("body").Get("clientHeight").Int()
	}
	if cssW <= 0 || cssH <= 0 {
		return false
	}
	d := js.Global().Get("devicePixelRatio").Float()
	if d < 1 {
		d = 1
	} else if d > 3 {
		d = 3 // beyond 3× the fill cost outruns any visible sharpness gain
	}
	r.width = int(float64(cssW) * d)
	r.height = int(float64(cssH) * d)
	glctx.Canvas.Set("width", r.width)
	glctx.Canvas.Set("height", r.height)
	st := glctx.Canvas.Get("style")
	st.Set("width", strconv.Itoa(cssW)+"px")
	st.Set("height", strconv.Itoa(cssH)+"px")
	// The near-side canvas is the same picture on the other side of the panel,
	// so it is sized here rather than anywhere else — one place decides how big
	// a frame is, and a copy between two canvases of different sizes would be a
	// scale nobody asked for.
	near.size()
	return true
}

// setupVertexArrays records the trace program's three vertex layouts, once.
// A draw then binds one instead of pointing each attribute again.
func (r *renderer) setupVertexArrays() {
	gl := glctx.GL
	r.dwell.gl = gl.Call("createBuffer")

	r.vaoTrail = glctx.VertexArrayCreate()
	gl.Call("bindBuffer", glctx.Types.ArrayBuffer, r.vbuf)
	gl.Call("vertexAttribPointer", r.aPosition, 3, glctx.Types.Float, false, 16, 0)
	gl.Call("enableVertexAttribArray", r.aPosition)
	gl.Call("vertexAttribPointer", r.aTrailT, 1, glctx.Types.Float, false, 16, 12)
	gl.Call("enableVertexAttribArray", r.aTrailT)
	gl.Call("bindBuffer", glctx.Types.ArrayBuffer, r.dwell.gl)
	gl.Call("vertexAttribPointer", r.aDwell, 1, glctx.Types.Float, false, 0, 0)
	gl.Call("enableVertexAttribArray", r.aDwell)

	r.vaoBeam = glctx.VertexArrayCreate()
	gl.Call("bindBuffer", glctx.Types.ArrayBuffer, r.vbuf)
	gl.Call("vertexAttribPointer", r.aPosition, 3, glctx.Types.Float, false, 16, 0)
	gl.Call("enableVertexAttribArray", r.aPosition)
	gl.Call("vertexAttribPointer", r.aTrailT, 1, glctx.Types.Float, false, 16, 12)
	gl.Call("enableVertexAttribArray", r.aTrailT)

	r.vaoStatic = glctx.VertexArrayCreate()
	gl.Call("bindBuffer", glctx.Types.ArrayBuffer, r.vbuf)
	gl.Call("vertexAttribPointer", r.aPosition, 3, glctx.Types.Float, false, 0, 0)
	gl.Call("enableVertexAttribArray", r.aPosition)
	gl.Call("bindBuffer", glctx.Types.ElementArrayBuffer, r.ibuf)

	glctx.VertexArrayBind(r.vaoTrail)
	r.traceArray = r.vaoTrail
	gl.Call("bindBuffer", glctx.Types.ArrayBuffer, r.vbuf)
}

// bindTraceArray binds the vertex array the last trail or beam draw used,
// for a pass that draws that frame again.
func (r *renderer) bindTraceArray() {
	if r.traceArray.Truthy() {
		glctx.VertexArrayBind(r.traceArray)
	}
}

func (r *renderer) initWebGL() {
	dom.Init()
	// Sized before it has a context: after, the width and the height would each
	// have it give up its buffer and make another.
	if c := dom.Doc.Call("getElementById", "gocanvas"); c.Truthy() {
		glctx.Canvas = c
		r.sizeCanvasToViewport()
	}
	if !glctx.Init(dom.Doc.Call("getElementById", "gocanvas")) {
		// A missing canvas and a missing context are different failures. No
		// canvas means this is not the page we draw on — say nothing. A canvas
		// with no context means the browser cannot do it, which the user needs
		// telling about, because the alternative is a blank rectangle.
		if glctx.Canvas.Truthy() {
			js.Global().Call("alert", "This browser has no WebGL 2, which the 3D view needs. Try a current Chrome, Firefox or Safari, or turn on hardware acceleration.")
		}
		return
	}

	r.vbuf = glctx.GL.Call("createBuffer")
	r.ibuf = glctx.GL.Call("createBuffer")
}
