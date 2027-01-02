//go:build js && wasm && !canvasonly

package attractor

import (
	"image"
	"image/color"
	"slices"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/reveal"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Each effect on the card is what reveal.Raster makes of the same lines, which has the
// tests of what they do. Under Node there is no card and it skips; make test-browser runs it.
func TestTheRevealOnTheCardIsTheRasters(t *testing.T) {
	doc := js.Global().Get("document")
	if doc.IsUndefined() {
		t.Skip("no document: run under a browser (make test-browser)")
	}
	const wide, high = 320, 240
	glWas, typesWas, docWas, keptWas, frameWas := glctx.GL, glctx.Types, dom.Doc, videoChannels.kept, frameNowMs
	defer func() {
		glctx.GL, glctx.Types, dom.Doc, videoChannels.kept, frameNowMs = glWas, typesWas, docWas, keptWas, frameWas
	}()
	dom.Doc = doc
	canvas := doc.Call("createElement", "canvas")
	canvas.Set("width", wide)
	canvas.Set("height", high)
	gl := canvas.Call("getContext", "webgl2", map[string]any{"antialias": false, "preserveDrawingBuffer": true})
	if gl.IsNull() {
		t.Skip("no WebGL 2")
	}
	glctx.GL = gl
	glctx.Types.New(gl)

	pictures := [2]*videoin.Frame{}
	for i := range pictures {
		f := &videoin.Frame{W: wide, H: high, Pix: make([]byte, 4*wide*high)}
		for p := range wide * high {
			x, y := p%wide, p/wide
			c := color.RGBA{uint8(x * 255 / wide), uint8(y * 255 / high), 40, 255}
			if i == 1 {
				c = color.RGBA{30, uint8(255 - x*255/wide), 220, 255}
			}
			f.Pix[4*p], f.Pix[4*p+1], f.Pix[4*p+2], f.Pix[4*p+3] = c.R, c.G, c.B, c.A
		}
		pictures[i] = f
		at := doc.Call("createElement", "canvas")
		at.Set("width", wide)
		at.Set("height", high)
		bytes := js.Global().Get("Uint8ClampedArray").New(len(f.Pix))
		js.CopyBytesToJS(bytes, f.Pix)
		at.Call("getContext", "2d").Call("putImageData", js.Global().Get("ImageData").New(bytes, wide, high), 0, 0)
		videoChannels.kept[i+1] = &videoChannelKept{media: at}
	}

	for _, s := range []reveal.Settings{
		{Effect: reveal.Iris, Amount: 0.5, Seconds: 1},
		{Effect: reveal.Films, Amount: 0.5, Seconds: 1, Width: 0.3},
		{Effect: reveal.Depth, Amount: 0.5, Seconds: 2, Width: 0.3},
		{Effect: reveal.Burn, Amount: 0.4, Seconds: 1},
		{Effect: reveal.Sound, Amount: 0.5, Seconds: 1},
		{Effect: reveal.Glass, Amount: 0.4, Seconds: 1},
		{Effect: reveal.Brush, Amount: 0.5, Seconds: 1, Width: 0.3},
	} {
		r := revealRack{effect: s.Effect, first: 1, second: 2, knobs: map[string]*float32{}}
		amount, width, seconds := float32(100*s.Amount), float32(100*s.Width), float32(s.Seconds)
		r.knobs[RevealAmount], r.knobs[RevealWidth], r.knobs[RevealTime] = &amount, &width, &seconds
		clock, raster := reveal.Clock{}, reveal.Raster{}
		if s.Effect == reveal.Iris {
			r.clock.Start()
			clock.Start()
		}
		out := image.NewRGBA(image.Rect(0, 0, wide, high))
		r.beforeMs = frameNowMs
		for i := range 9 {
			mask := image.NewRGBA(out.Rect)
			gl.Call("bindFramebuffer", gl.Get("FRAMEBUFFER"), nil)
			gl.Call("disable", gl.Get("SCISSOR_TEST"))
			gl.Call("clearColor", 0, 0, 0, 1)
			gl.Call("clear", gl.Get("COLOR_BUFFER_BIT"))
			gl.Call("enable", gl.Get("SCISSOR_TEST"))
			for k := range 12 { // lines up and down that go to the right, the middle ones nearest
				x := 60 + 16*k + 3*i
				near := uint8(230 - 32*max(k-6, 6-k)) //nolint:gosec // 38 to 230
				gl.Call("scissor", x, 40, 2, 150)
				gl.Call("clearColor", 1, 0, float64(near)/255, 1)
				gl.Call("clear", gl.Get("COLOR_BUFFER_BIT"))
				for y := 40; y < 190; y++ {
					mask.SetRGBA(x, high-1-y, color.RGBA{255, 0, near, 255})
					mask.SetRGBA(x+1, high-1-y, color.RGBA{255, 0, near, 255})
				}
			}
			gl.Call("disable", gl.Get("SCISSOR_TEST"))
			frameNowMs += 50
			r.draw(wide, high, [][4]int{{0, 0, wide, high}}, func() {
				gl.Call("clearColor", 0, 0, 0, 1)
				gl.Call("clear", gl.Get("COLOR_BUFFER_BIT"))
			})
			if s.Effect == reveal.Sound {
				clock.Ear.Hear(0, 0.05)
			}
			for p := range wide * high {
				copy(out.Pix[4*p:], []byte{0, 0, 0, 255})
			}
			step, _ := clock.Next(s, 0.05, wide, high)
			raster.Draw(out, mask, []image.Rectangle{out.Rect}, pictures[0], pictures[1], step)
		}
		if e := gl.Call("getError").Int(); e != 0 {
			t.Errorf("effect %d: the card says %#x", s.Effect, e)
		}
		read := js.Global().Get("Uint8Array").New(4 * wide * high)
		gl.Call("readPixels", 0, 0, wide, high, gl.Get("RGBA"), gl.Get("UNSIGNED_BYTE"), read)
		got := make([]byte, 4*wide*high)
		js.CopyBytesToGo(got, read)
		others, lit := 0, 0
		for y := range high {
			for x := range wide {
				a, b := got[4*((high-1-y)*wide+x):][:3], out.Pix[out.PixOffset(x, y):][:3]
				if slices.Max(b) > 20 {
					lit++
				}
				for k := range a {
					if d := int(a[k]) - int(b[k]); d > 12 || d < -12 {
						others++
						break
					}
				}
			}
		}
		t.Logf("effect %d: %d pixels are lit, and %d are not as on the card", s.Effect, lit, others)
		if lit < 2000 || others > wide*high/100 {
			t.Errorf("effect %d: %d of %d pixels are not as on the card", s.Effect, others, lit)
		}
	}
}
