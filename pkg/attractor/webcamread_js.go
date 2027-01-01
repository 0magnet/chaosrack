//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// webcamShown is which picture the camera has: a video's by the count of its frames, and
// a test pattern's or an effect's by what was painted.
type webcamShown struct {
	media js.Value
	at    float64
	made  int
}

// webcamReadAgain is how long, in ms, a picture that is counted as the same is not read
// again: a video's frame is counted a little before it is shown.
const webcamReadAgain = 250

// webcamFrame is a number that is another for each frame of media, and never the same
// where that cannot be told, as of a live camera.
var webcamFrame = videoJS("media", `
if (media.tagName === "CANVAS") return 0;
if (media.tagName !== "VIDEO" || media.srcObject || !media.getVideoPlaybackQuality) return NaN;
if (media.paused || media.seeking) return media.currentTime + (media.seeking ? 1e9 : 0);
return -1 - media.getVideoPlaybackQuality().totalVideoFrames;`)

func (c *webcam) shown() webcamShown {
	made := insides.readable(pictures.made + videoTests.made + insides.made)
	if broadcasts.on {
		// What is sent moves whatever is seen, at its own rate.
		if broadcasts.air.Due(frameNowMs / 1000) {
			made++
		}
		return webcamShown{c.media, 0, made}
	}
	return webcamShown{c.media, webcamFrame(c.media).Float(), made}
}

// stands reports whether it is still what it was at, and need not be read again.
func (s *webcamShown) stands(was *webcamShown, at float64) bool {
	return s.same(was) && (s.at >= 0 || frameNowMs-at < webcamReadAgain)
}

func (s *webcamShown) same(as *webcamShown) bool {
	return s.at == as.at && s.made == as.made && s.media.Equal(as.media)
}

// pixels is the camera's picture as pixels, about camReadW by camReadH,
// read once a frame; nil while there is no picture.
func (c *webcam) pixels() *videoin.Frame {
	w, h := c.size()
	if w == 0 || h == 0 {
		return nil
	}
	insides.wantedAt = frameNowMs
	if insides.on {
		insides.pixelsAt = frameNowMs
		if f := insides.pixels.newest(c); f != nil {
			c.frame, c.readOf = f, webcamShown{}
			return f
		}
	}
	if c.readAt == frameNowMs && c.frame != nil {
		return c.frame
	}
	rw, rh := camReadW, camReadW*h/w
	if rh > camReadH {
		rw, rh = camReadH*w/h, camReadH
	}
	if was := c.frame; was != nil && was.W == rw && was.H == rh && pictures.media.Truthy() && pictures.changes() {
		c.frame = pictures.pixels.newest(c, was)
		return c.frame
	}
	shown := c.shown()
	if c.frame != nil && shown.stands(&c.readOf, c.readAt) {
		return c.frame
	}
	c.readAt, c.readOf = frameNowMs, shown
	if !c.read.Truthy() {
		c.read = dom.Doc.Call("createElement", "canvas")
		c.readCtx = c.read.Call("getContext", "2d", map[string]any{"willReadFrequently": true})
	}
	if c.read.Get("width").Int() != rw || c.read.Get("height").Int() != rh {
		c.read.Set("width", rw)
		c.read.Set("height", rh)
	}
	media := c.media
	if pictures.changes() || !pictures.up() {
		media = pictures.of(c)
	}
	data := webcamPixels(c.readCtx, media, rw, rh)
	if !data.Truthy() {
		c.barred()
		return nil
	}
	f := c.frame
	if f == nil || f.W != rw || f.H != rh {
		f = &videoin.Frame{W: rw, H: rh, Pix: make([]byte, 4*rw*rh)}
	} else {
		f = &videoin.Frame{W: rw, H: rh, Pix: f.Pix}
	}
	js.CopyBytesToGo(f.Pix, data)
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
	return c.testPicture(), false
}

// testPicture is the picture that the models of the camera show while there is
// none, made once a frame.
func (c *webcam) testPicture() *videoin.Frame {
	if c.testAt != frameNowMs || c.test == nil {
		c.test = videoin.TestPicture(frameNowMs/1000, 160, 120, c.test)
		c.testAt = frameNowMs
	}
	return c.test
}

// testTexture is testPicture as a texture, bound to the active unit.
func (c *webcam) testTexture() js.Value {
	f := c.testPicture()
	if c.testTex.Truthy() && c.testTexAt == frameNowMs {
		glctx.GL.Call("bindTexture", glctx.Types.Texture2D, c.testTex)
		return c.testTex
	}
	c.testTexAt = frameNowMs
	if !c.testPix.Truthy() {
		c.testPix = js.Global().Get("Uint8Array").New(len(f.Pix))
	}
	js.CopyBytesToJS(c.testPix, f.Pix)
	// From the pixels: a 2D canvas in between is read back from the card each frame.
	canvasTextureBind(&c.testTex)
	gl := glctx.GL
	gl.Call("pixelStorei", glctx.Types.UnpackFlipYWebGL, true)
	gl.Call("texImage2D", glctx.Types.Texture2D, 0, glctx.Types.RGBA, f.W, f.H, 0, glctx.Types.RGBA, glctx.Types.UnsignedByte, c.testPix)
	gl.Call("pixelStorei", glctx.Types.UnpackFlipYWebGL, false)
	return c.testTex
}

// measures are the camera's modulation sources this frame, all at rest
// while there is no picture.
func (c *webcam) measures() videoin.Measures {
	if c.measAt == frameNowMs {
		return c.meas
	}
	c.measAt = frameNowMs
	f := c.pixels()
	if f == nil {
		c.meas = videoin.Measures{X: 0.5, Y: 0.5}
		return c.meas
	}
	c.meas = c.meter.Measure(f)
	return c.meas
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

// traceScreen gives the trace the camera for SRC's video position: each
// fragment reads it where it lands on the stage, the picture cut to the
// stage's shape as BEHIND's is. With no camera the trace is colored by Z
// and the page says how to turn the camera on.
func (c *webcam) traceScreen() {
	if insideDrawing {
		videoChannels.traceFit()
		return
	}
	if run.selectedMode == modelVideoCube.Key && insideColored() {
		gpu.u.gradientSource.set1i(2) // the picture is the model's, not the edges'
		return
	}
	if !c.traceBind() {
		c.offSay("SRC video")
		gpu.u.gradientSource.set1i(2)
		return
	}
	cw, ch := c.size()
	if SourceWraps(style.gradientSource) && cw > 0 && ch > 0 {
		tracePicture(cw, ch, true)
		return
	}
	w, h := float64(gpu.width), float64(gpu.height)
	ox, oy := stage.x0*w, (1-stage.y1)*h
	sw, sh := (stage.x1-stage.x0)*w, (stage.y1-stage.y0)*h
	if cw == 0 || ch == 0 || sw <= 0 || sh <= 0 {
		return
	}
	sx, sy := videoin.CoverScale(float32(cw)/float32(ch), float32(sw/sh))
	ax, ay := float64(sx)/sw, float64(sy)/sh
	gl := glctx.GL
	gl.Call("uniform3f", gpu.u.cameraMap, ax, ay, 0)
	gl.Call("uniform3f", gpu.u.cameraShift, 0.5-0.5*float64(sx)-ox*ax, 0.5-0.5*float64(sy)-oy*ay, 0)
}
