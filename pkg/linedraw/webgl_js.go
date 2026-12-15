//go:build js && wasm

package linedraw

import (
	"syscall/js"
	"unsafe"
)

// The WebGL 2 enums used here, from its specification.
const (
	wglArrayBuffer        = 0x8892
	wglArrayBufferBinding = 0x8894
	wglElementArrayBuffer = 0x8893
	wglDynamicDraw        = 0x88E8
	wglStreamDraw         = 0x88E0
	wglFloat              = 0x1406
	wglUnsignedShort      = 0x1403
	wglCompileStatus      = 0x8B81
	wglLinkStatus         = 0x8B82
	wglVertexShader       = 0x8B31
	wglFragmentShader     = 0x8B30
	wglCurrentProgram     = 0x8B8D
	wglVertexArrayBinding = 0x85B5
	wglActiveTexture      = 0x84E0
	wglTexture0           = 0x84C0
	wglTexture2D          = 0x0DE1
	wglTextureBinding2D   = 0x8069
	wglTextureMinFilter   = 0x2801
	wglTextureMagFilter   = 0x2800
	wglTextureWrapS       = 0x2802
	wglTextureWrapT       = 0x2803
	wglLinear             = 0x2601
	wglClampToEdge        = 0x812F
	wglRGBA               = 0x1908
	wglRGBA8              = 0x8058
	wglUnsignedByte       = 0x1401
	wglUnpackFlipY        = 0x9240
	wglBlend              = 0x0BE2
	wglBlendSrcRGB        = 0x80C9
	wglBlendDstRGB        = 0x80C8
	wglBlendSrcAlpha      = 0x80CB
	wglBlendDstAlpha      = 0x80CA
	wglOne                = 1
)

// WebGL is a GL on the page's own WebGL 2 context: Begin keeps the state
// the page draws with, End puts it back.
type WebGL struct {
	gl     js.Value
	floats js.Value // an upload's floats, grown as needed
	bytes  js.Value

	saved struct {
		prog, vao, buf, tex js.Value
		active              int
	}
	blend struct {
		on                   bool
		src, dst, srcA, dstA int
	}
}

// NewWebGL is a GL on the WebGL 2 context gl.
func NewWebGL(gl js.Value) *WebGL { return &WebGL{gl: gl} }

// Begin keeps the program, vertex array, array buffer and palette unit
// the page has bound.
func (w *WebGL) Begin() {
	gl, s := w.gl, &w.saved
	s.prog = gl.Call("getParameter", wglCurrentProgram)
	s.vao = gl.Call("getParameter", wglVertexArrayBinding)
	s.buf = gl.Call("getParameter", wglArrayBufferBinding)
	s.active = gl.Call("getParameter", wglActiveTexture).Int()
	gl.Call("activeTexture", wglTexture0+PaletteUnit)
	s.tex = gl.Call("getParameter", wglTextureBinding2D)
	gl.Call("activeTexture", s.active)
}

