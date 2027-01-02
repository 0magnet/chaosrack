//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/rasterview"

	"github.com/go-gl/mathgl/mgl32"
)

// Textured rendering pipeline. A second shader program (texp.program) draws
// geometry with a sampled 2D texture instead of the attractor's gradient
// coloring, reusing the same P/V/M matrices so textured models rotate,
// zoom, and auto-rotate exactly like every other model. It backs both the
// spectrogram plane-model (Stage 2) and the "spectrogram skin" on surface
// models (Stage 3). All state lives here so the attractor pipeline in
// render.go stays untouched.

const texVertShaderSrc = `#version 300 es
	in vec3 aPos;
	in vec2 aUV;
	uniform mat4 Pmatrix;
	uniform mat4 Vmatrix;
	uniform mat4 Mmatrix;
	out vec2 vUV;
	void main(void) {
		gl_Position = Pmatrix * Vmatrix * Mmatrix * vec4(aPos, 1.0);
		vUV = aUV;
	}
`

const texFragShaderSrc = `#version 300 es
	precision mediump float;
	in vec2 vUV;
	out vec4 fragColor;
	uniform sampler2D uSampler;
	uniform float uOffset;
	uniform sampler2D uLUT;
	uniform float uLUTOn;
	uniform float uAverageW;
	uniform float uHole;
	uniform float uClear;
	void main(void) {
		// uOffset scrolls the time axis so the newest column sits at the
		// right edge (u=1); wrap keeps the ring-buffer texture seamless.
		// The right edge itself is not wrapped: it is the end of a palette.
		float u = vUV.x + uOffset;
		if (u < 0.0 || u > 1.0) u = mod(u, 1.0);
		vec4 c = texture(uSampler, vec2(u, vUV.y));
		// A pixel spanning several columns of a scrolling texture is their
		// average, or the columns it lands on change as they scroll by.
		float span = (abs(dFdx(vUV.x)) + abs(dFdy(vUV.x))) * uAverageW;
		if (span > 1.0) {
			float n = min(ceil(span), 8.0);
			c = vec4(0.0);
			for (int i = 0; i < 8; i++) {
				if (float(i) >= n) { break; }
				float o = ((float(i) + 0.5) / n - 0.5) * span / uAverageW;
				c += texture(uSampler, vec2(mod(vUV.x + uOffset + o, 1.0), vUV.y));
			}
			c /= n;
		}
		// A backdrop in a palette of its own: its brightness, through the map.
		if (uLUTOn > 0.5) {
			float l = dot(c.rgb, vec3(0.299, 0.587, 0.114));
			c = vec4(texture(uLUT, vec2(l, 0.5)).rgb, c.a);
		}
		// What is black is clear, and what is dark nearly so.
		if (uClear > 0.5) c.a = min(2.0 * max(c.r, max(c.g, c.b)), 1.0);
		if (c.a < uHole) discard;
		fragColor = c;
	}
`

// texturedPipe is the textured program the spectrogram, recurrence plot and
// terminals are drawn with: its locations, its planes, and the matrix
// scratch.
type texturedPipe struct {
	program     js.Value
	posLoc      js.Value
	uvLoc       js.Value
	uSamplerLoc js.Value
	uOffsetLoc  js.Value
	uLUTLoc     js.Value
	uLUTOnLoc   js.Value
	uAverageLoc js.Value
	uHoleLoc    js.Value
	uClearLoc   js.Value
	pmatLoc     js.Value
	vmatLoc     js.Value
	mmatLoc     js.Value
	ready       bool

	// Unit plane (two triangles, TRIANGLE_STRIP) with interleaved
	// pos(x,y,z) + uv(u,v). Half-extents give a ~5:3 landscape rectangle;
	// v=0 is the bottom edge so it lines up with the spectrogram's 0 Hz.
	planeArray js.Value
	planeReady bool

	// The same plane at 1:1. A spectrogram is time against frequency and the
	// landscape rectangle suits it; a recurrence matrix is time against the
	// SAME time, and on a stretched quad its 45° diagonal — the one line that
	// is always lit, and the reference every other feature is read against —
	// would not come out at 45°.
	sqArray js.Value
	sqReady bool

	// Persistent 64-byte scratch for matrix uniform uploads — created once, so
	// per-frame matrix uploads allocate no JS objects (same pattern as the
	// gpu.vertU8/gpu.vertF32 vertex scratch). WebGL copies uniform data during
	// the uniformMatrix4fv call, so reusing one buffer across consecutive uploads
	// in a frame is safe.
	matU8  js.Value
	matF32 js.Value

	// aspectQuads holds one quad (newTexQuad) per shape, keyed by aspect × 1000.
	//
	// Cached because a quad is a GL buffer, and building one per frame would leak
	// a buffer per frame. There are only ever a handful of distinct shapes: one per
	// source canvas.
	aspectQuads map[int]js.Value
}

