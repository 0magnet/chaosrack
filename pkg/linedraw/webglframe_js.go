//go:build js && wasm

package linedraw

import "syscall/js"

// The calls past GL that pkg/framegl draws a frame with (framegl.GL): the
// viewport, clearing, textures drawn into through framebuffers, and vec2
// uniforms.

// More WebGL 2 enums, from its specification.
const (
	wglColorBufferBit   = 0x4000
	wglNearest          = 0x2600
	wglUnpackAlignment  = 0x0CF5
	wglFramebuffer      = 0x8D40
	wglColorAttachment0 = 0x8CE0
)

// Viewport is gl.viewport.
func (w *WebGL) Viewport(x, y, width, height int) { w.gl.Call("viewport", x, y, width, height) }

// Clear clears what is drawn into to r, g, b, a.
func (w *WebGL) Clear(r, g, b, a float32) {
	w.gl.Call("clearColor", r, g, b, a)
	w.gl.Call("clear", wglColorBufferBit)
}

// TextureAlloc makes t width by height RGBA, empty, sampled nearest and
// clamped.
func (w *WebGL) TextureAlloc(t any, width, height int) {
	gl := w.gl
	gl.Call("activeTexture", wglTexture0)
	gl.Call("bindTexture", wglTexture2D, t.(js.Value))
	gl.Call("texImage2D", wglTexture2D, 0, wglRGBA8, width, height, 0, wglRGBA, wglUnsignedByte, js.Null())
	gl.Call("texParameteri", wglTexture2D, wglTextureMinFilter, wglNearest)
	gl.Call("texParameteri", wglTexture2D, wglTextureMagFilter, wglNearest)
	gl.Call("texParameteri", wglTexture2D, wglTextureWrapS, wglClampToEdge)
	gl.Call("texParameteri", wglTexture2D, wglTextureWrapT, wglClampToEdge)
}

// TextureLinear samples t linearly, as a pass that warps or shrinks a
// picture reads it.
func (w *WebGL) TextureLinear(t any) {
	gl := w.gl
	gl.Call("activeTexture", wglTexture0)
	gl.Call("bindTexture", wglTexture2D, t.(js.Value))
	gl.Call("texParameteri", wglTexture2D, wglTextureMinFilter, wglLinear)
	gl.Call("texParameteri", wglTexture2D, wglTextureMagFilter, wglLinear)
}

// TextureSubUpload writes width by height pixels of rgba, rows packed, at
// x, y of t.
func (w *WebGL) TextureSubUpload(t any, x, y, width, height int, rgba []byte) {
	n := 4 * width * height
	if n <= 0 || len(rgba) < n {
		return
	}
	if !w.pixels.Truthy() || w.pixels.Get("length").Int() < n {
		w.pixels = js.Global().Get("Uint8Array").New(max(n, 1<<20))
	}
	view := w.pixels.Call("subarray", 0, n)
	js.CopyBytesToJS(view, rgba[:n])
	gl := w.gl
	gl.Call("activeTexture", wglTexture0)
	gl.Call("bindTexture", wglTexture2D, t.(js.Value))
	gl.Call("pixelStorei", wglUnpackAlignment, 4)
	gl.Call("texSubImage2D", wglTexture2D, 0, x, y, width, height, wglRGBA, wglUnsignedByte, view)
}

// FramebufferNew makes a framebuffer that draws into texture t.
func (w *WebGL) FramebufferNew(t any) any {
	fb := w.gl.Call("createFramebuffer")
	w.gl.Call("bindFramebuffer", wglFramebuffer, fb)
	w.gl.Call("framebufferTexture2D", wglFramebuffer, wglColorAttachment0, wglTexture2D, t.(js.Value), 0)
	return fb
}

// FramebufferBind draws into fb from now on, the canvas for nil.
func (w *WebGL) FramebufferBind(fb any) {
	if fb == nil {
		w.gl.Call("bindFramebuffer", wglFramebuffer, js.Null())
		return
	}
	w.gl.Call("bindFramebuffer", wglFramebuffer, fb.(js.Value))
}

// Uniform2f is gl.uniform2f.
func (w *WebGL) Uniform2f(l any, a, b float32) { w.gl.Call("uniform2f", l.(js.Value), a, b) }

// BlendFactorsSet blends what is drawn by src and what is there by dst,
// as gl.blendFunc, with blending on. BlendAdd(false) turns it off.
func (w *WebGL) BlendFactorsSet(src, dst BlendFactor) {
	w.gl.Call("enable", wglBlend)
	w.gl.Call("blendFunc", int(src), int(dst))
}
