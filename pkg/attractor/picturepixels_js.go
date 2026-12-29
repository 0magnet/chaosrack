//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// picturePixels are the pixels of the picture with its effects on, for what reads the
// camera, asked of the graphics card and taken a frame or two later as insidePixels are.
type picturePixels struct {
	bytes    js.Value
	asked    bool
	straight bool // it was asked for as it is before the magnet
	depth    insideDepths
}

// newest is the last picture that came, was before the first, and asks for the next one
// if what is shown is another than what c read last.
func (p *picturePixels) newest(c *webcam, was *videoin.Frame) *videoin.Frame {
	if size := 4 * was.W * was.H; !p.bytes.Truthy() || p.bytes.Length() != size {
		p.bytes, p.asked = js.Global().Get("Uint8Array").New(size), false
	}
	f := was
	if p.asked && pictures.run.Call("take", p.bytes).Bool() {
		p.asked = false
		p.depth.take()
		f = &videoin.Frame{W: was.W, H: was.H, Pix: was.Pix}
		js.CopyBytesToGo(f.Pix, p.bytes)
		c.frameSeq++
		f.Seq = c.frameSeq
	}
	straight := frameNowMs == pictures.straightAt
	if shown := c.shown(); !p.asked && (straight != p.straight || !shown.stands(&c.readOf, c.readAt)) {
		if picture := pictures.of(c); !picture.Truthy() || !pictures.media.Truthy() {
			return f
		}
		c.readAt, c.readOf = frameNowMs, shown
		pictures.run.Call("ask", was.W, was.H, straight)
		p.asked, p.straight = true, straight
		p.depth.ask(&insides)
	}
	return f
}

// forget drops what was asked for, as the effects are off.
func (p *picturePixels) forget() { p.asked, p.depth.made, p.depth.nextMade = false, false, false }

// insideDepths are the depths of the model inside in two of its pictures: next, where
// nextMade, in the one that is asked of the card, and last, where made, in the one taken.
type insideDepths struct {
	next, last     *InsideDepth
	nextMade, made bool
}

// ask works out the next one, if something asks for the depth.
func (d *insideDepths) ask(n *insideRack) {
	if d.nextMade = n.on && n.made > 0 && frameNowMs-n.reliefAt < insideWantedMS; d.nextMade {
		if d.next == nil {
			d.next = &InsideDepth{}
		}
		n.depthTo(d.next)
	}
}

func (d *insideDepths) take() {
	if d.made = d.nextMade; d.made {
		d.last, d.next = d.next, d.last
	}
}