var texp = texturedPipe{
	aspectQuads: map[int]js.Value{},
}

var (

	// frameNowMs is the current frame's rAF timestamp, published by
	// renderLoop so generateForMode-driven modes (spectrogram) can pace
	// themselves by wall-clock time.
	frameNowMs float64
)

const (
	planeHalfW = 2.5
	planeHalfH = 1.5
)

func (t *texturedPipe) setupTexShaders() {
	vs := glctx.GL.Call("createShader", glctx.Types.VertexShader)
	glctx.GL.Call("shaderSource", vs, texVertShaderSrc)
	glctx.GL.Call("compileShader", vs)
	fs := glctx.GL.Call("createShader", glctx.Types.FragmentShader)
	glctx.GL.Call("shaderSource", fs, texFragShaderSrc)
	glctx.GL.Call("compileShader", fs)

	t.program = glctx.GL.Call("createProgram")
	glctx.GL.Call("attachShader", t.program, vs)
	glctx.GL.Call("attachShader", t.program, fs)
	glctx.GL.Call("linkProgram", t.program)

	t.posLoc = glctx.GL.Call("getAttribLocation", t.program, "aPos")
	t.uvLoc = glctx.GL.Call("getAttribLocation", t.program, "aUV")
	t.uSamplerLoc = glctx.GL.Call("getUniformLocation", t.program, "uSampler")
	t.uOffsetLoc = glctx.GL.Call("getUniformLocation", t.program, "uOffset")
	t.uLUTLoc = glctx.GL.Call("getUniformLocation", t.program, "uLUT")
	t.uLUTOnLoc = glctx.GL.Call("getUniformLocation", t.program, "uLUTOn")
	t.uAverageLoc = glctx.GL.Call("getUniformLocation", t.program, "uAverageW")
	t.uHoleLoc = glctx.GL.Call("getUniformLocation", t.program, "uHole")
	t.uClearLoc = glctx.GL.Call("getUniformLocation", t.program, "uClear")
	t.pmatLoc = glctx.GL.Call("getUniformLocation", t.program, "Pmatrix")
	t.vmatLoc = glctx.GL.Call("getUniformLocation", t.program, "Vmatrix")
	t.mmatLoc = glctx.GL.Call("getUniformLocation", t.program, "Mmatrix")
	// Every draw samples unit 0, so the sampler is told once.
	glctx.GL.Call("useProgram", t.program)
	glctx.GL.Call("uniform1i", t.uSamplerLoc, 0)
	glctx.GL.Call("useProgram", gpu.program)
	t.ready = true
}

func (t *texturedPipe) initTexPlane() {
	if t.planeReady {
		return
	}
	t.planeArray = newTexQuad(planeHalfW, planeHalfH)
	t.planeReady = true
}

func (t *texturedPipe) initTexSquare() {
	if t.sqReady {
		return
	}
	// Half-extent matched to the plane's height, so switching between the
	// spectrogram and the recurrence plot does not change how much of the
	// viewport the picture fills.
	t.sqArray = newTexQuad(planeHalfH, planeHalfH)
	t.sqReady = true
}

// newTexQuad builds one TRIANGLE_STRIP quad (BL, BR, TL, TR) of interleaved
// x,y,z,u,v, and returns the vertex array that draws it through texp.program.
// v=0 is the bottom edge so it lines up with the spectrogram's 0 Hz.
func newTexQuad(hw, hh float32) js.Value {
	verts := []float32{
		-hw, -hh, 0, 0, 0,
		hw, -hh, 0, 1, 0,
		-hw, hh, 0, 0, 1,
		hw, hh, 0, 1, 1,
	}
	vao := glctx.VertexArrayCreate()
	buf := glctx.GL.Call("createBuffer")
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, buf)
	glctx.GL.Call("bufferData", glctx.Types.ArrayBuffer, glctx.SliceToTypedArray(verts), glctx.Types.StaticDraw)
	texp.pointAttributes()
	return vao
}