// End puts back what Begin kept.
func (w *WebGL) End() {
	gl, s := w.gl, &w.saved
	gl.Call("activeTexture", wglTexture0+PaletteUnit)
	gl.Call("bindTexture", wglTexture2D, s.tex)
	gl.Call("activeTexture", s.active)
	gl.Call("useProgram", s.prog)
	gl.Call("bindVertexArray", s.vao)
	gl.Call("bindBuffer", wglArrayBuffer, s.buf)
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
func (w *WebGL) ProgramNew(vertex, fragment string) (any, string, bool) {
	vs, log, ok := w.shaderOf(wglVertexShader, vertex)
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

// Uniform3f implements GL.
func (w *WebGL) Uniform3f(l any, a, b, c float32) { w.gl.Call("uniform3f", l.(js.Value), a, b, c) }

// UniformMatrix4 implements GL.
func (w *WebGL) UniformMatrix4(l any, m *[16]float32) {
	w.gl.Call("uniformMatrix4fv", l.(js.Value), false, w.floatsOf(m[:]))
}

// floatsOf is v in a Float32Array that is w's until the next call.
func (w *WebGL) floatsOf(v []float32) js.Value {
	if !w.floats.Truthy() || w.floats.Get("length").Int() < len(v) {
		w.floats = js.Global().Get("Float32Array").New(max(len(v), 1<<12))
		w.bytes = js.Global().Get("Uint8Array").New(w.floats.Get("buffer"))
	}
	js.CopyBytesToJS(w.bytes, floatBytes(v))
	return w.floats.Call("subarray", 0, len(v))
}

// BufferNew implements GL.
func (w *WebGL) BufferNew() any { return w.gl.Call("createBuffer") }

// BufferDelete implements GL.
func (w *WebGL) BufferDelete(b any) { w.gl.Call("deleteBuffer", b.(js.Value)) }

// ArrayData implements GL.
func (w *WebGL) ArrayData(b any, v []float32) {
	w.gl.Call("bindBuffer", wglArrayBuffer, b.(js.Value))
	w.gl.Call("bufferData", wglArrayBuffer, w.floatsOf(v), wglStreamDraw)
}

// ArrayAlloc implements GL.
func (w *WebGL) ArrayAlloc(b any, floats int) {
	w.gl.Call("bindBuffer", wglArrayBuffer, b.(js.Value))
	w.gl.Call("bufferData", wglArrayBuffer, 4*floats, wglDynamicDraw)
}

// ArraySubData implements GL.
func (w *WebGL) ArraySubData(b any, offset int, v []float32) {
	w.gl.Call("bindBuffer", wglArrayBuffer, b.(js.Value))
	w.gl.Call("bufferSubData", wglArrayBuffer, 4*offset, w.floatsOf(v))
}

// IndexData implements GL.
func (w *WebGL) IndexData(b any, idx []uint16) {
	a := js.Global().Get("Uint16Array").New(len(idx))
	u8 := js.Global().Get("Uint8Array").New(a.Get("buffer"))
	bs := make([]byte, 2*len(idx))
	for i, v := range idx {
		bs[2*i], bs[2*i+1] = byte(v&0xff), byte(v>>8) //nolint:gosec // the two bytes of v
	}
	js.CopyBytesToJS(u8, bs)
	w.gl.Call("bindBuffer", wglElementArrayBuffer, b.(js.Value))
	w.gl.Call("bufferData", wglElementArrayBuffer, a, wglStreamDraw)
}

// VertexArrayNew implements GL.
func (w *WebGL) VertexArrayNew() any { return w.gl.Call("createVertexArray") }

// VertexArrayDelete implements GL.
func (w *WebGL) VertexArrayDelete(va any) { w.gl.Call("deleteVertexArray", va.(js.Value)) }

// VertexArrayBind implements GL.
func (w *WebGL) VertexArrayBind(va any) {
	if va == nil {
		w.gl.Call("bindVertexArray", js.Null())
		return
	}
	w.gl.Call("bindVertexArray", va.(js.Value))
}

// AttribFloats implements GL.
func (w *WebGL) AttribFloats(loc, size, stride, offset int) {
	w.gl.Call("enableVertexAttribArray", loc)
	w.gl.Call("vertexAttribPointer", loc, size, wglFloat, false, 4*stride, 4*offset)
}

// DrawArrays implements GL.
func (w *WebGL) DrawArrays(m Mode, first, count int) {
	w.gl.Call("drawArrays", int(m), first, count)
}

// DrawElements implements GL.
func (w *WebGL) DrawElements(m Mode, count int) {
	w.gl.Call("drawElements", int(m), count, wglUnsignedShort, 0)
}

// TextureNew implements GL.
func (w *WebGL) TextureNew() any { return w.gl.Call("createTexture") }

// TextureDelete implements GL.
func (w *WebGL) TextureDelete(t any) { w.gl.Call("deleteTexture", t.(js.Value)) }

// TextureUpload implements GL.
func (w *WebGL) TextureUpload(t any, width, height int, rgba []byte) {
	gl := w.gl
	a := js.Global().Get("Uint8Array").New(len(rgba))
	js.CopyBytesToJS(a, rgba)
	gl.Call("activeTexture", wglTexture0)
	gl.Call("bindTexture", wglTexture2D, t.(js.Value))
	gl.Call("pixelStorei", wglUnpackFlipY, false)
	gl.Call("texImage2D", wglTexture2D, 0, wglRGBA8, width, height, 0, wglRGBA, wglUnsignedByte, a)
	gl.Call("texParameteri", wglTexture2D, wglTextureMinFilter, wglLinear)
	gl.Call("texParameteri", wglTexture2D, wglTextureMagFilter, wglLinear)
	gl.Call("texParameteri", wglTexture2D, wglTextureWrapS, wglClampToEdge)
	gl.Call("texParameteri", wglTexture2D, wglTextureWrapT, wglClampToEdge)
}

// TextureBind implements GL.
func (w *WebGL) TextureBind(unit int, t any) {
	w.gl.Call("activeTexture", wglTexture0+unit)
	w.gl.Call("bindTexture", wglTexture2D, t.(js.Value))
	w.gl.Call("activeTexture", wglTexture0)
}

// BlendAdd implements GL: on keeps the page's blending, off puts it back.
func (w *WebGL) BlendAdd(on bool) {
	gl, b := w.gl, &w.blend
	if on {
		b.on = gl.Call("isEnabled", wglBlend).Bool()
		b.src = gl.Call("getParameter", wglBlendSrcRGB).Int()
		b.dst = gl.Call("getParameter", wglBlendDstRGB).Int()
		b.srcA = gl.Call("getParameter", wglBlendSrcAlpha).Int()
		b.dstA = gl.Call("getParameter", wglBlendDstAlpha).Int()
		gl.Call("enable", wglBlend)
		gl.Call("blendFuncSeparate", wglOne, wglOne, wglOne, wglOne)
		return
	}
	gl.Call("blendFuncSeparate", b.src, b.dst, b.srcA, b.dstA)
	if !b.on {
		gl.Call("disable", wglBlend)
	}
}

// floatBytes is v's bytes, little-endian as wasm is.
func floatBytes(v []float32) []byte {
	if len(v) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), 4*len(v)) //nolint:gosec // v's own bytes, read once
}
