package framegl

import (
	"fmt"
	"image"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// GL is the WebGL 2 the canvas is drawn with: pkg/linedraw's, which the page
// and the Gio window draw the model's lines with, and the calls below. A
// port gives these and nothing else of the browser's GL.
type GL interface {
	linedraw.GL
	// Viewport is gl.viewport: x and y from the bottom left of what is
	// drawn into.
	Viewport(x, y, w, h int)
	// Clear clears all of what is drawn into to the color r, g, b, a.
	Clear(r, g, b, a float32)
	// TextureAlloc makes t w by h RGBA, empty, sampled nearest and clamped.
	TextureAlloc(t any, w, h int)
	// TextureSubUpload writes w by h pixels of rgba, rows packed, at x, y
	// of t, row 0 at the top.
	TextureSubUpload(t any, x, y, w, h int, rgba []byte)
	// TextureLinear samples t linearly from now on, for a pass that warps a picture.
	TextureLinear(t any)
	// FramebufferNew makes a framebuffer that draws into texture t.
	FramebufferNew(t any) any
	// FramebufferBind draws into fb from now on, the canvas for nil.
	FramebufferBind(fb any)
	// Uniform2f is gl.uniform2f, for a vec2 of the frame's passes.
	Uniform2f(loc any, a, b float32)
}

// The panel: one triangle over the canvas showing the panel's texture pixel
// for pixel, row 0 the top.
const panelFragment = `#version 300 es
precision highp float;
uniform sampler2D uPanel;
uniform vec3 uSize;
out vec4 fragColor;
void main() {
	ivec2 at = ivec2(int(gl_FragCoord.x), int(uSize.y) - 1 - int(gl_FragCoord.y));
	fragColor = vec4(texelFetch(uPanel, at, 0).rgb, 1.0);
}
`

// A picture of the model drawn on the CPU (sceneframe.Frame.Image),
// stretched over the viewport, the pane.
const pictureVertex = `#version 300 es
out vec2 vUV;
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
	vUV = vec2(p.x, 1.0 - p.y);
}
`

const pictureFragment = `#version 300 es
precision highp float;
uniform sampler2D uPanel;
in vec2 vUV;
out vec4 fragColor;
void main() {
	vec2 uv = vUV;
	fragColor = vec4(texture(uPanel, uv).rgb, 1.0);
}
`

// The model's lines and points, x, y, r, g, b, in the cell's pixels with
// row 0 the top, as rasterview records them. uFlip is 1 to draw row 0 at
// the viewport's top, the canvas's way, and -1 at its bottom, the way the
// frame's textures keep it.
const linesVertex = `#version 300 es
layout(location = 0) in vec2 aPos;
layout(location = 1) in vec3 aColor;
uniform vec3 uSize;
uniform float uFlip;
out vec3 vColor;
void main() {
	gl_Position = vec4(aPos.x / uSize.x * 2.0 - 1.0, uFlip * (1.0 - aPos.y / uSize.y * 2.0), 0.0, 1.0);
	gl_PointSize = uSize.z;
	vColor = aColor;
}
`

const linesFragment = `#version 300 es
precision highp float;
in vec3 vColor;
out vec4 fragColor;
void main() {
	fragColor = vec4(vColor, 1.0);
}
`

// Program is a linked program and its uniforms by name.
type Program struct {
	Prog     any
	Uniforms map[string]any
}

// Drawer holds the GL objects the canvas is drawn with.
type Drawer struct {
	gl                     GL
	panel, picture, lines  Program
	panelTex, pictureTex   any
	panelSize, pictureSize image.Point
	emptyArray, linesArray any
	linesBuf               any
	staging                []byte
	passes                 framePasses
	crossed                crossfade
	// target is the framebuffer Compose draws into, nil for the canvas.
	target any
}

// DrawerNew compiles the programs.
func DrawerNew(gl GL) (*Drawer, error) {
	d := &Drawer{gl: gl}
	var err error
	link := func(dst *Program, vertex, fragment string, samplers []string, uniforms ...string) {
		if err == nil {
			*dst, err = ProgramNew(gl, vertex, fragment, samplers, uniforms)
		}
	}
	link(&d.panel, linedraw.FrameVertex, panelFragment, []string{"uPanel"}, "uSize")
	link(&d.picture, pictureVertex, pictureFragment, []string{"uPanel"})
	link(&d.lines, linesVertex, linesFragment, nil, "uSize", "uFlip")
	if err != nil {
		return nil, err
	}
	if err := d.passes.programsNew(gl); err != nil {
		return nil, err
	}
	d.panelTex, d.pictureTex = gl.TextureNew(), gl.TextureNew()
	d.emptyArray, d.linesArray = gl.VertexArrayNew(), gl.VertexArrayNew()
	d.linesBuf = gl.BufferNew()
	gl.VertexArrayBind(d.linesArray)
	gl.ArrayAlloc(d.linesBuf, rasterview.LinesVertex)
	gl.AttribFloats(0, 2, rasterview.LinesVertex, 0)
	gl.AttribFloats(1, 3, rasterview.LinesVertex, 2)
	gl.VertexArrayBind(nil)
	return d, nil
}

// ProgramNew links vertex and fragment, gives its samplers texture units
// 0 up in order, and looks up its uniforms.
func ProgramNew(gl GL, vertex, fragment string, samplers, uniforms []string) (Program, error) {
	p, log, ok := gl.ProgramNew(vertex, fragment)
	if !ok {
		return Program{}, fmt.Errorf("framegl: a program did not build: %s", log)
	}
	gl.ProgramUse(p)
	for unit, name := range samplers {
		if loc, ok := gl.UniformLocation(p, name); ok {
			gl.Uniform1i(loc, unit)
		}
	}
	u := make(map[string]any, len(uniforms))
	for _, name := range uniforms {
		if loc, ok := gl.UniformLocation(p, name); ok {
			u[name] = loc
		}
	}
	return Program{Prog: p, Uniforms: u}, nil
}

// PanelUpload copies changed of img to the panel's texture, or all of it
// when changed is nil or img is a new size.
func (d *Drawer) PanelUpload(img *image.RGBA, changed []image.Rectangle) {
	b := img.Bounds()
	if b.Size() != d.panelSize {
		d.panelSize = b.Size()
		d.gl.TextureAlloc(d.panelTex, d.panelSize.X, d.panelSize.Y)
		changed = nil
	}
	if changed == nil {
		changed = []image.Rectangle{b}
	}
	for _, c := range changed {
		c = c.Intersect(b)
		if c.Empty() {
			continue
		}
		d.gl.TextureSubUpload(d.panelTex, c.Min.X-b.Min.X, c.Min.Y-b.Min.Y, c.Dx(), c.Dy(), d.rowsPacked(img, c))
	}
}

// rowsPacked is the pixels of img in c, one row straight after another:
// img's own memory when c is as wide as img, else a copy.
func (d *Drawer) rowsPacked(img *image.RGBA, c image.Rectangle) []byte {
	row := 4 * c.Dx()
	o := img.PixOffset(c.Min.X, c.Min.Y)
	if row == img.Stride {
		return img.Pix[o : o+row*c.Dy()]
	}
	px := d.staging[:0]
	for y := c.Min.Y; y < c.Max.Y; y++ {
		o := img.PixOffset(c.Min.X, y)
		px = append(px, img.Pix[o:o+row]...)
	}
	d.staging = px
	return px
}

// panelDraw draws the panel in the viewport that is set, if it is of size.
func (d *Drawer) panelDraw(size image.Point) {
	if d.panelSize != size {
		return
	}
	g := d.gl
	g.ProgramUse(d.panel.Prog)
	g.Uniform3f(d.panel.Uniforms["uSize"], float32(size.X), float32(size.Y), 0)
	g.TextureBind(0, d.panelTex)
	g.VertexArrayBind(d.emptyArray)
	g.DrawArrays(Triangles, 0, 3)
}

// PanelOver draws the part at of the panel once more, over the model that Compose drew.
func (d *Drawer) PanelOver(size image.Point, at image.Rectangle) {
	g := d.gl
	at = at.Intersect(image.Rectangle{Max: size})
	g.FramebufferBind(d.target)
	g.BlendAdd(false)
	g.Viewport(at.Min.X, size.Y-at.Max.Y, at.Dx(), at.Dy())
	d.panelDraw(size)
	g.VertexArrayBind(nil)
	g.Viewport(0, 0, size.X, size.Y)
}

// Compose draws the canvas, size device pixels: the panel, then the model
// over its pane. fresh says f was not drawn before: the frame's passes
// (frame.go) take a step for it, and show an old one as it was.
func (d *Drawer) Compose(size image.Point, pane image.Rectangle, f *sceneframe.Frame, fresh bool) {
	g := d.gl
	g.FramebufferBind(d.target)
	g.BlendAdd(false)
	g.Viewport(0, 0, size.X, size.Y)
	g.Clear(0, 0, 0, 1)
	d.panelDraw(size)
	defer g.VertexArrayBind(nil)
	if f == nil || pane.Empty() {
		return
	}
	defer d.passes.frontDraw(d, size, pane.Min, f, fresh)
	if f.Crossfade != nil && d.crossed.draw(d, size, pane, f, fresh) {
		d.crossed.last, d.crossed.passed = f, true
		return
	}
	d.crossed.picture = nil
	d.crossed.last, d.crossed.passed = f, f.Image == nil && framePassesWanted(f)
	if f.Image != nil {
		d.pictureDraw(size, pane, f)
		return
	}
	if framePassesWanted(f) {
		d.passes.draw(d, size, pane, f, fresh)
		return
	}
	d.passes.forget()
	for i := range f.Cells {
		c := &f.Cells[i]
		at := c.At.Add(pane.Min).Intersect(pane)
		if at.Empty() {
			continue
		}
		// The viewport's y is from the canvas's bottom.
		cell := c.At.Add(pane.Min)
		g.Viewport(cell.Min.X, size.Y-cell.Max.Y, cell.Dx(), cell.Dy())
		d.linesDraw(&c.Lines, cell.Size(), f.Background, 1)
	}
	g.Viewport(0, 0, size.X, size.Y)
}

// Triangles is gl.TRIANGLES, which linedraw.Mode does not name.
const Triangles linedraw.Mode = 0x0004

// linesDraw draws l's segments and points into the bound viewport, size
// pixels: one pixel lines as they are, wider ones as triangles, row 0 at
// the top for flip 1 and at the bottom for -1.
func (d *Drawer) linesDraw(l *rasterview.Lines, size image.Point, back [3]uint8, flip float32) {
	g := d.gl
	const n = rasterview.LinesVertex
	g.ProgramUse(d.lines.Prog)
	g.VertexArrayBind(d.linesArray)
	width := float32(max(l.Width, 1))
	g.Uniform3f(d.lines.Uniforms["uSize"], float32(size.X), float32(size.Y), width)
	g.Uniform1f(d.lines.Uniforms["uFlip"], flip)
	if back != [3]uint8{} {
		// The cell's ground, as two triangles over it.
		w, h := float32(size.X), float32(size.Y)
		r, gr, b := float32(back[0])/255, float32(back[1])/255, float32(back[2])/255
		g.ArrayData(d.linesBuf, []float32{
			0, 0, r, gr, b, w, 0, r, gr, b, 0, h, r, gr, b,
			0, h, r, gr, b, w, 0, r, gr, b, w, h, r, gr, b,
		})
		g.AttribFloats(0, 2, n, 0)
		g.AttribFloats(1, 3, n, 2)
		g.DrawArrays(Triangles, 0, 6)
	}
	if len(l.Segments) >= 2*n {
		if width <= 1 {
			g.ArrayData(d.linesBuf, l.Segments)
			g.AttribFloats(0, 2, n, 0)
			g.AttribFloats(1, 3, n, 2)
			g.DrawArrays(linedraw.Lines, 0, len(l.Segments)/n)
		} else {
			tri := linedraw.SegmentsWide(l.Segments, width)
			g.ArrayData(d.linesBuf, tri)
			g.AttribFloats(0, 2, n, 0)
			g.AttribFloats(1, 3, n, 2)
			g.DrawArrays(Triangles, 0, len(tri)/n)
		}
	}
	if len(l.Points) >= n {
		g.ArrayData(d.linesBuf, l.Points)
		g.AttribFloats(0, 2, n, 0)
		g.AttribFloats(1, 3, n, 2)
		g.DrawArrays(linedraw.Points, 0, len(l.Points)/n)
	}
}

// pictureDraw stretches the frame's CPU picture over the pane.
func (d *Drawer) pictureDraw(size image.Point, pane image.Rectangle, f *sceneframe.Frame) {
	g, m := d.gl, f.Image
	if m.W <= 0 || m.H <= 0 || len(m.Px) < 3*m.W*m.H {
		return
	}
	px := d.pictureBytes(m)
	if sz := image.Pt(m.W, m.H); sz != d.pictureSize {
		d.pictureSize = sz
		g.TextureAlloc(d.pictureTex, m.W, m.H)
	}
	g.TextureSubUpload(d.pictureTex, 0, 0, m.W, m.H, px)
	g.Viewport(pane.Min.X, size.Y-pane.Max.Y, pane.Dx(), pane.Dy())
	g.ProgramUse(d.picture.Prog)
	g.TextureBind(0, d.pictureTex)
	g.VertexArrayBind(d.emptyArray)
	g.DrawArrays(Triangles, 0, 3)
	g.Viewport(0, 0, size.X, size.Y)
}

// TargetSet has Compose draw into framebuffer fb, a texture the size it is
// given, or onto the canvas for nil.
func (d *Drawer) TargetSet(fb any) { d.target = fb }

// PersistAdd keeps f's model persistence for the next frame drawn with
// passes: a frame the rack made and Compose never drew still adds its
// lines.
func (d *Drawer) PersistAdd(f *sceneframe.Frame) {
	if f != nil && f.Image == nil {
		d.passes.persistQ.add(f)
	}
}

// pictureBytes is a scene picture as RGBA, in the drawer's own memory.
func (d *Drawer) pictureBytes(m *rackpic.Image) []byte {
	px := d.staging[:0]
	for i := range m.W * m.H {
		px = append(px, m.Px[3*i], m.Px[3*i+1], m.Px[3*i+2], 255)
	}
	d.staging = px
	return px
}