// pointAttributes points texp.program's attributes at the bound buffer, laid
// out as newTexQuad lays it: 20 bytes a vertex, 3 floats of position and 2
// of texture coordinate. It is recorded in whichever vertex array is bound.
func (t *texturedPipe) pointAttributes() {
	glctx.GL.Call("vertexAttribPointer", t.posLoc, 3, glctx.Types.Float, false, 20, 0)
	glctx.GL.Call("enableVertexAttribArray", t.posLoc)
	glctx.GL.Call("vertexAttribPointer", t.uvLoc, 2, glctx.Types.Float, false, 20, 12)
	glctx.GL.Call("enableVertexAttribArray", t.uvLoc)
}

// mat4ToTyped returns a JS Float32Array holding the matrix for uniform
// upload, reusing one persistent typed array.
func (t *texturedPipe) mat4ToTyped(m *mgl32.Mat4) js.Value {
	if t.matU8.IsUndefined() {
		t.matU8 = js.Global().Get("Uint8Array").New(64)
		t.matF32 = js.Global().Get("Float32Array").New(t.matU8.Get("buffer"), 0, 16)
	}
	buf := (*[16]float32)(unsafe.Pointer(m)) //nolint:gosec // reinterpreting a typed slice as its backing bytes to cross into JS without a second copy
	js.CopyBytesToJS(t.matU8, glctx.Bytes((*buf)[:]))
	return t.matF32
}

// useTexProgram activates texp.program and uploads the current P/V/M
// matrices to it. Call before any textured draw.
func (t *texturedPipe) useTexProgram() {
	glctx.GL.Call("useProgram", t.program)
	glctx.GL.Call("uniformMatrix4fv", t.pmatLoc, false, t.mat4ToTyped(&gpu.proj))
	glctx.GL.Call("uniformMatrix4fv", t.vmatLoc, false, t.mat4ToTyped(&view.viewMat))
	glctx.GL.Call("uniformMatrix4fv", t.mmatLoc, false, t.mat4ToTyped(&view.modelMat))
}

// drawTexturedPlane draws the unit plane with the given texture and scroll
// offset through texp.program (and thus the shared camera/rotation state).
func (t *texturedPipe) drawTexturedPlane(texture js.Value, offset float32) {
	if !t.ready {
		return
	}
	t.initTexPlane()
	t.useTexProgram()

	// "Fill" switch: map the plane's extents straight to clip space (face-on,
	// filling the canvas) instead of the rotatable 3D placement.
	if spect.fill {
		fill := mgl32.Ident4()
		fill[0] = 1.0 / planeHalfW
		fill[5] = 1.0 / planeHalfH
		id := mgl32.Ident4()
		glctx.GL.Call("uniformMatrix4fv", t.pmatLoc, false, t.mat4ToTyped(&fill))
		glctx.GL.Call("uniformMatrix4fv", t.vmatLoc, false, t.mat4ToTyped(&id))
		glctx.GL.Call("uniformMatrix4fv", t.mmatLoc, false, t.mat4ToTyped(&id))
	}

	t.drawTexQuad(t.planeArray, texture, offset)
}

// drawTexturedSquare draws the 1:1 quad with the given texture and no scroll
// offset — for a texture whose two axes are the same axis (pkg/recurrence).
func (t *texturedPipe) drawTexturedSquare(texture js.Value) {
	if !t.ready {
		return
	}
	t.initTexSquare()
	t.useTexProgram()
	t.drawTexQuad(t.sqArray, texture, 0)
}

// drawTexturedAspect draws a texture on a quad of ITS OWN SHAPE.
//
// drawTexturedSquare puts everything on a 1:1 quad, which is right for a
// recurrence plot — whose two axes are the same axis — and wrong for anything
// that is a picture of something. A 1920×999 desktop on a square quad is a
// desktop squashed to half its width, and the giveaway is the text: letters go
// tall and narrow before anything else looks wrong.
//
// The height is kept and the width follows, so switching between these modes
// does not change how much of the viewport is filled vertically.
func (t *texturedPipe) drawTexturedAspect(texture js.Value, aspect float32) {
	if !t.ready {
		return
	}
	if aspect <= 0 || math.IsInf(float64(aspect), 0) || math.IsNaN(float64(aspect)) {
		t.drawTexturedSquare(texture)
		return
	}
	key := int(aspect*1000 + 0.5)
	quad, ok := t.aspectQuads[key]
	if !ok {
		quad = newTexQuad(planeHalfH*aspect, planeHalfH)
		t.aspectQuads[key] = quad
	}
	t.useTexProgram()
	t.drawTexQuad(quad, texture, 0)
}

