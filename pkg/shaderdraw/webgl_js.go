//go:build js && wasm

package shaderdraw

import "syscall/js"

// The WebGL 2 enums used here, from its specification.
const (
	wglArrayBuffer         = 0x8892
	wglBlend               = 0x0BE2
	wglClampToEdge         = 0x812F
	wglColorAttachment0    = 0x8CE0
	wglColorBufferBit      = 0x4000
	wglColorClearValue     = 0x0C22
	wglCompileStatus       = 0x8B81
	wglCullFace            = 0x0B44
	wglCurrentProgram      = 0x8B8D
	wglDepthTest           = 0x0B71
	wglFragmentShader      = 0x8B30
	wglFramebuffer         = 0x8D40
	wglFramebufferBinding  = 0x8CA6
	wglFramebufferComplete = 0x8CD5
	wglHalfFloat           = 0x140B
	wglLinear              = 0x2601
	wglLinkStatus          = 0x8B82
	wglRGBA                = 0x1908
	wglRGBA16F             = 0x881A
	wglRGBA8               = 0x8058
	wglScissorTest         = 0x0C11
	wglActiveTexture       = 0x84E0
	wglTexture0            = 0x84C0
	wglTexture2D           = 0x0DE1
	wglTextureBinding2D    = 0x8069
	wglTextureMagFilter    = 0x2800
	wglTextureMinFilter    = 0x2801
	wglTextureWrapS        = 0x2802
	wglTextureWrapT        = 0x2803
	wglTriangles           = 0x0004
	wglUnpackFlipY         = 0x9240
	wglUnsignedByte        = 0x1401
	wglVertexArrayBinding  = 0x85B5
	wglVertexShader        = 0x8B31
	wglViewport            = 0x0BA2
)

// WebGL is a GL on a WebGL 2 context that is the page's own: Begin keeps
// the state the page drew with and End puts it back, and the output a
// Drawer draws into is the framebuffer and viewport bound at Begin.
type WebGL struct {
	gl      js.Value
	vao     js.Value
	floatOK bool
	bytes   js.Value // an upload's bytes, grown as needed

	saved struct {
		prog, vao, fb js.Value
		viewport      [4]int
		active        int
		tex           [maxUnits]js.Value
		depth, blend  bool
		scissor, cull bool
		clearColor    js.Value
	}
}

// maxUnits is the most texture units a pass binds and Begin keeps.
const maxUnits = 12

// NewWebGL is a GL on the WebGL 2 context gl.
func NewWebGL(gl js.Value) *WebGL {
	w := &WebGL{gl: gl, vao: gl.Call("createVertexArray")}
	w.floatOK = gl.Call("getExtension", "EXT_color_buffer_float").Truthy()
	return w
}

// Begin keeps the page's GL state, and the framebuffer and viewport a
// Drawer's output is.
func (w *WebGL) Begin() {
	gl, s := w.gl, &w.saved
	s.prog = gl.Call("getParameter", wglCurrentProgram)
	s.vao = gl.Call("getParameter", wglVertexArrayBinding)
	s.fb = gl.Call("getParameter", wglFramebufferBinding)
	vp := gl.Call("getParameter", wglViewport)
	for i := range s.viewport {
		s.viewport[i] = vp.Index(i).Int()
	}
	s.active = gl.Call("getParameter", wglActiveTexture).Int()
	for i := range s.tex {
		gl.Call("activeTexture", wglTexture0+i)
		s.tex[i] = gl.Call("getParameter", wglTextureBinding2D)
	}
	s.depth = gl.Call("isEnabled", wglDepthTest).Bool()
	s.blend = gl.Call("isEnabled", wglBlend).Bool()
	s.scissor = gl.Call("isEnabled", wglScissorTest).Bool()
	s.cull = gl.Call("isEnabled", wglCullFace).Bool()
	s.clearColor = gl.Call("getParameter", wglColorClearValue)
	gl.Call("disable", wglDepthTest)
	gl.Call("disable", wglBlend)
	gl.Call("disable", wglScissorTest)
	gl.Call("disable", wglCullFace)
	gl.Call("bindVertexArray", w.vao)
}

