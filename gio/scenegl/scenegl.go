//go:build gio && ((cgo && unix) || js)

// Package scenegl draws the model on the GPU with GL ES 3 or WebGL 2, as a
// layer gioterm paints over the rack's pane (gpu/glimage in the 0magnet
// Gio fork): the lines and pictures pkg/rackhost records at the pane's full
// size, in the Grid's cells, then the XY's glow, Display's Persist, the
// backdrop, the Palette's tint, the water and the phosphor tube, each the
// pixel pass the CPU scene does (rackhost's afterglow, toPixels, refract
// and crt), here a shader pass. The page's WebGL view is the look each
// pass follows (pkg/attractor: textured_js.go, water_js.go, xy_js.go).
package scenegl

import (
	"image"
	"math"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/0magnet/gio/gpu/glimage"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/shader"
	"github.com/0magnet/chaosrack/pkg/shaderdraw"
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
	glNearest                       = 0x2600
	glOne              glimage.Enum = 0x0001
	glPoints           glimage.Enum = 0x0000
	glRGBA             glimage.Enum = 0x1908
	glRGBA8            glimage.Enum = 0x8058
	glScissorTest      glimage.Enum = 0x0C11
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

	// unavailable is set once the window cannot draw the layer.
	unavailable atomic.Bool

	drawn   uint64
	err     error
	gl      *programs
	shown   *frameGL
	pipe                // the scene's passes
	front   pipe        // those of what is in front of the panel
	pic     target      // a picture drawn on the CPU, or the backdrop
	picOf   *image.RGBA // the backdrop pic holds, nil for anything else
	skinPic target      // SKIN's shader where it is not also the backdrop
	water   target      // the water's heights
	capture target      // a frame handed back
	take    takeReader  // a take's frames on their way back
	taken   target      // the frame a take is given
	quadTex []target    // the quads' pictures
	// shader draws a frame's Shader into pic, on sgl.
	shader *shaderdraw.Drawer
	sgl    *shaderGL
	tried  *shader.Program // the program last given to shader
	// lines draws the cells' models with the page's shaders, on lgl.
	lines3D *linedraw.Drawer
	lgl     *lineGL
	// modelsOff is set once the line shaders cannot be drawn with: the
	// segments are drawn instead.
	modelsOff atomic.Bool
	// bubbles draw the water's foam, whose bend is in foam. bubblesOff is set
	// once they cannot be drawn.
	bubbles    *linedraw.Foam
	bubblesOff bool
	foam       target
	crossed    crossfade
	// ring keeps model persistence's lines (persist.go); persistQ is what
	// FrameSet queued for it, and persistPush that taken to push.
	ring        linedraw.Ring
	persistQ    persistQueue
	persistPush []float32
}

// New is a layer with nothing to draw yet.
func New() *Layer { return &Layer{} }

// Unavailable implements scenelayer.Layer.
func (l *Layer) Unavailable() bool { return l.unavailable.Load() }

// DrawGLUnavailable implements glimage.Fallback: the window has no GL ES 3
// or WebGL 2, so the rack shows the CPU picture instead.

// pipe is a frame's way through its passes, and the last frame's.
type pipe struct {
	lines  target // the cells alone
	hist   [2]target
	out    [2]target // the picture as shown, and the tube's last
	cur    int
	histOK bool
	outOK  bool
}

// frameGL is a frame made ready for GL off Gio's frame: its vertices as
// bytes, and its pictures as RGBA.
type frameGL struct {
	f         *sceneframe.Frame
	cells     []cellGL
	picture   []byte // f.Image or f.Backdrop, RGBA
	pictureSz image.Point
	heights   []byte   // f.Water's, two bytes of each in R and G
	front     *frameGL // f.Front, or nil
	persists  bool     // f is what model persistence keeps the lines of
}

// cellGL is a cell's lines and quads made ready for GL.
type cellGL struct {
	at        image.Rectangle
	segments  []byte // x, y, r, g, b
	triangles []byte // wide lines as two triangles each
	points    []byte
	nSeg      int
	nTri      int
	nPoints   int
	halo      bool
	width     float32
	quads     []quadGL
	// skin is the cell's Skin as x, y, u, v with v from the picture's top
	// row, as the shader's texture holds it.
	skin  []byte
	nSkin int
	// models are drawn with the page's shaders (pkg/linedraw), in place
	// of the segments and points they stand for.
	models []rasterview.Model
}

// brushMax is the widest line drawn as one pixel lines across its brush.
const brushMax = 4

