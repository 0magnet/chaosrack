//go:build (cgo && unix) || js

// Package scenegl draws the model on the GPU with GL ES 3 or WebGL 2, as a
// layer gioterm paints over the rack's pane (gpu/glimage in the 0magnet
// Gio fork): the lines pkg/rackhost records at the pane's full size, then
// the XY's glow, Display's Persist, the backdrop, the Palette's tint and the
// phosphor tube, each the pixel pass the CPU scene does (rackhost's
// afterglow, toPixels and crt), here a shader pass.
package scenegl

import (
	"image"
	"math"
	"sync"
	"unsafe"

	"github.com/0magnet/gio/gpu/glimage"

	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// The GL enums used here, from the GL ES 3.0 headers.
const (
	glArrayBuffer      glimage.Enum = 0x8892
	glBlend            glimage.Enum = 0x0BE2
	glClampToEdge                   = 0x812F
	glColorAttachment0 glimage.Enum = 0x8CE0
	glColorBufferBit   glimage.Enum = 0x4000
	glFloat            glimage.Enum = 0x1406
	glFramebuffer      glimage.Enum = 0x8D40
	glLinear                        = 0x2601
	glLines            glimage.Enum = 0x0001
	glOne              glimage.Enum = 0x0001
	glPoints           glimage.Enum = 0x0000
	glRGBA             glimage.Enum = 0x1908
	glRGBA8            glimage.Enum = 0x8058
	glStreamDraw       glimage.Enum = 0x88E0
	glTexture0         glimage.Enum = 0x84C0
	glTexture2D        glimage.Enum = 0x0DE1
	glTextureMagFilter glimage.Enum = 0x2800
	glTextureMinFilter glimage.Enum = 0x2801
	glTextureWrapS     glimage.Enum = 0x2802
	glTextureWrapT     glimage.Enum = 0x2803
	glTriangles        glimage.Enum = 0x0004
	glUnpackRowLength  glimage.Enum = 0x0CF2
	glUnsignedByte     glimage.Enum = 0x1401
)

// Layer draws the frames it is given. FrameSet is called from any
// goroutine, DrawGL from Gio's frame.
type Layer struct {
	mu      sync.Mutex
	pending *frameGL
	gen     uint64

	drawn  uint64
	err    error
	gl     *programs
	shown  *frameGL
	lines  target // the lines alone
	hist   [2]target
	out    [2]target // the picture as shown, and the tube's last
	cur    int
	histOK bool
	outOK  bool
	pic    target // a picture drawn on the CPU, or the backdrop
}

// New is a layer with nothing to draw yet.
func New() *Layer { return &Layer{} }

// frameGL is a frame made ready for GL off Gio's frame: its vertices as
// bytes, and its pictures as RGBA.
type frameGL struct {
	f         *sceneframe.Frame
	segments  []byte // x, y, r, g, b
	triangles []byte // wide lines as two triangles each
	points    []byte
	nSeg      int
	nTri      int
	nPoints   int
	picture   []byte // f.Image or f.Backdrop, RGBA
	pictureSz image.Point
}

// FrameSet hands the layer a new frame, which it draws at Gio's next frame.
func (l *Layer) FrameSet(f *sceneframe.Frame) {
	g := &frameGL{f: f}
	switch {
	case f.Image != nil:
		g.pictureSz = image.Pt(f.Image.W, f.Image.H)
		g.picture = make([]byte, 4*f.Image.W*f.Image.H)
		for i := range f.Image.W * f.Image.H {
			copy(g.picture[4*i:4*i+3], f.Image.Px[3*i:3*i+3])
			g.picture[4*i+3] = 255
		}
	default:
		g.prepareLines(&f.Lines)
		if b := f.Backdrop; b != nil && b.Bounds().Size() == f.Lines.Size {
			g.pictureSz = b.Bounds().Size()
			g.picture = make([]byte, 4*g.pictureSz.X*g.pictureSz.Y)
			for y := range g.pictureSz.Y {
				o := b.PixOffset(b.Rect.Min.X, b.Rect.Min.Y+y)
				copy(g.picture[4*g.pictureSz.X*y:4*g.pictureSz.X*(y+1)], b.Pix[o:o+4*g.pictureSz.X])
			}
		}
	}
	l.mu.Lock()
	l.pending = g
	l.gen++
	l.mu.Unlock()
}

// prepareLines turns l's vertices into bytes for GL: one pixel lines as
// they are, wider ones as quads as wide as rasterview's square brush.
func (g *frameGL) prepareLines(l *rasterview.Lines) {
	const n = rasterview.LinesVertex
	if l.Width <= 1 {
		g.segments = floatBytes(l.Segments)
		g.nSeg = len(l.Segments) / n
	} else {
		half := float32(l.Width) / 2
		tri := make([]float32, 0, len(l.Segments)*3)
		for i := 0; i+2*n <= len(l.Segments); i += 2 * n {
			a, b := l.Segments[i:i+n], l.Segments[i+n:i+2*n]
			dx, dy := b[0]-a[0], b[1]-a[1]
			d := float32(math.Hypot(float64(dx), float64(dy)))
			if d == 0 {
				dx, dy, d = 1, 0, 1
			}
			// Along and across the line, half the brush each way.
			ux, uy := dx/d*half, dy/d*half
			nx, ny := -uy, ux
			tri = append(tri,
				a[0]-ux+nx, a[1]-uy+ny, a[2], a[3], a[4],
				a[0]-ux-nx, a[1]-uy-ny, a[2], a[3], a[4],
				b[0]+ux+nx, b[1]+uy+ny, b[2], b[3], b[4],
				b[0]+ux+nx, b[1]+uy+ny, b[2], b[3], b[4],
				a[0]-ux-nx, a[1]-uy-ny, a[2], a[3], a[4],
				b[0]+ux-nx, b[1]+uy-ny, b[2], b[3], b[4])
		}
		g.triangles = floatBytes(tri)
		g.nTri = len(tri) / n
	}
	g.points = floatBytes(l.Points)
	g.nPoints = len(l.Points) / n
}

// DrawGL implements glimage.Drawer.
func (l *Layer) DrawGL(f *glimage.Functions, fbo glimage.Framebuffer, size image.Point) {
	if l.gl == nil && l.err == nil {
		l.gl, l.err = programsNew(f)
	}
	f.Disable(glBlend)
	if l.err != nil {
		f.ClearColor(0, 0, 0, 1)
		f.Clear(glColorBufferBit)
		return
	}
	l.mu.Lock()
	g, gen := l.pending, l.gen
	l.mu.Unlock()
	if g != nil && gen != l.drawn {
		l.drawn = gen
		l.frameDraw(f, g)
		l.shown = g
	}
	f.BindFramebuffer(glFramebuffer, fbo)
	f.Viewport(0, 0, size.X, size.Y)
	src := l.out[l.cur]
	if l.shown == nil {
		f.ClearColor(0, 0, 0, 1)
		f.Clear(glColorBufferBit)
		return
	}
	if l.shown.f.Image != nil {
		src = l.pic
	}
	p := l.gl.show
	f.UseProgram(p.prog)
	f.ActiveTexture(glTexture0)
	f.BindTexture(glTexture2D, src.tex)
	f.Uniform1i(p.u["uPic"], 0)
	f.Uniform2f(p.u["uDst"], float32(size.X), float32(size.Y))
	l.gl.fullscreen(f)
}

// frameDraw draws a new frame into the layer's own textures.
func (l *Layer) frameDraw(f *glimage.Functions, g *frameGL) {
	fr := g.f
	if fr.Image != nil {
		l.pic.ensure(f, g.pictureSz)
		upload(f, l.pic, g.picture, g.pictureSz)
		l.histOK, l.outOK = false, false
		return
	}
	sz := fr.Lines.Size
	if sz.X <= 0 || sz.Y <= 0 {
		return
	}
	if l.lines.ensure(f, sz) {
		l.histOK, l.outOK = false, false
	}
	for i := range 2 {
		l.hist[i].ensure(f, sz)
		l.out[i].ensure(f, sz)
	}
	next := 1 - l.cur
	back := [3]float32{float32(fr.Background[0]) / 255, float32(fr.Background[1]) / 255, float32(fr.Background[2]) / 255}

	// The lines, on nothing.
	f.BindFramebuffer(glFramebuffer, l.lines.fbo)
	f.Viewport(0, 0, sz.X, sz.Y)
	f.ClearColor(0, 0, 0, 0)
	f.Clear(glColorBufferBit)
	l.gl.linesDraw(f, g, sz, fr.Lines.Halo, float32(fr.Lines.Width))

	// The XY's glow and Display's Persist, over the last frame.
	c := l.gl.compose
	f.BindFramebuffer(glFramebuffer, l.hist[next].fbo)
	f.UseProgram(c.prog)
	bindTex(f, 0, l.lines, c.u["uLines"])
	bindTex(f, 1, l.hist[l.cur], c.u["uOld"])
	f.Uniform3f(c.u["uBack"], back[0], back[1], back[2])
	f.Uniform1f(c.u["uKeep"], float32(fr.Glow))
	f.Uniform1i(c.u["uPersist"], boolInt(fr.Persist))
	f.Uniform1i(c.u["uOldOK"], boolInt(l.histOK))
	f.Uniform1i(c.u["uAdd"], boolInt(fr.Lines.Halo))
	l.gl.fullscreen(f)

	// The backdrop, the tint and the tube.
	backdrop := g.picture != nil
	if backdrop {
		l.pic.ensure(f, g.pictureSz)
		upload(f, l.pic, g.picture, g.pictureSz)
	}
	d := l.gl.display
	f.BindFramebuffer(glFramebuffer, l.out[next].fbo)
	f.Viewport(0, 0, sz.X, sz.Y)
	f.UseProgram(d.prog)
	bindTex(f, 0, l.hist[next], d.u["uM"])
	bindTex(f, 1, l.out[l.cur], d.u["uCrtOld"])
	if backdrop {
		bindTex(f, 2, l.pic, d.u["uBackdrop"])
	} else {
		bindTex(f, 2, l.lines, d.u["uBackdrop"])
	}
	f.Uniform1i(d.u["uBackdropOK"], boolInt(backdrop))
	f.Uniform3f(d.u["uBack"], back[0], back[1], back[2])
	f.Uniform3f(d.u["uTint"], max(fr.Tint[0], 0), max(fr.Tint[1], 0), max(fr.Tint[2], 0))
	f.Uniform2f(d.u["uSize"], float32(sz.X), float32(sz.Y))
	if p := fr.Phosphor; p != nil {
		f.Uniform1i(d.u["uCrt"], 1)
		f.Uniform1i(d.u["uCrtOldOK"], boolInt(l.outOK))
		f.Uniform3f(d.u["uPhColor"], float32(p.Color[0]), float32(p.Color[1]), float32(p.Color[2]))
		f.Uniform3f(d.u["uPhKeep"], float32(math.Pow(p.Keep[0], p.Frames)), float32(math.Pow(p.Keep[1], p.Frames)), float32(math.Pow(p.Keep[2], p.Frames)))
	} else {
		f.Uniform1i(d.u["uCrt"], 0)
	}
	l.gl.fullscreen(f)
	f.ActiveTexture(glTexture0)
	l.cur, l.histOK, l.outOK = next, true, fr.Phosphor != nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// target is a texture and the framebuffer that draws into it.
type target struct {
	tex  glimage.Texture
	fbo  glimage.Framebuffer
	size image.Point
}

// ensure makes t size, and reports whether it was made anew.
func (t *target) ensure(f *glimage.Functions, size image.Point) bool {
	if t.size == size {
		return false
	}
	if t.size != (image.Point{}) {
		f.DeleteFramebuffer(t.fbo)
		f.DeleteTexture(t.tex)
	}
	t.size = size
	t.tex = f.CreateTexture()
	f.BindTexture(glTexture2D, t.tex)
	f.TexImage2D(glTexture2D, 0, glRGBA8, size.X, size.Y, glRGBA, glUnsignedByte)
	f.TexParameteri(glTexture2D, glTextureMinFilter, glLinear)
	f.TexParameteri(glTexture2D, glTextureMagFilter, glLinear)
	f.TexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	f.TexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	t.fbo = f.CreateFramebuffer()
	f.BindFramebuffer(glFramebuffer, t.fbo)
	f.FramebufferTexture2D(glFramebuffer, glColorAttachment0, glTexture2D, t.tex, 0)
	return true
}

// upload copies RGBA pixels of size into t, row 0 the top.
func upload(f *glimage.Functions, t target, px []byte, size image.Point) {
	f.ActiveTexture(glTexture0)
	f.BindTexture(glTexture2D, t.tex)
	f.PixelStorei(glUnpackRowLength, 0)
	f.TexSubImage2D(glTexture2D, 0, 0, 0, size.X, size.Y, glRGBA, glUnsignedByte, px)
}

func bindTex(f *glimage.Functions, unit int, t target, u glimage.Uniform) {
	f.ActiveTexture(glTexture0 + glimage.Enum(unit))
	f.BindTexture(glTexture2D, t.tex)
	f.Uniform1i(u, unit)
}

// floatBytes is v's memory as bytes, in the host's byte order, which is
// the order GL reads vertex floats in.
func floatBytes(v []float32) []byte {
	if len(v) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(v))), 4*len(v)) //nolint:gosec // a view of floats for the GPU upload, not kept
}
