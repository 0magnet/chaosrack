//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// insidePixels are the pixels of the model inside for what reads the camera's picture.
// They are asked of the graphics card and taken when it has them, a frame or two later.
// Read at once, as a video's are, they would keep the page waiting for the card.
type insidePixels struct {
	small, own js.Value // the corner as a texture, and what the two scripts keep
	bytes      js.Value
	upside     []byte // as the card has it, the lowest row first
	wide, high int
	asked      bool
	askedAt    float64
	frame      *videoin.Frame

	// next is the depth of the picture that is asked for, where nextMade, and depth
	// that of frame, where made.
	next, depth    *InsideDepth
	nextMade, made bool
}

// insidePixelsAsk has the card copy its corner to memory, and insidePixelsTake is false
// until it has.
var (
	insidePixelsAsk = videoJS("gl, own, w, h", `
const size = w * h * 4;
own.pack ||= gl.createBuffer();
gl.bindBuffer(gl.PIXEL_PACK_BUFFER, own.pack);
if (own.size !== size) { gl.bufferData(gl.PIXEL_PACK_BUFFER, size, gl.STREAM_READ); own.size = size; }
gl.readPixels(0, 0, w, h, gl.RGBA, gl.UNSIGNED_BYTE, 0);
gl.bindBuffer(gl.PIXEL_PACK_BUFFER, null);
own.fence = gl.fenceSync(gl.SYNC_GPU_COMMANDS_COMPLETE, 0);
gl.flush();`)
	insidePixelsTake = videoJS("gl, own, bytes", `
if (gl.clientWaitSync(own.fence, 0, 0) === gl.TIMEOUT_EXPIRED) return false;
gl.deleteSync(own.fence);
gl.bindBuffer(gl.PIXEL_PACK_BUFFER, own.pack);
gl.getBufferSubData(gl.PIXEL_PACK_BUFFER, 0, bytes);
gl.bindBuffer(gl.PIXEL_PACK_BUFFER, null);
return true;`)
)

// ask asks for the corner's pixels at half its size. The model is in it.
func (p *insidePixels) ask(n *insideRack, wide, high int) {
	if p.asked || frameNowMs-p.askedAt < insideReadMS || frameNowMs-n.pixelsAt > insideWantedMS || pictures.up() {
		return
	}
	gl, t := glctx.GL, &glctx.Types
	if !p.own.Truthy() {
		p.own, p.small = js.Global().Get("Object").New(), gl.Call("createTexture")
	}
	gl.Call("activeTexture", t.Texture0)
	gl.Call("bindTexture", t.Texture2D, p.small)
	gl.Call("copyTexImage2D", t.Texture2D, 0, t.RGBA, 0, 0, wide, high, 0)
	gl.Call("texParameteri", t.Texture2D, t.TextureMinFilter, t.Linear)
	gl.Call("texParameteri", t.Texture2D, t.TextureWrapS, t.ClampToEdge)
	gl.Call("texParameteri", t.Texture2D, t.TextureWrapT, t.ClampToEdge)
	w, h := max(wide/2, 1), max(high/2, 1)
	if w != p.wide || h != p.high {
		p.wide, p.high = w, h
		p.upside, p.bytes = make([]byte, 4*w*h), js.Global().Get("Uint8Array").New(4*w*h)
	}
	gl.Call("disable", t.DepthTest)
	gl.Call("viewport", 0, 0, w, h)
	cam.bg.draw(p.small, [2]float32{1, 1}, [4]float64{0, 0, 1, 1}, true)
	insidePixelsAsk(gl, p.own, w, h)
	p.asked, p.askedAt = true, frameNowMs
	if p.nextMade = frameNowMs-n.reliefAt < insideWantedMS; p.nextMade {
		if p.next == nil {
			p.next = &InsideDepth{}
		}
		n.depthTo(p.next)
	}
}

// newest is the last picture that came, nil before the first and where the effects make
// another of it.
func (p *insidePixels) newest(c *webcam) *videoin.Frame {
	if pictures.up() {
		p.frame, p.made = nil, false
		return nil
	}
	if !p.asked || !insidePixelsTake(glctx.GL, p.own, p.bytes).Bool() {
		return p.frame
	}
	p.asked = false
	js.CopyBytesToGo(p.upside, p.bytes)
	f := &videoin.Frame{W: p.wide, H: p.high}
	if was := p.frame; was != nil && len(was.Pix) == len(p.upside) {
		f.Pix = was.Pix
	} else {
		f.Pix = make([]byte, len(p.upside))
	}
	row := 4 * p.wide
	for y := range p.high {
		copy(f.Pix[y*row:(y+1)*row], p.upside[(p.high-1-y)*row:])
	}
	c.frameSeq++
	f.Seq = c.frameSeq
	p.frame = f
	if p.made = p.nextMade; p.made {
		p.depth, p.next = p.next, p.depth
	}
	return f
}