// quadGL is a quad's picture as RGBA and the n points of its triangles, two
// of them for a plane: x, y, u, v.
type quadGL struct {
	n        int
	pic      []byte
	size     image.Point
	vertices []byte
	shift    float32
	averageW float32
	filter   int
}

// FrameSet hands the layer a new frame, which it draws at Gio's next frame.
func (l *Layer) FrameSet(f *sceneframe.Frame) {
	g := l.framePrepared(f)
	if f.Front != nil {
		g.front = l.framePrepared(f.Front)
		g.front.persists = f.PersistFrame() == f.Front
	}
	g.persists = f.PersistFrame() == f
	l.mu.Lock()
	l.pending = g
	l.persistQueueAdd(f)
	l.gen++
	l.mu.Unlock()
}

// framePrepared is f made ready for GL.
func (l *Layer) framePrepared(f *sceneframe.Frame) *frameGL {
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
		g.cells = make([]cellGL, len(f.Cells))
		for i := range f.Cells {
			g.cells[i].prepare(&f.Cells[i], !l.modelsOff.Load())
		}
		if b := f.Backdrop; b != nil && b.Bounds().Size() == f.Size {
			g.picture, g.pictureSz = b.Pix, f.Size
			if b.Stride != 4*f.Size.X {
				g.picture = rgbaBytes(b)
			}
		}
		if w := f.Water; w != nil && w.Grid > 0 && len(w.Heights) == w.Grid*w.Grid {
			// As the page packs them: the height from 0 to 1 in R, and
			// what R's byte leaves of it in G.
			g.heights = make([]byte, 4*len(w.Heights))
			for i, h := range w.Heights {
				v := float64(min(max(h, -1), 1)+1) / 2 * 255
				hi := math.Floor(v)
				g.heights[4*i] = byte(hi)
				g.heights[4*i+1] = byte(math.Min((v-hi)*255, 255))
				g.heights[4*i+3] = 255
			}
		}
	}
	return g
}

// rgbaBytes is m's pixels, row 0 the top, rows packed.
func rgbaBytes(m *image.RGBA) []byte {
	sz := m.Bounds().Size()
	px := make([]byte, 4*sz.X*sz.Y)
	for y := range sz.Y {
		o := m.PixOffset(m.Rect.Min.X, m.Rect.Min.Y+y)
		copy(px[4*sz.X*y:4*sz.X*(y+1)], m.Pix[o:o+4*sz.X])
	}
	return px
}

// prepare turns c's vertices into bytes for GL: one pixel lines as they
// are, wider ones as quads as wide as rasterview's square brush, and its
// quads' pictures and corners.
func (g *cellGL) prepare(c *sceneframe.Cell, models bool) {
	g.at = c.At
	l := &c.Lines
	const n = rasterview.LinesVertex
	g.halo, g.width = l.Halo, float32(max(l.Width, 1))
	segs, pts := l.Segments, l.Points
	if models && len(l.Models) > 0 {
		g.models = l.Models
		segs, pts = uncovered(l.Segments, l.Models, true), uncovered(l.Points, l.Models, false)
	}
	// Up to brushMax wide, one pixel lines drawn across the brush (linedraw.WidthPasses).
	if l.Width <= 1 || (!l.Halo && l.Width <= brushMax) {
		g.segments = floatBytes(segs)
		g.nSeg = len(segs) / n
	} else {
		tri := linedraw.SegmentsWide(segs, float32(l.Width))
		g.triangles = floatBytes(tri)
		g.nTri = len(tri) / n
	}
	g.points = floatBytes(pts)
	g.nPoints = len(pts) / n
	if len(c.Skin) >= 12 {
		sk := make([]float32, len(c.Skin)/12*12) // whole triangles
		copy(sk, c.Skin)
		for i := 3; i < len(sk); i += 4 {
			sk[i] = 1 - sk[i]
		}
		g.skin, g.nSkin = floatBytes(sk), len(sk)/4
	}
	for _, q := range c.Quads {
		if q.Pic == nil || q.Pic.Rect.Empty() {
			continue
		}
		// The picture's top row is texture row 0, so its bottom edge,
		// along BL to BR, is v = 1.
		tr := [2]float32{q.BR[0] + q.TL[0] - q.BL[0], q.BR[1] + q.TL[1] - q.BL[1]}
		v := []float32{
			q.BL[0], q.BL[1], 0, 1,
			q.BR[0], q.BR[1], 1, 1,
			q.TL[0], q.TL[1], 0, 0,
			q.TL[0], q.TL[1], 0, 0,
			q.BR[0], q.BR[1], 1, 1,
			tr[0], tr[1], 1, 0,
		}
		if len(q.Triangles) >= 12 {
			v = make([]float32, len(q.Triangles)/12*12) // whole triangles
			copy(v, q.Triangles)
			for i := 3; i < len(v); i += 4 {
				v[i] = 1 - v[i]
			}
		}
		qg := quadGL{n: len(v) / 4, pic: rgbaBytes(q.Pic), size: q.Pic.Rect.Size(), vertices: floatBytes(v), shift: q.Shift}
		if q.Average {
			qg.averageW = float32(qg.size.X)
		}
		qg.filter = glNearest
		if q.Smooth {
			qg.filter = glLinear
		}
		g.quads = append(g.quads, qg)
	}
}