// Size is the output's size: the viewport bound at Begin.
func (w *WebGL) Size() (int, int) { return w.saved.viewport[2], w.saved.viewport[3] }

// Viewport is the viewport bound at the last Begin: its corner and size.
func (w *WebGL) Viewport() (x, y, width, height int) {
	v := w.saved.viewport
	return v[0], v[1], v[2], v[3]
}

// End puts back the state Begin kept.
func (w *WebGL) End() {
	gl, s := w.gl, &w.saved
	for i := range s.tex {
		gl.Call("activeTexture", wglTexture0+i)
		gl.Call("bindTexture", wglTexture2D, s.tex[i])
	}
	gl.Call("activeTexture", s.active)
	gl.Call("bindFramebuffer", wglFramebuffer, s.fb)
	gl.Call("viewport", s.viewport[0], s.viewport[1], s.viewport[2], s.viewport[3])
	gl.Call("useProgram", s.prog)
	gl.Call("bindVertexArray", s.vao)
	c := s.clearColor
	gl.Call("clearColor", c.Index(0), c.Index(1), c.Index(2), c.Index(3))
	for c, on := range map[int]bool{wglDepthTest: s.depth, wglBlend: s.blend, wglScissorTest: s.scissor, wglCullFace: s.cull} {
		if on {
			gl.Call("enable", c)
		}
	}
}

func (w *WebGL) shaderOf(kind int, src string) (js.Value, string, bool) {
	sh := w.gl.Call("createShader", kind)
	w.gl.Call("shaderSource", sh, src)
	w.gl.Call("compileShader", sh)
	if !w.gl.Call("getShaderParameter", sh, wglCompileStatus).Bool() {
		log := w.gl.Call("getShaderInfoLog", sh).String()
		w.gl.Call("deleteShader", sh)
		return js.Null(), log, false
	}
	return sh, "", true
}

// ProgramNew implements GL.
func (w *WebGL) ProgramNew(fragment string) (any, string, bool) {
	vs, log, ok := w.shaderOf(wglVertexShader, VertexShader)
	if !ok {
		return nil, log, false
	}
	fs, log, ok := w.shaderOf(wglFragmentShader, fragment)
	if !ok {
		w.gl.Call("deleteShader", vs)
		return nil, log, false
	}
	p := w.gl.Call("createProgram")
	w.gl.Call("attachShader", p, vs)
	w.gl.Call("attachShader", p, fs)
	w.gl.Call("linkProgram", p)
	w.gl.Call("deleteShader", vs)
	w.gl.Call("deleteShader", fs)
	if !w.gl.Call("getProgramParameter", p, wglLinkStatus).Bool() {
		log := w.gl.Call("getProgramInfoLog", p).String()
		w.gl.Call("deleteProgram", p)
		return nil, log, false
	}
	return p, "", true
}

// ProgramDelete implements GL.
func (w *WebGL) ProgramDelete(p any) { w.gl.Call("deleteProgram", p.(js.Value)) }

// ProgramUse implements GL.
func (w *WebGL) ProgramUse(p any) { w.gl.Call("useProgram", p.(js.Value)) }

// UniformLocation implements GL.
func (w *WebGL) UniformLocation(p any, name string) (any, bool) {
	l := w.gl.Call("getUniformLocation", p.(js.Value), name)
	return l, l.Truthy()
}

// Uniform1f implements GL.
func (w *WebGL) Uniform1f(l any, v float32) { w.gl.Call("uniform1f", l.(js.Value), v) }

// Uniform1i implements GL.
func (w *WebGL) Uniform1i(l any, v int) { w.gl.Call("uniform1i", l.(js.Value), v) }

// Uniform2f implements GL.
func (w *WebGL) Uniform2f(l any, a, b float32) { w.gl.Call("uniform2f", l.(js.Value), a, b) }

// Uniform3f implements GL.
func (w *WebGL) Uniform3f(l any, a, b, c float32) { w.gl.Call("uniform3f", l.(js.Value), a, b, c) }

// Uniform4f implements GL.
func (w *WebGL) Uniform4f(l any, a, b, c, d float32) {
	w.gl.Call("uniform4f", l.(js.Value), a, b, c, d)
}

