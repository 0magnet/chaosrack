package canvasrack

import (
	"fmt"
	"image"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// GL is the WebGL 2 the canvas is drawn with: pkg/linedraw's, which the page
// and the Gio window draw the model's lines with, and four calls more. A
// port gives these and nothing else of the browser's GL.
type GL interface {
	linedraw.GL
	// Viewport is gl.viewport: x and y from the canvas's bottom left.
	Viewport(x, y, w, h int)
	// Clear clears the whole canvas to the color r, g, b.
	Clear(r, g, b float32)
	// TextureAlloc makes t w by h RGBA, empty, sampled nearest and clamped.
	TextureAlloc(t any, w, h int)
	// TextureSubUpload writes w by h pixels of rgba, rows packed, at x, y
	// of t, row 0 at the top.
	TextureSubUpload(t any, x, y, w, h int, rgba []byte)
}

// The panel: one triangle over the canvas showing the panel's texture pixel
// for pixel, row 0 the top.
const panelVertex = `#version 300 es
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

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
// row 0 the top, as rasterview records them.
const linesVertex = `#version 300 es
layout(location = 0) in vec2 aPos;
layout(location = 1) in vec3 aColor;
uniform vec3 uSize;
out vec3 vColor;
void main() {
	gl_Position = vec4(aPos.x / uSize.x * 2.0 - 1.0, 1.0 - aPos.y / uSize.y * 2.0, 0.0, 1.0);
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

// drawProgram is a linked program and its one uniform besides the texture.
type drawProgram struct {
	prog any
	size any
}

// drawer holds the GL objects the canvas is drawn with.
type drawer struct {
	gl                     GL
	panel, picture, lines  drawProgram
	panelTex, pictureTex   any
	panelSize, pictureSize image.Point
	emptyArray, linesArray any
	linesBuf               any
	staging                []byte
}

// drawerNew compiles the programs.
func drawerNew(gl GL) (*drawer, error) {
	d := &drawer{gl: gl}
	var err error
	if d.panel, err = programNew(gl, panelVertex, panelFragment); err != nil {
		return nil, err
	}
	if d.picture, err = programNew(gl, pictureVertex, pictureFragment); err != nil {
		return nil, err
	}
	if d.lines, err = programNew(gl, linesVertex, linesFragment); err != nil {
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

func programNew(gl GL, vertex, fragment string) (drawProgram, error) {
	p, log, ok := gl.ProgramNew(vertex, fragment)
	if !ok {
		return drawProgram{}, fmt.Errorf("canvasrack: a program did not build: %s", log)
	}
	size, _ := gl.UniformLocation(p, "uSize")
	if tex, ok := gl.UniformLocation(p, "uPanel"); ok {
		gl.ProgramUse(p)
		gl.Uniform1i(tex, 0)
	}
	return drawProgram{prog: p, size: size}, nil
}

// panelUpload copies changed of img to the panel's texture, or all of it
// when changed is nil or img is a new size.
func (d *drawer) panelUpload(img *image.RGBA, changed []image.Rectangle) {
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
func (d *drawer) rowsPacked(img *image.RGBA, c image.Rectangle) []byte {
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

// compose draws the canvas, size device pixels: the panel, then the model
// over its pane.
func (d *drawer) compose(size image.Point, pane image.Rectangle, f *sceneframe.Frame) {
	g := d.gl
	g.BlendAdd(false)
	g.Viewport(0, 0, size.X, size.Y)
	g.Clear(0, 0, 0)
	if d.panelSize == size {
		g.ProgramUse(d.panel.prog)
		g.Uniform3f(d.panel.size, float32(size.X), float32(size.Y), 0)
		g.TextureBind(0, d.panelTex)
		g.VertexArrayBind(d.emptyArray)
		g.DrawArrays(glTriangles, 0, 3)
	}
	if f == nil || pane.Empty() {
		g.VertexArrayBind(nil)
		return
	}
	if f.Image != nil {
		d.pictureDraw(size, pane, f)
		g.VertexArrayBind(nil)
		return
	}
	for i := range f.Cells {
		c := &f.Cells[i]
		at := c.At.Add(pane.Min).Intersect(pane)
		if at.Empty() {
			continue
		}
		// The viewport's y is from the canvas's bottom.
		cell := c.At.Add(pane.Min)
		g.Viewport(cell.Min.X, size.Y-cell.Max.Y, cell.Dx(), cell.Dy())
		d.linesDraw(&c.Lines, cell.Size(), f.Background)
	}
	g.Viewport(0, 0, size.X, size.Y)
	g.VertexArrayBind(nil)
}

// glTriangles is gl.TRIANGLES, which linedraw.Mode does not name.
const glTriangles linedraw.Mode = 0x0004

// linesDraw draws l's segments and points into the bound viewport, size
// pixels: one pixel lines as they are, wider ones as triangles.
func (d *drawer) linesDraw(l *rasterview.Lines, size image.Point, back [3]uint8) {
	g := d.gl
	const n = rasterview.LinesVertex
	g.ProgramUse(d.lines.prog)
	g.VertexArrayBind(d.linesArray)
	width := float32(max(l.Width, 1))
	g.Uniform3f(d.lines.size, float32(size.X), float32(size.Y), width)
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
		g.DrawArrays(glTriangles, 0, 6)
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
			g.DrawArrays(glTriangles, 0, len(tri)/n)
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
func (d *drawer) pictureDraw(size image.Point, pane image.Rectangle, f *sceneframe.Frame) {
	g, m := d.gl, f.Image
	if m.W <= 0 || m.H <= 0 || len(m.Px) < 3*m.W*m.H {
		return
	}
	px := d.staging[:0]
	for i := range m.W * m.H {
		px = append(px, m.Px[3*i], m.Px[3*i+1], m.Px[3*i+2], 255)
	}
	d.staging = px
	if sz := image.Pt(m.W, m.H); sz != d.pictureSize {
		d.pictureSize = sz
		g.TextureAlloc(d.pictureTex, m.W, m.H)
	}
	g.TextureSubUpload(d.pictureTex, 0, 0, m.W, m.H, px)
	g.Viewport(pane.Min.X, size.Y-pane.Max.Y, pane.Dx(), pane.Dy())
	g.ProgramUse(d.picture.prog)
	g.Uniform3f(d.picture.size, float32(pane.Dx()), float32(pane.Dy()), 0)
	g.TextureBind(0, d.pictureTex)
	g.VertexArrayBind(d.emptyArray)
	g.DrawArrays(glTriangles, 0, 3)
	g.Viewport(0, 0, size.X, size.Y)
}
