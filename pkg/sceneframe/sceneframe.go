// Package sceneframe is a picture of the model as a GPU draws it: the lines
// and textured planes pkg/rackhost records at the pane's full size, and
// what the CPU scene does to each frame after drawing it (the XY's glow,
// Display's Persist, the backdrop, the Palette's tint, the water and the
// Style module's phosphor), for the GPU to do instead. A frame the GPU
// cannot draw comes as a picture drawn on the CPU.
package sceneframe

import (
	"image"
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/shader"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Frame is one picture of the model.
type Frame struct {
	// Image, when set, is the whole picture drawn on the CPU, to be shown
	// stretched over the pane. The other fields are then unused.
	Image *rackpic.Image
	// Size is the frame's size in pixels.
	Size image.Point
	// Cells are what the frame shows, drawn in order over Background: the
	// one model, or the Grid's cells.
	Cells []Cell
	// Front, when set, is what the Fore knob brings in front of the panel, on a
	// frame that reaches over it: this frame's top left is at FrontAt in it.
	Front   *Frame
	FrontAt image.Point
	// FrontOver lays Front over this picture too: over the farther part of a model
	// cut in two, or over the water.
	FrontOver bool
	// Background is what the cells are drawn on.
	Background [3]uint8
	// Glow is the share of the last frame kept under this one (the XY's
	// GLOW), 0 for none.
	Glow float64
	// Persist keeps the last frame where this one shows only the
	// background (Display's Persist).
	Persist bool
	// Backdrop, when set, is Size and shows where the cells leave only the
	// background.
	Backdrop *image.RGBA
	// Shader, when set, is drawn where Backdrop would be, in its place:
	// the Shader model, or BEHIND's shader, and on the cells' Skin.
	Shader *Shader
	// Tint is added where the picture shows only the background (the
	// Palette's bg).
	Tint [3]float32
	// Water, when set, bends the picture through a water surface.
	Water *Water
	// Phosphor, when set, traces the picture on a CRT tube.
	Phosphor *Phosphor
	// Capture, when set, is handed the picture as shown, CaptureSize, for
	// a take (the Record module). It is called on the GPU's goroutine.
	Capture     func(*image.RGBA)
	CaptureSize image.Point
	// Take, when set, is given the picture as shown too, for a video as it is made.
	Take *Take
	// Crossfade, when set, gives up the picture shown before it over this one.
	Crossfade *Crossfade
	// ModelPersist, when set, is drawn over the first cell.
	ModelPersist *ModelPersist
}

// Take is how a video takes a frame: read back without holding up the window, and handed
// over some frames later.
type Take struct {
	// Size is how large the picture is drawn, and Crop the part of it that is wanted.
	Size image.Point
	Crop image.Rectangle
	// Into is a picture the size of Crop to read it in, nil to leave the frame out, and
	// Done is given it. Both are called on the GPU's goroutine.
	Into func() *image.RGBA
	Done func(*image.RGBA)
}

// Cell is a part of the frame and what is drawn in it, clipped to it.
type Cell struct {
	// At is where the cell is in the frame. Its lines and quads are in its
	// own pixels, (0, 0) at At.Min.
	At image.Rectangle
	// Quads are pictures on flat planes, drawn first, farthest first.
	Quads []Quad
	// Skin is SKIN's shader on the model's surface, drawn before the quads:
	// x and y in the cell's pixels, u and v as attractor.SkinMesh's (v 0
	// the picture's bottom), three points a triangle, the farthest first.
	// Drawn only with the frame's Shader.
	Skin []float32
	// Lines are drawn over the quads.
	Lines rasterview.Lines
}

// PersistFrame is which of f and its Front adds lines to what model persistence keeps:
// the Front, where f has none because all of the model is over the water.
func (f *Frame) PersistFrame() *Frame {
	if f.ModelPersist == nil && f.Front != nil && f.Front.ModelPersist != nil {
		return f.Front
	}
	return f
}

// Widened is c, a cell of a frame of size, in a frame of wide with that frame's top
// left at at: drawn past its edges, where it filled the frame it was in.
func (c Cell) Widened(size, wide, at image.Point) Cell {
	if c.At != (image.Rectangle{Max: size}) {
		c.At = c.At.Add(at)
		return c
	}
	dx, dy := float32(at.X), float32(at.Y)
	moved := func(v []float32, stride int) []float32 {
		v = slices.Clone(v)
		for i := 0; i+1 < len(v); i += stride {
			v[i], v[i+1] = v[i]+dx, v[i+1]+dy
		}
		return v
	}
	c.At = image.Rectangle{Max: wide}
	c.Skin = moved(c.Skin, 4)
	c.Quads = slices.Clone(c.Quads)
	for i := range c.Quads {
		q := &c.Quads[i]
		for _, p := range []*[2]float32{&q.BL, &q.BR, &q.TL} {
			p[0], p[1] = p[0]+dx, p[1]+dy
		}
		q.Triangles = moved(q.Triangles, 4)
	}
	c.Lines.Size = wide
	c.Lines.Segments, c.Lines.Points = moved(c.Lines.Segments, rasterview.LinesVertex), moved(c.Lines.Points, rasterview.LinesVertex)
	c.Lines.Models = slices.Clone(c.Lines.Models)
	for i := range c.Lines.Models {
		u := &c.Lines.Models[i].Uniforms
		u.P = linedraw.ProjectionWidened(u.P, size, wide, at)
	}
	return c
}

// Quad is a picture on a plane, as rasterview.View.RenderQuad draws it: its
// corners in the cell's pixels, the picture's bottom row along BL to BR.
type Quad struct {
	Pic        *image.RGBA
	BL, BR, TL [2]float32
	// Triangles, when there are any, are drawn with the picture in place of
	// the plane: x and y in the cell's pixels, u and v as Skin's, three
	// points a triangle, the farthest first.
	Triangles []float32
	// Shift scrolls the picture left by that share of its width, wrapping.
	Shift float32
	// Average makes a pixel over several of the picture's columns their
	// average, so scrolling detail does not flicker.
	Average bool
	// Smooth runs the picture's texels together, as a photograph's are.
	Smooth bool
	// Note says Pic is a plain plane never drawn into again, as the words
	// over the scene are: the same Pic is the same picture.
	Note bool
}

// Water is a water surface the picture is seen through (rackhost's
// waterLens): the picture read from where the surface's slope bends it.
type Water struct {
	// Grid is the surface's side in cells, and Heights its heights, Grid
	// by Grid with row 0 the top.
	Grid    int
	Heights []float32
	// Amount is how far a slope of 1 bends the picture, in the frame's
	// widths and heights.
	Amount float32
	// Aspect2 is the square of a cell's width over its height: a slope
	// across is that much less steep.
	Aspect2 float32
	// Mirror is how much of what Front has over the water is seen in it, and
	// MirrorScale how much smaller. 0 has nothing over it.
	Mirror, MirrorScale float32
	// Foam are the bubbles on it.
	Foam []linedraw.FoamBubble
}

// FoamBend is how far a tilt of 1 bends the picture round a bubble across and down, in
// the frame's widths and heights.
func (w *Water) FoamBend() [2]float32 {
	// A tilt is over one cell and Amount over the two of a central difference.
	return [2]float32{2 * w.Amount / float32(math.Sqrt(float64(max(w.Aspect2, 1e-6)))), 2 * w.Amount}
}

// FoamCapillary is the capillary length on the water, in pixels of a frame h tall.
func (w *Water) FoamCapillary(h int) float32 {
	return linedraw.FoamCapillary * float32(h) / 128
}

// Phosphor is the tube the model is traced on.
type Phosphor struct {
	Tube linedraw.Phosphor
	// Frames is how many sixtieths of a second have passed since the last
	// frame, for the retention (linedraw.Phosphor.Keep).
	Frames float64
}

// Shader is a fragment shader's frame (pkg/shader), drawn on the GPU.
type Shader struct {
	Program *shader.Program
	Frame   shader.Frame
	// Fade is how bright it is drawn, 0 to 1.
	Fade float64
	// Failed is told why Program cannot be drawn, or nil once it is, on the
	// GPU's goroutine.
	Failed func(error)
	// Camera is the camera's newest frame, nil while CAM is off.
	Camera *videoin.Frame
	// SkinOnly is set where the shader is only SKIN's, on the cells' Skin, and
	// not drawn behind them.
	SkinOnly bool
	// FeedbackClear blackens what the shader kept from earlier frames before
	// this one: the model changed, and its picture is not the new one's.
	FeedbackClear bool
}

// ModelPersist is model persistence (pkg/linedraw Ring): lines kept in the
// model's own coordinates, drawn over the first cell with the view they
// are seen through, faded by age and added to what is there.
type ModelPersist struct {
	// Push is what this frame adds, linedraw.MeshVertex floats a vertex,
	// in Mode.
	Push []float32
	Mode linedraw.Mode
	// Clear empties what was kept before Push is added.
	Clear bool
	// Uniforms pose and color the kept lines: the figure's, with M the
	// view and Now, Life and Gain set.
	Uniforms linedraw.Uniforms
}

// Crossfade is a picture given up for another (the Looks bay): what the drawer showed
// last, before the first frame with this Number, over the frame it comes with.
type Crossfade struct {
	Number   int
	Uniforms linedraw.TransitionUniforms
}

// Raster draws q small into dst, at scale k from at, for a monitor's copy of the frame.
func (q *Quad) Raster(dst *image.RGBA, k float64, at image.Point) {
	tris := q.Triangles
	if len(tris) == 0 {
		x, y := q.BR[0]+q.TL[0]-q.BL[0], q.BR[1]+q.TL[1]-q.BL[1]
		tris = []float32{
			q.BL[0], q.BL[1], 0, 0, q.BR[0], q.BR[1], 1, 0, q.TL[0], q.TL[1], 0, 1,
			q.TL[0], q.TL[1], 0, 1, q.BR[0], q.BR[1], 1, 0, x, y, 1, 1,
		}
	}
	rasterview.TrianglesRaster(dst, tris, q.Pic, k, at, float64(q.Shift))
}
