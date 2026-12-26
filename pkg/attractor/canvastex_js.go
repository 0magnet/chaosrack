//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
)

// uploadCanvasTexture copies a canvas into a GL texture, creating the texture
// on first use.
//
// Three modes draw a canvas that some other program is rendering — the Terminal
// (xterm-go), the desk (its WebGL compositor), and the spectrogram's own
// surface — and they all need exactly this. It was written twice before it was
// written once.
//
// Straight from the canvas every frame: texImage2D takes the element and the
// driver does the copy, which is the cheap path and the reason any of this
// works. UNPACK_FLIP_Y is set because a canvas's origin is top-left and a
// texture's is bottom-left, so without it the picture is upside down.
func uploadCanvasTexture(tex *js.Value, src js.Value) {
	if !src.Truthy() {
		return
	}
	canvasTextureBind(tex)
	glctx.GL.Call("pixelStorei", glctx.Types.UnpackFlipYWebGL, true)
	glctx.GL.Call("texImage2D", glctx.Types.Texture2D, 0, glctx.Types.RGBA,
		glctx.Types.RGBA, glctx.Types.UnsignedByte, src)
	glctx.GL.Call("pixelStorei", glctx.Types.UnpackFlipYWebGL, false)
}

// canvasTextureBind binds tex, made on first use.
func canvasTextureBind(tex *js.Value) {
	if !tex.Truthy() {
		*tex = glctx.GL.Call("createTexture")
		glctx.GL.Call("bindTexture", glctx.Types.Texture2D, *tex)
		glctx.GL.Call("texParameteri", glctx.Types.Texture2D, glctx.Types.TextureMinFilter, glctx.Types.Linear)
		glctx.GL.Call("texParameteri", glctx.Types.Texture2D, glctx.Types.TextureMagFilter, glctx.Types.Linear)
		glctx.GL.Call("texParameteri", glctx.Types.Texture2D, glctx.Types.TextureWrapS, glctx.Types.ClampToEdge)
		glctx.GL.Call("texParameteri", glctx.Types.Texture2D, glctx.Types.TextureWrapT, glctx.Types.ClampToEdge)
	}
	glctx.GL.Call("bindTexture", glctx.Types.Texture2D, *tex)
}
