package framegl

import (
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// The frame's passes past its lines, as the Gio window draws them
// (gio/scenegl) and with its shaders (linedraw.Frame*): the XY's glow and
// Display's Persist over the last frame, then the backdrop, the Palette's
// tint, the water and the phosphor tube. The lines are drawn into a
// texture on nothing, and each pass into a texture of its own, row 0 the
// top as rackhost records the frame; the last is shown on the pane.

// The frame's finished picture, row 0 the top, onto the canvas's pane at
// uOrigin, uSize pixels.
const frameShowFragment = `#version 300 es
precision highp float;
uniform sampler2D uPanel;
uniform vec3 uSize;
uniform vec3 uOrigin;
out vec4 fragColor;
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy - uOrigin.xy);
	p.y = int(uSize.y) - 1 - p.y;
	fragColor = vec4(texelFetch(uPanel, p, 0).rgb, 1.0);
}
`

// framePassesWanted reports whether f needs a pass past its lines.
func framePassesWanted(f *sceneframe.Frame) bool {
	return f.Glow > 0 || f.Persist || f.Backdrop != nil || f.Tint != [3]float32{} ||
		f.Water != nil || f.Phosphor != nil || frameModels(f)
}

// drawTarget is a texture drawn into through its framebuffer.
type drawTarget struct {
	tex, fb any
	size    image.Point
}

// ensure makes t size, and reports whether it was made or sized anew.
func (t *drawTarget) ensure(gl GL, size image.Point) bool {
	if t.tex == nil {
		t.tex = gl.TextureNew()
		gl.TextureAlloc(t.tex, size.X, size.Y)
		t.fb, t.size = gl.FramebufferNew(t.tex), size
		return true
	}
	if t.size == size {
		return false
	}
	gl.TextureAlloc(t.tex, size.X, size.Y)
	t.size = size
	return true
}

// framePipe is a frame's way through the passes: the lines on nothing, the
// afterglow kept in hist and the finished picture in out, each two textures taken
// in turn.
type framePipe struct {
	lines     drawTarget
	hist, out [2]drawTarget
	cur       int
	// histOK and outOK say hist[cur] and out[cur] hold a frame the next
	// may build on; drawn says out[cur] holds one to show.
	histOK, outOK, drawn bool
}

// framePasses are the passes' programs and textures.
type framePasses struct {
	compose, display, shown, over Program
	framePipe                     // the scene's
	// front is that of what the Fore knob brings in front of the panel.
	front framePipe
	// bubbles draw the water's foam, whose bend is in foam. bubblesOff is set once
	// they cannot be drawn.
	bubbles      *linedraw.Foam
	bubblesOff   bool
	foam         drawTarget
	backdropTex  any
	backdropSize image.Point
	backdropOf   *image.RGBA // the picture backdropTex holds
	waterTex     any
	waterBytes   []byte
	// blankTex is bound to every unit while lines are drawn into a
	// texture, so no sampler reads the one being drawn into.
	blankTex any
	// The models' line drawer, made at the first model, and model
	// persistence's ring and what waits to be pushed to it.
	models    *linedraw.Drawer
	modelsOff bool
	ring      linedraw.Ring
	persistQ  persistQueue
	segs, pts []float32
}

// programsNew compiles the passes' programs.
func (p *framePasses) programsNew(gl GL) error {
	var err error
	link := func(dst *Program, fragment string, samplers []string, uniforms ...string) {
		if err == nil {
			*dst, err = ProgramNew(gl, linedraw.FrameVertex, fragment, samplers, uniforms)
		}
	}
	link(&p.compose, linedraw.FrameComposeFragment, []string{"uLines", "uOld"},
		"uBack", "uKeep", "uPersist", "uOldOK", "uAdd")
	link(&p.display, linedraw.FrameDisplayFragment, []string{"uM", "uCrtOld", "uBackdrop", "uHeight", "uAbove", "uFoam"},
		"uBackdropOK", "uBack", "uTint", "uSize", "uWater", "uAmount", "uAspect2", "uTexel",
		"uMirror", "uMirrorScale", "uAboveAt", "uFoamBend",
		"uCrt", "uCrtOldOK", "uPhColor", "uPhKeep")
	link(&p.shown, frameShowFragment, []string{"uPanel"}, "uSize", "uOrigin")
	link(&p.over, linedraw.FrameFrontFragment, []string{"uPic"}, "uBack", "uSize", "uOrigin", "uFlip")
	if err != nil {
		return err
	}
	p.backdropTex, p.waterTex, p.blankTex = gl.TextureNew(), gl.TextureNew(), gl.TextureNew()
	gl.TextureAlloc(p.blankTex, 1, 1)
	return nil
}

// forget drops the frames kept: the next frame with passes starts afresh.
func (p *framePipe) forget() { p.histOK, p.outOK, p.drawn = false, false, false }

// draw shows f on the pane of a canvas size pixels, taking the passes a
// step first when f is fresh.
func (p *framePasses) draw(d *Drawer, size image.Point, pane image.Rectangle, f *sceneframe.Frame, fresh bool) {
	if fresh || !p.drawn {
		p.step(d, f)
	}
	if !p.drawn {
		return
	}
	p.show(d, size, pane, p.out[p.cur].tex, p.out[p.cur].size)
}

// show draws a finished picture, sized pixels, on the pane.
func (p *framePasses) show(d *Drawer, size image.Point, pane image.Rectangle, picture any, sized image.Point) {
	g := d.gl
	g.FramebufferBind(d.target)
	g.Viewport(pane.Min.X, size.Y-pane.Max.Y, pane.Dx(), pane.Dy())
	g.ProgramUse(p.shown.Prog)
	g.TextureBind(0, picture)
	g.Uniform3f(p.shown.Uniforms["uSize"], float32(sized.X), float32(sized.Y), 0)
	g.Uniform3f(p.shown.Uniforms["uOrigin"], float32(pane.Min.X), float32(size.Y-pane.Max.Y), 0)
	g.VertexArrayBind(d.emptyArray)
	g.DrawArrays(Triangles, 0, 3)
	g.Viewport(0, 0, size.X, size.Y)
}

// frontDraw draws f's Front over the canvas, size pixels, with f's top left at at.
func (p *framePasses) frontDraw(d *Drawer, size, at image.Point, f *sceneframe.Frame, fresh bool) {
	if f.Front == nil {
		p.front.forget()
		return
	}
	if fresh && f.Water == nil || !p.front.drawn {
		p.pipeStep(d, f.Front, &p.front, nil)
	}
	if !p.front.drawn {
		return
	}
	g, sz := d.gl, p.front.out[p.front.cur].size
	at = at.Sub(f.FrontAt)
	back := f.Front.Background
	g.FramebufferBind(d.target)
	g.BlendAdd(false)
	g.Viewport(0, 0, size.X, size.Y)
	g.ProgramUse(p.over.Prog)
	g.TextureBind(0, p.front.out[p.front.cur].tex)
	g.Uniform3f(p.over.Uniforms["uBack"], float32(back[0])/255, float32(back[1])/255, float32(back[2])/255)
	g.Uniform3f(p.over.Uniforms["uSize"], float32(sz.X), float32(sz.Y), 0)
	g.Uniform3f(p.over.Uniforms["uOrigin"], float32(at.X), float32(size.Y-at.Y-sz.Y), 0)
	g.Uniform1i(p.over.Uniforms["uFlip"], 1)
	g.VertexArrayBind(d.emptyArray)
	g.DrawArrays(Triangles, 0, 3)
}

// step draws f's lines and puts them through the passes into out.
func (p *framePasses) step(d *Drawer, f *sceneframe.Frame) {
	if f.Water != nil && f.Front != nil {
		// What is over the water first, for the water to mirror.
		p.pipeStep(d, f.Front, &p.front, f)
		p.pipeStep(d, f, &p.framePipe, nil)
		return
	}
	p.pipeStep(d, f, &p.framePipe, nil)
}

// pipeStep is step into t. of is the frame f is the Front of, where f is one and
// may keep the model's lines in its place.
func (p *framePasses) pipeStep(d *Drawer, f *sceneframe.Frame, t *framePipe, of *sceneframe.Frame) {
	g, sz := d.gl, f.Size
	if sz.X <= 0 || sz.Y <= 0 {
		return
	}
	resized := t.lines.ensure(g, sz)
	for i := range 2 {
		resized = t.hist[i].ensure(g, sz) || resized
		resized = t.out[i].ensure(g, sz) || resized
	}
	if resized {
		t.forget()
	}
	next := 1 - t.cur
	back := [3]float32{float32(f.Background[0]) / 255, float32(f.Background[1]) / 255, float32(f.Background[2]) / 255}

	// The cells, on nothing.
	g.FramebufferBind(t.lines.fb)
	for unit := range 6 {
		g.TextureBind(unit, p.blankTex)
	}
	g.Viewport(0, 0, sz.X, sz.Y)
	g.Clear(0, 0, 0, 0)
	halo := false
	for i := range f.Cells {
		c := &f.Cells[i]
		if c.At.Intersect(image.Rectangle{Max: sz}).Empty() {
			continue
		}
		// Texture row 0 is the frame's top, and so is the viewport's y 0.
		g.Viewport(c.At.Min.X, c.At.Min.Y, c.At.Dx(), c.At.Dy())
		p.cellDraw(d, c)
		if i == 0 && (t == &p.framePipe || of != nil && of.PersistFrame() == f) {
			p.persistDraw(g)
		} else if i == 0 && f.ModelPersist != nil {
			p.persistKeptDraw(g, &f.ModelPersist.Uniforms)
		}
		halo = halo || c.Lines.Halo
	}
	g.Viewport(0, 0, sz.X, sz.Y)
	g.VertexArrayBind(d.emptyArray)

	// The XY's glow and Display's Persist, over the last frame.
	c := &p.compose
	g.FramebufferBind(t.hist[next].fb)
	g.ProgramUse(c.Prog)
	g.TextureBind(0, t.lines.tex)
	g.TextureBind(1, t.hist[t.cur].tex)
	g.Uniform3f(c.Uniforms["uBack"], back[0], back[1], back[2])
	g.Uniform1f(c.Uniforms["uKeep"], float32(f.Glow))
	g.Uniform1i(c.Uniforms["uPersist"], intOf(f.Persist))
	g.Uniform1i(c.Uniforms["uOldOK"], intOf(t.histOK))
	g.Uniform1i(c.Uniforms["uAdd"], intOf(halo))
	g.DrawArrays(Triangles, 0, 3)

	// The backdrop, the tint, the water and the tube.
	backdrop := false
	if b := f.Backdrop; b != nil && b.Bounds().Size() == sz {
		if p.backdropSize != sz {
			p.backdropSize, p.backdropOf = sz, nil
			g.TextureAlloc(p.backdropTex, sz.X, sz.Y)
		}
		if p.backdropOf != b {
			p.backdropOf = b
			g.TextureSubUpload(p.backdropTex, 0, 0, sz.X, sz.Y, d.rowsPacked(b, b.Bounds()))
		}
		backdrop = true
	}
	w := f.Water
	water := w != nil && w.Grid > 0 && len(w.Heights) == w.Grid*w.Grid
	if water {
		g.TextureUpload(p.waterTex, w.Grid, w.Grid, p.heightsPacked(w.Heights))
	}
	foamed := water && p.foamBend(g, w, sz)
	g.VertexArrayBind(d.emptyArray)
	dp := &p.display
	g.FramebufferBind(t.out[next].fb)
	g.ProgramUse(dp.Prog)
	g.TextureBind(0, t.hist[next].tex)
	g.TextureBind(1, t.out[t.cur].tex)
	if backdrop {
		g.TextureBind(2, p.backdropTex)
	} else {
		g.TextureBind(2, t.lines.tex)
	}
	if water {
		g.TextureBind(3, p.waterTex)
		g.Uniform1f(dp.Uniforms["uAmount"], w.Amount)
		g.Uniform1f(dp.Uniforms["uAspect2"], max(w.Aspect2, 1e-6))
		g.Uniform1f(dp.Uniforms["uTexel"], 1/float32(w.Grid))
		bend, mirror := float32(0), float32(0)
		if foamed {
			g.TextureBind(5, p.foam.tex)
			bend = linedraw.FoamBendMax
		}
		if f.Front != nil && p.front.drawn {
			g.TextureBind(4, p.front.out[p.front.cur].tex)
			mirror = w.Mirror
			g.Uniform1f(dp.Uniforms["uMirrorScale"], w.MirrorScale)
			g.Uniform2f(dp.Uniforms["uAboveAt"], float32(f.FrontAt.X), float32(f.FrontAt.Y))
		}
		g.Uniform1f(dp.Uniforms["uFoamBend"], bend)
		g.Uniform1f(dp.Uniforms["uMirror"], mirror)
	} else {
		g.TextureBind(3, t.lines.tex)
	}
	g.Uniform1i(dp.Uniforms["uWater"], intOf(water))
	g.Uniform1i(dp.Uniforms["uBackdropOK"], intOf(backdrop))
	g.Uniform3f(dp.Uniforms["uBack"], back[0], back[1], back[2])
	g.Uniform3f(dp.Uniforms["uTint"], max(f.Tint[0], 0), max(f.Tint[1], 0), max(f.Tint[2], 0))
	g.Uniform2f(dp.Uniforms["uSize"], float32(sz.X), float32(sz.Y))
	if ph := f.Phosphor; ph != nil {
		col, keep := ph.Tube.Color(), ph.Tube.Keep(ph.Frames)
		g.Uniform1i(dp.Uniforms["uCrt"], 1)
		g.Uniform1i(dp.Uniforms["uCrtOldOK"], intOf(t.outOK))
		g.Uniform3f(dp.Uniforms["uPhColor"], col[0], col[1], col[2])
		g.Uniform3f(dp.Uniforms["uPhKeep"], keep[0], keep[1], keep[2])
	} else {
		g.Uniform1i(dp.Uniforms["uCrt"], 0)
	}
	g.DrawArrays(Triangles, 0, 3)
	if foamed {
		g.TextureBind(0, t.hist[next].tex)
		g.TextureBind(1, p.blankTex)
		light := linedraw.FoamLight{Back: back, AboveOK: f.Front != nil && p.front.drawn, AboveAt: f.FrontAt}
		if light.AboveOK {
			g.TextureBind(1, p.front.out[p.front.cur].tex)
		}
		p.bubbles.ShineDraw(w.Foam, sz, light)
	}
	g.FramebufferBind(nil)
	t.cur, t.histOK, t.outOK, t.drawn = next, true, f.Phosphor != nil, true
}

// foamBend draws what w's bubbles bend into p.foam, sz pixels, and reports whether
// there are any.
func (p *framePasses) foamBend(g GL, w *sceneframe.Water, sz image.Point) bool {
	if len(w.Foam) == 0 || p.bubblesOff {
		return false
	}
	if p.bubbles == nil {
		p.bubbles = linedraw.FoamNew(g)
		if p.bubbles.Init() != nil {
			p.bubblesOff = true
			return false
		}
	}
	p.foam.ensure(g, sz)
	g.FramebufferBind(p.foam.fb)
	g.Clear(0, 0, 0, 0)
	p.bubbles.BendDraw(w.Foam, sz, w.FoamBend(), w.FoamCapillary(sz.Y))
	return true
}

// heightsPacked is the water's heights as the page packs them: the height
// from 0 to 1 in R, and what R's byte leaves of it in G.
func (p *framePasses) heightsPacked(heights []float32) []byte {
	px := p.waterBytes[:0]
	for _, h := range heights {
		v := float64(min(max(h, -1), 1)+1) / 2 * 255
		hi := math.Floor(v)
		px = append(px, byte(hi), byte(math.Min((v-hi)*255, 255)), 0, 255)
	}
	p.waterBytes = px
	return px
}

// intOf is a GLSL bool as an int uniform.
func intOf(b bool) int {
	if b {
		return 1
	}
	return 0
}

// frameModels reports whether a cell of f has models to draw with
// linedraw's shaders, or f has model persistence.
func frameModels(f *sceneframe.Frame) bool {
	if f.ModelPersist != nil {
		return true
	}
	for i := range f.Cells {
		if len(f.Cells[i].Lines.Models) > 0 {
			return true
		}
	}
	return false
}

// persistQueue is model persistence's pushes since the last step: the
// page may skip a frame the rack made, and its lines are kept all the same.
type persistQueue struct {
	push  []float32
	mode  linedraw.Mode
	clear bool
	look  *linedraw.Uniforms
}

// add queues f's model persistence.
func (q *persistQueue) add(f *sceneframe.Frame) {
	p := f.PersistFrame().ModelPersist
	if p == nil {
		q.look = nil
		return
	}
	if p.Clear || p.Mode != q.mode {
		q.push, q.clear = q.push[:0], true
	}
	q.push, q.mode = append(q.push, p.Push...), p.Mode
	// No more than the ring holds, should no frame be drawn for a while.
	if most := linedraw.RingCapDefault * linedraw.MeshVertex; len(q.push) > most {
		q.push = append(q.push[:0], q.push[len(q.push)-most:]...)
	}
	u := p.Uniforms
	q.look = &u
}

// modelsReady makes the line drawer, and reports whether the models can be
// drawn with it.
func (p *framePasses) modelsReady(gl GL) bool {
	if p.modelsOff {
		return false
	}
	if p.models == nil {
		p.models = linedraw.New(gl)
	}
	if err := p.models.Init(); err != nil {
		p.modelsOff = true
		return false
	}
	return true
}

// cellDraw draws cell c into the bound viewport, row 0 at its bottom: its
// segments and points, and its models with linedraw's shaders where they
// can be, without the segments they were also recorded as.
func (p *framePasses) cellDraw(d *Drawer, c *sceneframe.Cell) {
	size := c.At.Size()
	if len(c.Lines.Models) == 0 || !p.modelsReady(d.gl) {
		d.linesDraw(&c.Lines, size, [3]uint8{}, -1)
		return
	}
	l := c.Lines
	p.segs = uncovered(p.segs[:0], l.Segments, l.Models, true)
	p.pts = uncovered(p.pts[:0], l.Points, l.Models, false)
	l.Segments, l.Points = p.segs, p.pts
	d.linesDraw(&l, size, [3]uint8{}, -1)
	for i := range l.Models {
		m := &l.Models[i]
		p.models.MeshDrawWide(&m.Mesh, m.Uniforms, m.Width, size.X, size.Y)
	}
}

// persistDraw adds what model persistence keeps to the bound framebuffer,
// whose viewport is the first cell's.
func (p *framePasses) persistDraw(gl GL) {
	q := &p.persistQ
	look := q.look
	if look == nil || !p.modelsReady(gl) {
		if look == nil && p.ring.Len() > 0 {
			p.ring.Clear()
		}
		q.push, q.clear = q.push[:0], false
		return
	}
	if q.clear {
		p.ring.Clear()
	}
	if len(q.push) > 0 {
		p.ring.Push(gl, q.mode, q.push)
	}
	q.push, q.clear = q.push[:0], false
	p.persistKeptDraw(gl, look)
}

// persistKeptDraw adds what is kept, as look has it, to what is drawn into.
func (p *framePasses) persistKeptDraw(gl GL, look *linedraw.Uniforms) {
	if p.ring.Len() == 0 || !p.modelsReady(gl) {
		return
	}
	p.models.UniformsSet(look)
	gl.BlendAdd(true)
	p.ring.Draw(gl, look.Now-look.Life)
	gl.BlendAdd(false)
}

// uncovered appends to dst all, segments or points, without the floats
// the models stand for.
func uncovered(dst, all []float32, models []rasterview.Model, segments bool) []float32 {
	at := 0
	for _, m := range models {
		r := m.Points
		if segments {
			r = m.Segments
		}
		if r[0] < at || r[1] > len(all) || r[0] > r[1] {
			return append(dst[:0], all...) // not what was recorded: draw it all as it was
		}
		dst = append(dst, all[at:r[0]]...)
		at = r[1]
	}
	return append(dst, all[at:]...)
}
