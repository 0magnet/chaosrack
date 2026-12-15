//go:build js && wasm

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// pixels is the camera's picture as pixels, about camReadW by camReadH,
// read once a frame; nil while there is no picture.
func (c *webcam) pixels() *videoin.Frame {
	w, h := c.size()
	if w == 0 || h == 0 {
		return nil
	}
	if c.readAt == frameNowMs && c.frame != nil {
		return c.frame
	}
	c.readAt = frameNowMs
	rw, rh := camReadW, camReadW*h/w
	if rh > camReadH {
		rw, rh = camReadH*w/h, camReadH
	}
	if !c.read.Truthy() {
		c.read = dom.Doc.Call("createElement", "canvas")
		c.readCtx = c.read.Call("getContext", "2d", map[string]any{"willReadFrequently": true})
	}
	if c.read.Get("width").Int() != rw || c.read.Get("height").Int() != rh {
		c.read.Set("width", rw)
		c.read.Set("height", rh)
	}
	c.readCtx.Call("drawImage", c.media, 0, 0, rw, rh)
	data := c.readCtx.Call("getImageData", 0, 0, rw, rh).Get("data")
	f := c.frame
	if f == nil || f.W != rw || f.H != rh {
		f = &videoin.Frame{W: rw, H: rh, Pix: make([]byte, 4*rw*rh)}
	} else {
		f = &videoin.Frame{W: rw, H: rh, Pix: f.Pix}
	}
	js.CopyBytesToGo(f.Pix, js.Global().Get("Uint8Array").New(data.Get("buffer")))
	c.frameSeq++
	f.Seq = c.frameSeq
	c.frame = f
	return f
}

// picture is the camera's pixels, or with CAM off the test picture, for
// the Rutt-Etra model; live reports which.
func (c *webcam) picture() (f *videoin.Frame, live bool) {
	if f := c.pixels(); f != nil {
		return f, true
	}
	if c.testAt != frameNowMs {
		c.test = videoin.TestPicture(frameNowMs/1000, 160, 120, c.test)
		c.testAt = frameNowMs
	}
	return c.test, false
}

// traceBind binds the camera to camUnit for the trace's cam source and
// reports whether there is one.
func (c *webcam) traceBind() bool {
	gl := glctx.GL
	// Filled on camUnit, as filling binds it on the active unit.
	gl.Call("activeTexture", glctx.Types.Texture0.Int()+camUnit)
	tex, ok := c.texture()
	if ok {
		gl.Call("bindTexture", glctx.Types.Texture2D, tex)
	} else {
		gl.Call("bindTexture", glctx.Types.Texture2D, js.Null())
	}
	gl.Call("activeTexture", glctx.Types.Texture0)
	return ok
}