// TextureNew implements GL.
func (w *WebGL) TextureNew(width, height int, float bool) any {
	gl := w.gl
	t := gl.Call("createTexture")
	gl.Call("activeTexture", wglTexture0)
	gl.Call("bindTexture", wglTexture2D, t)
	gl.Call("pixelStorei", wglUnpackFlipY, false)
	if float && w.floatOK {
		gl.Call("texImage2D", wglTexture2D, 0, wglRGBA16F, width, height, 0, wglRGBA, wglHalfFloat, js.Null())
	} else {
		gl.Call("texImage2D", wglTexture2D, 0, wglRGBA8, width, height, 0, wglRGBA, wglUnsignedByte, js.Null())
	}
	gl.Call("texParameteri", wglTexture2D, wglTextureMinFilter, wglLinear)
	gl.Call("texParameteri", wglTexture2D, wglTextureMagFilter, wglLinear)
	gl.Call("texParameteri", wglTexture2D, wglTextureWrapS, wglClampToEdge)
	gl.Call("texParameteri", wglTexture2D, wglTextureWrapT, wglClampToEdge)
	return t
}

// TextureUpload implements GL.
func (w *WebGL) TextureUpload(t any, width, height int, rgba []byte) {
	if !w.bytes.Truthy() || w.bytes.Get("length").Int() < len(rgba) {
		w.bytes = js.Global().Get("Uint8Array").New(max(len(rgba), 1<<16))
	}
	js.CopyBytesToJS(w.bytes, rgba)
	view := w.bytes.Call("subarray", 0, len(rgba))
	gl := w.gl
	gl.Call("activeTexture", wglTexture0)
	gl.Call("bindTexture", wglTexture2D, t.(js.Value))
	gl.Call("pixelStorei", wglUnpackFlipY, false)
	gl.Call("texSubImage2D", wglTexture2D, 0, 0, 0, width, height, wglRGBA, wglUnsignedByte, view)
}

// TextureDelete implements GL.
func (w *WebGL) TextureDelete(t any) { w.gl.Call("deleteTexture", t.(js.Value)) }

// TextureBind implements GL.
func (w *WebGL) TextureBind(unit int, t any) {
	w.gl.Call("activeTexture", wglTexture0+unit)
	w.gl.Call("bindTexture", wglTexture2D, t.(js.Value))
}

// FramebufferNew implements GL.
func (w *WebGL) FramebufferNew(t any) any {
	gl := w.gl
	fb := gl.Call("createFramebuffer")
	gl.Call("bindFramebuffer", wglFramebuffer, fb)
	gl.Call("framebufferTexture2D", wglFramebuffer, wglColorAttachment0, wglTexture2D, t.(js.Value), 0)
	if gl.Call("checkFramebufferStatus", wglFramebuffer).Int() != wglFramebufferComplete {
		gl.Call("deleteFramebuffer", fb)
		return nil
	}
	return fb
}

// FramebufferDelete implements GL.
func (w *WebGL) FramebufferDelete(fb any) { w.gl.Call("deleteFramebuffer", fb.(js.Value)) }

// DrawInto implements GL: nil is the framebuffer and viewport Begin kept.
func (w *WebGL) DrawInto(fb any, width, height int) {
	if fb == nil {
		s := &w.saved
		w.gl.Call("bindFramebuffer", wglFramebuffer, s.fb)
		w.gl.Call("viewport", s.viewport[0], s.viewport[1], s.viewport[2], s.viewport[3])
		return
	}
	w.gl.Call("bindFramebuffer", wglFramebuffer, fb.(js.Value))
	w.gl.Call("viewport", 0, 0, width, height)
}

// Clear implements GL.
func (w *WebGL) Clear() {
	w.gl.Call("clearColor", 0, 0, 0, 0)
	w.gl.Call("clear", wglColorBufferBit)
}

// Fullscreen implements GL.
func (w *WebGL) Fullscreen() { w.gl.Call("drawArrays", wglTriangles, 0, 3) }

// FloatTargets implements GL.
func (w *WebGL) FloatTargets() bool { return w.floatOK }