// DrawGL implements glimage.Drawer.
func (l *Layer) DrawGL(f *glimage.Functions, fbo glimage.Framebuffer, size image.Point) {
	if l.gl == nil && l.err == nil {
		l.gl, l.err = programsNew(f)
		if l.err != nil {
			l.unavailable.Store(true)
		}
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
	l.take.finish(f)
	if g != nil && gen != l.drawn {
		l.drawn = gen
		l.frameDraw(f, g)
		l.shown = g
	}
	f.BindFramebuffer(glFramebuffer, fbo)
	f.Viewport(0, 0, size.X, size.Y)
	if l.shown == nil {
		f.ClearColor(0, 0, 0, 1)
		f.Clear(glColorBufferBit)
		return
	}
	l.gl.showDraw(f, *l.picture(l.shown), size, true)
}

// frameDraw draws a new frame into the layer's own textures, with its crossfade over it.
func (l *Layer) frameDraw(f *glimage.Functions, g *frameGL) {
	size := g.f.Size
	if g.f.Image != nil {
		size = g.pictureSz
	}
	if x := g.f.Crossfade; x != nil && size.X > 0 && size.Y > 0 {
		var before *target
		if l.shown != nil {
			before = l.picture(l.shown)
		}
		l.crossed.begin(f, x.Number, size, before)
	}
	l.modelDraw(f, g)
	l.crossfadeDraw(f, g, size)
	if fr := g.f; fr.Image == nil && fr.Capture != nil && fr.CaptureSize.X > 0 && fr.CaptureSize.Y > 0 {
		l.captureRead(f, g)
	}
	if t := g.f.Take; t != nil && g.f.Image == nil && t.Size.X > 0 && t.Size.Y > 0 && t.Crop.In(image.Rectangle{Max: t.Size}) && !t.Crop.Empty() {
		l.captureDraw(f, g, &l.taken, t.Size)
		l.take.begin(f, t)
	}
}

// modelDraw draws a new frame but its crossfade.
func (l *Layer) modelDraw(f *glimage.Functions, g *frameGL) {
	fr := g.f
	if fr.Image != nil {
		l.pic.ensure(f, g.pictureSz)
		upload(f, l.pic, g.picture, g.pictureSz)
		l.picOf = nil
		l.histOK, l.outOK = false, false
		return
	}
	sz := fr.Size
	if sz.X <= 0 || sz.Y <= 0 {
		return
	}

	// The shader first, so SKIN can wear it: into the backdrop, or into a
	// square of its own where it is SKIN's alone.
	shaderOK, skinTex := false, target{}
	if s := fr.Shader; s != nil {
		if s.SkinOnly {
			n := shaderdraw.SkinSide(sz.X, sz.Y)
			shaderOK = l.shaderDraw(f, s, &l.skinPic, image.Pt(n, n))
			skinTex = l.skinPic
		} else {
			shaderOK = l.shaderDraw(f, s, &l.pic, sz)
			skinTex, l.picOf = l.pic, nil
		}
	}
	if !shaderOK {
		skinTex = target{}
	}
	backdrop := g.picture != nil
	if fr.Shader != nil && !fr.Shader.SkinOnly {
		backdrop = shaderOK
	} else if backdrop {
		l.pic.ensure(f, g.pictureSz)
		if l.picOf != fr.Backdrop {
			upload(f, l.pic, g.picture, g.pictureSz)
			l.picOf = fr.Backdrop
		}
	}
	if g.front == nil {
		l.front.histOK, l.front.outOK = false, false
	} else if fr.Water != nil {
		// What is over the water first, for the water to mirror.
		l.passesDraw(f, g.front, &l.front, skinTex, false)
	}
	l.passesDraw(f, g, &l.pipe, skinTex, backdrop)
	if g.front != nil && fr.Water == nil {
		l.passesDraw(f, g.front, &l.front, skinTex, false)
	}
	l.frontOver(f, g)
}

// passesDraw puts g through p, skin on the cells that wear one, over the backdrop in
// l.pic if backdrop.
func (l *Layer) passesDraw(f *glimage.Functions, g *frameGL, p *pipe, skin target, backdrop bool) {
	fr := g.f
	sz := fr.Size
	if p.lines.ensure(f, sz) {
		p.histOK, p.outOK = false, false
	}
	for i := range 2 {
		p.hist[i].ensure(f, sz)
		p.out[i].ensure(f, sz)
	}
	next := 1 - p.cur
	back := [3]float32{float32(fr.Background[0]) / 255, float32(fr.Background[1]) / 255, float32(fr.Background[2]) / 255}

	// The cells, on nothing.
	f.BindFramebuffer(glFramebuffer, p.lines.fbo)
	f.Viewport(0, 0, sz.X, sz.Y)
	f.ClearColor(0, 0, 0, 0)
	f.Clear(glColorBufferBit)
	halo := false
	f.Enable(glScissorTest)
	for i := range g.cells {
		c := &g.cells[i]
		at := c.at.Intersect(image.Rectangle{Max: sz})
		if at.Empty() {
			continue
		}
		// Texture row 0 is the frame's top, and so is the viewport's y 0.
		f.Viewport(c.at.Min.X, c.at.Min.Y, c.at.Dx(), c.at.Dy())
		f.Scissor(int32(at.Min.X), int32(at.Min.Y), int32(at.Dx()), int32(at.Dy())) //nolint:gosec // within the frame, a texture's size
		if skin.size != (image.Point{}) {
			l.skinDraw(f, c, skin, c.at.Size())
		}
		l.quadsDraw(f, c.quads, c.at.Size())
		l.gl.linesDraw(f, c, c.at.Size())
		l.modelsDraw(f, c, c.at.Size())
		if i == 0 && g.persists {
			l.persistDraw(f)
		} else if i == 0 && fr.ModelPersist != nil {
			l.persistKeptDraw(f, &fr.ModelPersist.Uniforms)
		}
		halo = halo || c.halo
	}
	f.Disable(glScissorTest)
	f.Viewport(0, 0, sz.X, sz.Y)

	// The XY's glow and Display's Persist, over the last frame.
	c := l.gl.compose
	f.BindFramebuffer(glFramebuffer, p.hist[next].fbo)
	f.UseProgram(c.prog)
	bindTex(f, 0, p.lines, c.u["uLines"])
	bindTex(f, 1, p.hist[p.cur], c.u["uOld"])
	f.Uniform3f(c.u["uBack"], back[0], back[1], back[2])
	f.Uniform1f(c.u["uKeep"], float32(fr.Glow))
	f.Uniform1i(c.u["uPersist"], boolInt(fr.Persist))
	f.Uniform1i(c.u["uOldOK"], boolInt(p.histOK))
	f.Uniform1i(c.u["uAdd"], boolInt(halo))
	l.gl.fullscreen(f)

	// The backdrop, the tint, the water and the tube.
	water := g.heights != nil
	if water {
		n := fr.Water.Grid
		l.water.ensureTexture(f, image.Pt(n, n), glLinear)
		upload(f, l.water, g.heights, image.Pt(n, n))
	}
	foamed := water && l.foamBend(f, fr.Water, sz)
	d := l.gl.display
	f.BindFramebuffer(glFramebuffer, p.out[next].fbo)
	f.Viewport(0, 0, sz.X, sz.Y)
	f.UseProgram(d.prog)
	bindTex(f, 0, p.hist[next], d.u["uM"])
	bindTex(f, 1, p.out[p.cur], d.u["uCrtOld"])
	if backdrop {
		bindTex(f, 2, l.pic, d.u["uBackdrop"])
	} else {
		bindTex(f, 2, p.lines, d.u["uBackdrop"])
	}
	if water {
		bindTex(f, 3, l.water, d.u["uHeight"])
		w := fr.Water
		f.Uniform1f(d.u["uAmount"], w.Amount)
		f.Uniform1f(d.u["uAspect2"], max(w.Aspect2, 1e-6))
		f.Uniform1f(d.u["uTexel"], 1/float32(w.Grid))
	} else {
		bindTex(f, 3, p.lines, d.u["uHeight"])
	}
	l.surfaceSet(f, g, p, foamed)
	f.Uniform1i(d.u["uWater"], boolInt(water))
	f.Uniform1i(d.u["uBackdropOK"], boolInt(backdrop))
	f.Uniform3f(d.u["uBack"], back[0], back[1], back[2])
	f.Uniform3f(d.u["uTint"], max(fr.Tint[0], 0), max(fr.Tint[1], 0), max(fr.Tint[2], 0))
	f.Uniform2f(d.u["uSize"], float32(sz.X), float32(sz.Y))
	if ph := fr.Phosphor; ph != nil {
		f.Uniform1i(d.u["uCrt"], 1)
		f.Uniform1i(d.u["uCrtOldOK"], boolInt(p.outOK))
		c, k := ph.Tube.Color(), ph.Tube.Keep(ph.Frames)
		f.Uniform3f(d.u["uPhColor"], c[0], c[1], c[2])
		f.Uniform3f(d.u["uPhKeep"], k[0], k[1], k[2])
	} else {
		f.Uniform1i(d.u["uCrt"], 0)
	}
	l.gl.fullscreen(f)
	f.ActiveTexture(glTexture0)
	if foamed {
		l.foamShine(f, g, p.hist[next], back)
	}
	p.cur, p.histOK, p.outOK = next, true, fr.Phosphor != nil
}

// quadsDraw draws qs into the bound framebuffer, whose viewport is size.
func (l *Layer) quadsDraw(f *glimage.Functions, qs []quadGL, size image.Point) {
	if len(qs) == 0 {
		return
	}
	for len(l.quadTex) < len(qs) {
		l.quadTex = append(l.quadTex, target{})
	}
	p := l.gl.quad
	f.UseProgram(p.prog)
	f.Uniform2f(p.u["uSize"], float32(size.X), float32(size.Y))
	f.Uniform1i(p.u["uPic"], 0)
	f.BindVertexArray(l.gl.quadArray)
	f.BindBuffer(glArrayBuffer, l.gl.buf)
	for i := range qs {
		q := &qs[i]
		t := &l.quadTex[i]
		t.ensureTexture(f, q.size, q.filter)
		upload(f, *t, q.pic, q.size)
		f.TexParameteri(glTexture2D, glTextureMinFilter, q.filter)
		f.TexParameteri(glTexture2D, glTextureMagFilter, q.filter)
		f.Uniform1f(p.u["uShift"], q.shift)
		f.Uniform1f(p.u["uAverageW"], q.averageW)
		f.BufferData(glArrayBuffer, len(q.vertices), glStreamDraw, q.vertices)
		f.DrawArrays(glTriangles, 0, q.n)
	}
	f.BindVertexArray(glimage.VertexArray{})
}

// skinDraw paints c's skin with pic into the bound framebuffer, whose
// viewport is size, through the quads' program: its triangles come
// farthest first, so the nearest is left on top.
func (l *Layer) skinDraw(f *glimage.Functions, c *cellGL, pic target, size image.Point) {
	if c.nSkin == 0 {
		return
	}
	p := l.gl.quad
	f.UseProgram(p.prog)
	f.Uniform2f(p.u["uSize"], float32(size.X), float32(size.Y))
	f.Uniform1f(p.u["uShift"], 0)
	f.Uniform1f(p.u["uAverageW"], 0)
	bindTex(f, 0, pic, p.u["uPic"])
	f.BindVertexArray(l.gl.quadArray)
	f.BindBuffer(glArrayBuffer, l.gl.buf)
	f.BufferData(glArrayBuffer, len(c.skin), glStreamDraw, c.skin)
	f.DrawArrays(glTriangles, 0, c.nSkin)
	f.BindVertexArray(glimage.VertexArray{})
}

// captureRead hands g's Capture the picture just drawn, at its size.
func (l *Layer) captureRead(f *glimage.Functions, g *frameGL) {
	fr := g.f
	sz := fr.CaptureSize
	l.captureDraw(f, g, &l.capture, sz)
	m := image.NewRGBA(image.Rectangle{Max: sz})
	f.ReadPixels(0, 0, sz.X, sz.Y, glRGBA, glUnsignedByte, m.Pix)
	fr.Capture(m)
}

// captureDraw draws the picture of g, just drawn, at sz into on, which stays bound.
func (l *Layer) captureDraw(f *glimage.Functions, g *frameGL, on *target, sz image.Point) {
	on.ensure(f, sz)
	f.BindFramebuffer(glFramebuffer, on.fbo)
	f.Viewport(0, 0, sz.X, sz.Y)
	l.gl.showDraw(f, *l.picture(g), sz, false)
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
	made bool // fbo was made
}

// ensure makes t size with a framebuffer, filtered linearly, and reports
// whether it was made anew.
func (t *target) ensure(f *glimage.Functions, size image.Point) bool {
	if !t.ensureTexture(f, size, glLinear) && t.made {
		return false
	}
	if t.made {
		f.DeleteFramebuffer(t.fbo)
	}
	t.fbo = f.CreateFramebuffer()
	t.made = true
	f.BindFramebuffer(glFramebuffer, t.fbo)
	f.FramebufferTexture2D(glFramebuffer, glColorAttachment0, glTexture2D, t.tex, 0)
	return true
}

// ensureTexture makes t's texture size, and reports whether it was made
// anew.
func (t *target) ensureTexture(f *glimage.Functions, size image.Point, filter int) bool {
	if t.size == size {
		return false
	}
	if t.size != (image.Point{}) {
		f.DeleteTexture(t.tex)
	}
	t.size = size
	t.tex = f.CreateTexture()
	f.ActiveTexture(glTexture0)
	f.BindTexture(glTexture2D, t.tex)
	f.TexImage2D(glTexture2D, 0, glRGBA8, size.X, size.Y, glRGBA, glUnsignedByte)
	f.TexParameteri(glTexture2D, glTextureMinFilter, filter)
	f.TexParameteri(glTexture2D, glTextureMagFilter, filter)
	f.TexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	f.TexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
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
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(v))), 4*len(v)) //nolint:gosec // a view of floats for the GPU upload
}

