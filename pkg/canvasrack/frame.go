package canvasrack

import (
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/linedraw"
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
		f.Water != nil || f.Phosphor != nil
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

// framePasses are the passes' programs and textures: the lines on nothing,
// the afterglow kept in hist and the finished picture in out, each two
// textures taken in turn.
type framePasses struct {
	compose, display, show drawProgram
	lines                  drawTarget
	hist, out              [2]drawTarget
	cur                    int
	// histOK and outOK say hist[cur] and out[cur] hold a frame the next
	// may build on; drawn says out[cur] holds one to show.
	histOK, outOK, drawn bool
	backdropTex          any
	backdropSize         image.Point
	waterTex             any
	waterBytes           []byte
}

// programsNew compiles the passes' programs.
func (p *framePasses) programsNew(gl GL) error {
	var err error
	link := func(dst *drawProgram, fragment string, samplers []string, uniforms ...string) {
		if err == nil {
			*dst, err = programNew(gl, linedraw.FrameVertex, fragment, samplers, uniforms)
		}
	}
	link(&p.compose, linedraw.FrameComposeFragment, []string{"uLines", "uOld"},
		"uBack", "uKeep", "uPersist", "uOldOK", "uAdd")
	link(&p.display, linedraw.FrameDisplayFragment, []string{"uM", "uCrtOld", "uBackdrop", "uHeight"},
		"uBackdropOK", "uBack", "uTint", "uSize", "uWater", "uAmount", "uAspect2", "uTexel",
		"uCrt", "uCrtOldOK", "uPhColor", "uPhKeep")
	link(&p.show, frameShowFragment, []string{"uPanel"}, "uSize", "uOrigin")
	if err != nil {
		return err
	}
	p.backdropTex, p.waterTex = gl.TextureNew(), gl.TextureNew()
	return nil
}

// forget drops the frames kept: the next frame with passes starts afresh.
func (p *framePasses) forget() { p.histOK, p.outOK, p.drawn = false, false, false }

// draw shows f on the pane of a canvas size pixels, taking the passes a
// step first when f is fresh.
func (p *framePasses) draw(d *drawer, size image.Point, pane image.Rectangle, f *sceneframe.Frame, fresh bool) {
	if fresh || !p.drawn {
		p.step(d, f)
	}
	if !p.drawn {
		return
	}
	g := d.gl
	g.FramebufferBind(nil)
	g.Viewport(pane.Min.X, size.Y-pane.Max.Y, pane.Dx(), pane.Dy())
	g.ProgramUse(p.show.prog)
	t := &p.out[p.cur]
	g.TextureBind(0, t.tex)
	g.Uniform3f(p.show.u["uSize"], float32(t.size.X), float32(t.size.Y), 0)
	g.Uniform3f(p.show.u["uOrigin"], float32(pane.Min.X), float32(size.Y-pane.Max.Y), 0)
	g.VertexArrayBind(d.emptyArray)
	g.DrawArrays(glTriangles, 0, 3)
	g.Viewport(0, 0, size.X, size.Y)
}

// step draws f's lines and puts them through the passes into out.
func (p *framePasses) step(d *drawer, f *sceneframe.Frame) {
	g, sz := d.gl, f.Size
	if sz.X <= 0 || sz.Y <= 0 {
		return
	}
	resized := p.lines.ensure(g, sz)
	for i := range 2 {
		resized = p.hist[i].ensure(g, sz) || resized
		resized = p.out[i].ensure(g, sz) || resized
	}
	if resized {
		p.forget()
	}
	next := 1 - p.cur
	back := [3]float32{float32(f.Background[0]) / 255, float32(f.Background[1]) / 255, float32(f.Background[2]) / 255}

	// The cells, on nothing.
	g.FramebufferBind(p.lines.fb)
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
		d.linesDraw(&c.Lines, c.At.Size(), [3]uint8{}, -1)
		halo = halo || c.Lines.Halo
	}
	g.Viewport(0, 0, sz.X, sz.Y)
	g.VertexArrayBind(d.emptyArray)

	// The XY's glow and Display's Persist, over the last frame.
	c := &p.compose
	g.FramebufferBind(p.hist[next].fb)
	g.ProgramUse(c.prog)
	g.TextureBind(0, p.lines.tex)
	g.TextureBind(1, p.hist[p.cur].tex)
	g.Uniform3f(c.u["uBack"], back[0], back[1], back[2])
	g.Uniform1f(c.u["uKeep"], float32(f.Glow))
	g.Uniform1i(c.u["uPersist"], intOf(f.Persist))
	g.Uniform1i(c.u["uOldOK"], intOf(p.histOK))
	g.Uniform1i(c.u["uAdd"], intOf(halo))
	g.DrawArrays(glTriangles, 0, 3)

	// The backdrop, the tint, the water and the tube.
	backdrop := false
	if b := f.Backdrop; b != nil && b.Bounds().Size() == sz {
		if p.backdropSize != sz {
			p.backdropSize = sz
			g.TextureAlloc(p.backdropTex, sz.X, sz.Y)
		}
		g.TextureSubUpload(p.backdropTex, 0, 0, sz.X, sz.Y, d.rowsPacked(b, b.Bounds()))
		backdrop = true
	}
	w := f.Water
	water := w != nil && w.Grid > 0 && len(w.Heights) == w.Grid*w.Grid
	if water {
		g.TextureUpload(p.waterTex, w.Grid, w.Grid, p.heightsPacked(w.Heights))
	}
	dp := &p.display
	g.FramebufferBind(p.out[next].fb)
	g.ProgramUse(dp.prog)
	g.TextureBind(0, p.hist[next].tex)
	g.TextureBind(1, p.out[p.cur].tex)
	if backdrop {
		g.TextureBind(2, p.backdropTex)
	} else {
		g.TextureBind(2, p.lines.tex)
	}
	if water {
		g.TextureBind(3, p.waterTex)
		g.Uniform1f(dp.u["uAmount"], w.Amount)
		g.Uniform1f(dp.u["uAspect2"], max(w.Aspect2, 1e-6))
		g.Uniform1f(dp.u["uTexel"], 1/float32(w.Grid))
	} else {
		g.TextureBind(3, p.lines.tex)
	}
	g.Uniform1i(dp.u["uWater"], intOf(water))
	g.Uniform1i(dp.u["uBackdropOK"], intOf(backdrop))
	g.Uniform3f(dp.u["uBack"], back[0], back[1], back[2])
	g.Uniform3f(dp.u["uTint"], max(f.Tint[0], 0), max(f.Tint[1], 0), max(f.Tint[2], 0))
	g.Uniform2f(dp.u["uSize"], float32(sz.X), float32(sz.Y))
	if ph := f.Phosphor; ph != nil {
		col, keep := ph.Tube.Color(), ph.Tube.Keep(ph.Frames)
		g.Uniform1i(dp.u["uCrt"], 1)
		g.Uniform1i(dp.u["uCrtOldOK"], intOf(p.outOK))
		g.Uniform3f(dp.u["uPhColor"], col[0], col[1], col[2])
		g.Uniform3f(dp.u["uPhKeep"], keep[0], keep[1], keep[2])
	} else {
		g.Uniform1i(dp.u["uCrt"], 0)
	}
	g.DrawArrays(glTriangles, 0, 3)
	g.FramebufferBind(nil)
	p.cur, p.histOK, p.outOK, p.drawn = next, true, f.Phosphor != nil, true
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