// canvasAspect is a canvas's width over its height, or zero if it has neither.
func canvasAspect(cv js.Value) float32 {
	if !cv.Truthy() {
		return 0
	}
	w := cv.Get("width").Float()
	h := cv.Get("height").Float()
	if w <= 0 || h <= 0 {
		return 0
	}
	return float32(w / h)
}

// drawTexQuad binds one quad's vertex array (newTexQuad) and the texture and
// draws it. Assumes texp.program is current and its matrices are already
// uploaded.
func (t *texturedPipe) drawTexQuad(quad, texture js.Value, offset float32) {
	glctx.VertexArrayBind(quad)
	glctx.GL.Call("activeTexture", glctx.Types.Texture0)
	glctx.GL.Call("bindTexture", glctx.Types.Texture2D, texture)
	glctx.GL.Call("uniform1f", t.uOffsetLoc, float64(offset))
	t.setAverage(texture)
	t.setLUT()

	glctx.GL.Call("drawArrays", glctx.Types.TriangleStrip, 0, 4)
}

// drawTexturedMesh draws an indexed triangle mesh (interleaved pos+uv,
// stride 20) with the given texture and scroll offset through texp.program,
// so it shares the camera/rotation state. Used for the spectrogram skin
// on surface models. mesh is a vertex array holding the mesh's buffer, its
// attribute pointers (pointAttributes) and its index buffer.
func (t *texturedPipe) drawTexturedMesh(mesh js.Value, idxCount int, texture js.Value, offset float32) {
	if !t.ready || idxCount == 0 {
		return
	}
	t.useTexProgram()
	glctx.VertexArrayBind(mesh)
	glctx.GL.Call("activeTexture", glctx.Types.Texture0)
	glctx.GL.Call("bindTexture", glctx.Types.Texture2D, texture)
	glctx.GL.Call("uniform1f", t.uOffsetLoc, float64(offset))
	t.setAverage(texture)
	t.setLUT()

	glctx.GL.Call("drawElements", glctx.Types.Triangles, idxCount, glctx.Types.UnsignedShort, 0)
}

// setLUT tells the shader whether this draw is a backdrop recolored by its
// own palette, and binds that palette if it is (backlayer_js.go).
func (t *texturedPipe) setLUT() {
	if !back.bindLUT() {
		glctx.GL.Call("uniform1f", t.uLUTOnLoc, 0)
		return
	}
	glctx.GL.Call("uniform1f", t.uLUTOnLoc, 1)
	glctx.GL.Call("uniform1i", t.uLUTLoc, backLUTUnit)
}

// setAverage has the shader average across each pixel's span of the
// spectrogram's texture, the one that scrolls, and sample anything else as
// it is: the recurrence plot's cells and a terminal's text stay sharp.
func (t *texturedPipe) setAverage(texture js.Value) {
	w := 0.0
	if spect.texture.Truthy() && texture.Equal(spect.texture) {
		w = spectTexW
	}
	glctx.GL.Call("uniform1f", t.uAverageLoc, w)
}

// holesDraw draws a picture that has holes, or as it is where it has none.
func (t *texturedPipe) holesDraw(holes bool, draw func()) {
	if !holes {
		draw()
		return
	}
	t.holeSet(rasterview.HoleAlpha / 255.0)
	holesBlend(true, draw)
	t.holeSet(0)
}

// clearDraw has draw draw pictures whose black is clear.
func (t *texturedPipe) clearDraw(draw func()) {
	t.holeSet(1. / 255)
	glctx.GL.Call("uniform1f", t.uClearLoc, 1)
	holesBlend(true, draw)
	t.holeSet(0)
	glctx.GL.Call("uniform1f", t.uClearLoc, 0)
}

// holeSet leaves out of what is drawn next all that is less opaque than least, so
// that what is behind it is seen.
func (t *texturedPipe) holeSet(least float64) {
	glctx.GL.Call("useProgram", t.program)
	glctx.GL.Call("uniform1f", t.uHoleLoc, least)
}