// shaderDraw draws s into out, sz, and reports whether it drew.
func (l *Layer) shaderDraw(f *glimage.Functions, s *sceneframe.Shader, out *target, sz image.Point) bool {
	if l.sgl == nil {
		l.sgl = &shaderGL{empty: l.gl.emptyArray}
		l.shader = shaderdraw.New(l.sgl)
		l.shader.Flip = true // texture row 0 is the top here, and a shader's bottom
	}
	l.sgl.f = f
	out.ensure(f, sz)
	l.sgl.out = *out
	l.shader.CameraSet(s.Camera)
	tell := func(err error) {
		if s.Failed != nil {
			s.Failed(err)
		}
	}
	if s.Program != l.tried {
		l.tried = s.Program
		if err := l.shader.ProgramSet(s.Program); err != nil {
			tell(err)
			return false
		}
		tell(nil)
	}
	if l.shader.Program() != s.Program {
		return false
	}
	if s.FeedbackClear {
		l.shader.FeedbackClear()
	}
	if err := l.shader.Draw(&s.Frame, nil, sz.X, sz.Y, s.Fade); err != nil {
		tell(err)
		return false
	}
	return true
}

// uncovered is all, segments or points, without the floats the models
// stand for.
func uncovered(all []float32, models []rasterview.Model, segments bool) []float32 {
	var out []float32
	at := 0
	for _, m := range models {
		r := m.Points
		if segments {
			r = m.Segments
		}
		if r[0] < at || r[1] > len(all) || r[0] > r[1] {
			return all // not what was recorded: draw it all as it was
		}
		out = append(out, all[at:r[0]]...)
		at = r[1]
	}
	return append(out, all[at:]...)
}

// uint16Bytes is v's memory as bytes, in the host's byte order.
func uint16Bytes(v []uint16) []byte {
	if len(v) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(v))), 2*len(v)) //nolint:gosec // a view of indices for the GPU upload
}

// modelsDraw draws c's models with the page's shaders into the bound
// framebuffer, whose viewport is size: a line up to brushMax wide as one
// pixel lines across its brush, as the segments are.
func (l *Layer) modelsDraw(f *glimage.Functions, c *cellGL, size image.Point) {
	if len(c.models) == 0 {
		return
	}
	if l.lgl == nil {
		l.lgl = &lineGL{}
	}
	if l.lines3D == nil {
		l.lines3D = linedraw.New(l.lgl)
	}
	l.lgl.f = f
	if err := l.lines3D.Init(); err != nil {
		l.modelsOff.Store(true)
		return
	}
	for i := range c.models {
		m := &c.models[i]
		l.lines3D.MeshDrawWide(&m.Mesh, m.Uniforms, m.Width, size.X, size.Y)
	}
}
