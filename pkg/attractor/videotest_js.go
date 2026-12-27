//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Video bay's TEST band: the patterns of pkg/testpattern on a canvas, which is
// the camera's picture as a video is.

// videoTest is the pattern that is on.
type videoTest struct {
	on      bool
	pattern testpattern.Pattern

	canvas, ctx js.Value // the picture
	card, paper js.Value // the pattern as it was drawn, and its context
	pixels      js.Value
	drawn       testpattern.Pattern // what card has, or Count
	frame       *videoin.Frame
	motion      testpattern.Motion
	at          float64 // the frame of the page it is of
	slid, lit   float64 // what the canvas was painted with
	made        int     // counts the pictures painted
}

var videoTests = videoTest{drawn: testpattern.Count}

// videoTestClips are the patterns as TUNE has them.
var videoTestClips = func() (out []videoClip) {
	for p := range testpattern.Count {
		out = append(out, videoClip{name: p.Name()})
	}
	return out
}()

// show puts pattern p on in place of what the bay has.
func (t *videoTest) show(b *videoBay, p testpattern.Pattern) {
	if !t.on {
		b.player.shut(b)
	}
	if !t.canvas.Truthy() {
		t.canvas, t.card = dom.Doc.Call("createElement", "canvas"), dom.Doc.Call("createElement", "canvas")
		t.canvas.Set("className", "video-pattern")
		t.ctx = t.canvas.Call("getContext", "2d", map[string]any{"alpha": false})
		t.paper = t.card.Call("getContext", "2d", map[string]any{"alpha": false})
	}
	t.on, t.pattern, t.motion, t.lit = true, p, testpattern.Motion{}, -1
	w, h := p.Size()
	t.canvas.Set("width", w)
	t.canvas.Set("height", h)
	t.advance()
	b.faceShow(t.canvas)
	cam.givePattern(t.canvas)
	b.say(p.Brief(), "on")
	b.status.Set("title", p.Purpose())
}

// advance has the pattern as it is in this frame of the page.
func (t *videoTest) advance() {
	if !t.on || t.at == frameNowMs && t.lit >= 0 {
		return
	}
	since := min(max(frameNowMs-t.at, 0)/1000, 0.25)
	t.at = frameNowMs
	level, rate := videoScopes.test()
	t.motion.Advance(t.pattern, rate, since)
	again := t.drawn != t.pattern || t.pattern.Moves()
	if again {
		t.draw()
	} else if t.slid == t.motion.Slide && t.lit == level {
		return
	}
	t.slid, t.lit = t.motion.Slide, level
	w, h := t.pattern.Size()
	t.ctx.Set("globalAlpha", 1)
	t.ctx.Set("fillStyle", "#000")
	t.ctx.Call("fillRect", 0, 0, w, h)
	t.ctx.Set("globalAlpha", level)
	x := int(t.slid * float64(w))
	t.ctx.Call("drawImage", t.card, x, 0)
	if x > 0 {
		t.ctx.Call("drawImage", t.card, x-w, 0)
	}
	t.made++
}

// draw has the card be the pattern.
func (t *videoTest) draw() {
	w, h := t.pattern.Size()
	if t.frame == nil || t.frame.W != w || t.frame.H != h {
		t.card.Set("width", w)
		t.card.Set("height", h)
		t.pixels = t.paper.Call("createImageData", w, h)
	}
	t.frame, t.drawn = testpattern.Draw(t.pattern, t.motion.Seconds, w, h, t.frame), t.pattern
	js.CopyBytesToJS(t.pixels.Get("data"), t.frame.Pix)
	t.paper.Call("putImageData", t.pixels, 0, 0)
}
