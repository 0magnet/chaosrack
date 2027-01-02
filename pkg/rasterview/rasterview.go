// Package rasterview is a software twin of pkg/attractor's WebGL line
// renderer: the same pose composition (Rx·Ry·Rz), the same gradient
// fragment shader ported to Go, drawing indexed line lists into an
// image.RGBA instead of a canvas. It exists for hosts without a GPU — a
// terminal UI paints the pixel buffer as half-block cells, a test
// encodes it to PNG — so the models look the same everywhere they
// appear. Stdlib only, so it builds anywhere (TinyGo included).
package rasterview

import (
	"image"
	"math"
	"slices"
	"sync"

	"github.com/0magnet/chaosrack/pkg/colormap"
	"github.com/0magnet/chaosrack/pkg/colorspace"
	"github.com/0magnet/chaosrack/pkg/linedraw"
)

// SourceTrail colors by position ALONG THE TRAIL rather than by a model
// coordinate: the head of the trail is one end of the palette and the tail the
// other.
//
// It is the only source whose parameter is monotonic along the path, which
// matters to more than looks. An SVG writer can encode it as a handful of
// solid-colored runs, where a model axis makes the color oscillate with the
// trajectory and needs a run per segment.
const SourceTrail = 3

// SourceCamera is the source that colors a point by the camera (Camera),
// linedraw.CameraSource.
const SourceCamera = 14

// Gradient is the coloring model of pkg/attractor's fragment shader: a
// source axis the gradient parameter t follows, and a palette applied to
// it. The zero value is invisible — start from DefaultGradient.
type Gradient struct {
	Source  int // t follows: 0=X, 1=Y, 2=Z (model space), 3=along the trail
	Colors  int // palette: 1=monochrome, 2=two-color, 3=three-color, 4=rainbow, 5 up the named colormaps (pkg/colormap)
	Base    [3]float32
	Mid     [3]float32
	Top     [3]float32
	Freq    float32 // rainbow cycles, or crossings of a colormap, over the range
	Phase   float32 // rainbow hue offset
	Shift   float32 // where a colormap starts, in crossings of it
	Reverse bool
	// Camera, with Source SourceCamera, is the picture each point takes
	// its color from where it lands on the screen, the picture cut to the
	// frame's shape; nil, and Z colors it.
	Camera *image.RGBA
	// CameraFit has the picture fitted to the figure instead.
	CameraFit *CameraFit
	// Drift is how far the palette has turned with time, in crossings
	// (colormap.DriftStep): taken from every map's index but mono's.
	Drift float32
	// BackNegative has the half of the figure that is turned away in inverted colors.
	BackNegative bool
}

// CameraFit is a picture over the front of a figure, fixed to it: how much of the picture
// goes by in the figure's width, across and up, and what of it is at the figure's middle.
// It repeats. With Screen it stands still behind the figure, Scale being of what fills the
// frame. linedraw.Uniforms.CameraMap at 2 and 3 is the same.
type CameraFit struct {
	Scale, Middle [2]float32
	Screen        bool
}

// at is the color of pic at x, y of a figure from lo to hi.
func (f *CameraFit) at(pic *image.RGBA, x, y float32, lo, hi [3]float32) [3]float32 {
	wide := max(hi[0]-lo[0], hi[1]-lo[1], 0.001)
	part := func(v, lo, hi float32, k int) float64 {
		p := float64((v-(lo+hi)/2)/wide*f.Scale[k] + f.Middle[k])
		return p - math.Floor(p)
	}
	u, v := part(x, lo[0], hi[0], 0), 1-part(y, lo[1], hi[1], 1)
	w, h := pic.Rect.Dx(), pic.Rect.Dy()
	c := pic.RGBAAt(pic.Rect.Min.X+min(int(u*float64(w)), w-1), pic.Rect.Min.Y+min(int(v*float64(h)), h-1))
	return [3]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

// behind is the color of pic behind x, y of a frame w by h.
func (f *CameraFit) behind(pic *image.RGBA, x, y float64, w, h int) [3]float32 {
	x, y = f.screenAt(x, y, w, h)
	return cameraAt(pic, x, y, w, h)
}

// screenAt is where of the frame it has what is seen at x, y.
func (f *CameraFit) screenAt(x, y float64, w, h int) (float64, float64) {
	part := func(v float64, size, k int, middle float32) float64 {
		p := (v/float64(size)-0.5)*float64(f.Scale[k]) + 0.5
		if middle != 0.5 || p < 0 || p > 1 {
			p += float64(middle) - 0.5
			p -= math.Floor(p)
		}
		return p * float64(size)
	}
	return part(x, w, 0, f.Middle[0]), part(y, h, 1, f.Middle[1])
}

// DefaultGradient is the look the attractor starts with on the web: a
// two-color red→blue gradient along model Z, with the page's green as the
// middle swatch a three-color map mixes through.
func DefaultGradient() Gradient {
	return Gradient{
		Source: 2,
		Colors: 2,
		Base:   [3]float32{1, 0, 0},
		Mid:    [3]float32{0, 1, 0},
		Top:    [3]float32{0, 0, 1},
		Freq:   1,
	}
}

// View is a pose and projection. Angles compose Rx·Ry·Rz like the WebGL
// renderer's rebuildModelMatrix; auto-rotate is advancing AngleY.
type View struct {
	// Holes lets a mesh be seen through itself where its picture is transparent.
	Holes                  bool
	AngleX, AngleY, AngleZ float64
	Dist                   float64 // camera distance in model units; 0 = orthographic
	// Lens is the tangent of half the angle the camera sees up the frame. The
	// camera then stands where Scale puts it (Dist is not read), as the page's does.
	Lens    float64
	Scale   float64 // model fills Scale of the half-frame; 0 = 0.85
	BackDim float64 // 0..1: dim the far hemisphere; the page does this only for the swarm
	// PixelAspect is a pixel's width over its height; 0 = 1 (square). A
	// frame of half terminal cells stretched over a page is not square — a
	// half cell of a 9×19.7 font is 0.91 as wide as it is tall — and drawn
	// square it comes out that much wider than the same model in WebGL.
	PixelAspect float64
	// PanX and PanY slide the picture right and up by that much of the
	// model's own units, as the View module's X and Y move the page's camera
	// and its target together: the model moves, its pose does not.
	PanX, PanY float64
	// LineWidth is how many pixels across a line is drawn; 0 is one.
	LineWidth int
	// Points, with no indices, draws vertices Points[0] up to Points[1] each
	// as a single point. Indices are uint16, so a point figure drawn as
	// zero-length segments stopped at 65536 points; this has no such limit.
	Points [2]int
	// Record, when set, takes the lines and points instead of dst, which
	// is then only the frame's size and is not drawn in.
	Record *Lines
	// Lights are how bright a beam is at each vertex (attractor.Figure): the
	// colors are that much brighter, and the brighter lines are over the
	// dimmer, as on a tube. None, and every vertex is as bright.
	Lights []float32
	// Dwells are how long the beam lingers at each vertex of a trail, 1 being as long as
	// on the whole (linedraw.StepDwells): the colors are that much brighter.
	Dwells []float32
	// Cut leaves out one side of a plane.
	Cut Cut
	// Spill, when set, is how far past the frame what Record takes may reach, in its
	// pixels.
	Spill image.Rectangle
}

// Render draws an indexed line list (xyz triples + endpoint pairs, as
// pkg/geom generates and gl.LINES consumes) over whatever dst already
// holds. The frame is not cleared: composite onto a backdrop by copying
// it in first.
func (v View) Render(dst *image.RGBA, vertices []float32, indices []uint16, g Gradient) {
	v.RenderAges(dst, vertices, indices, g, nil)
}

// RenderAges is Render with each vertex's place along the trail given, the
// parameter a trail-sourced gradient colors by: as a page model hands its
// shader a fourth coordinate of its own (a Turtle's tint, a waterfall slice's
// depth). Without one for every vertex, a vertex's place is its order.
func (v View) RenderAges(dst *image.RGBA, vertices []float32, indices []uint16, g Gradient, ages []float32) {
	v.RenderColors(dst, vertices, indices, g, ages, nil)
}

// modelBounds is what the shader's uMin and uMax normalize the gradient by, and the
// radius the projection fits. vertices is not empty.
func modelBounds(vertices []float32) (lo, hi [3]float32, radius float64) {
	for a := range 3 {
		lo[a], hi[a] = vertices[a], vertices[a]
	}
	for i := range len(vertices) / 3 {
		x, y, z := vertices[i*3], vertices[i*3+1], vertices[i*3+2]
		for a, val := range [3]float32{x, y, z} {
			if val < lo[a] {
				lo[a] = val
			}
			if val > hi[a] {
				hi[a] = val
			}
		}
		if l := math.Sqrt(float64(x*x + y*y + z*z)); l > radius {
			radius = l
		}
	}
	if radius == 0 {
		radius = 1
	}
	return lo, hi, radius
}

// RenderColors is RenderAges with each vertex's own color, for a picture
// whose colors are its own rather than the gradient's: a terminal's cells.
// Without one for every vertex, the gradient colors them.
func (v View) RenderColors(dst *image.RGBA, vertices []float32, indices []uint16, g Gradient, ages []float32, colors [][3]float32) {
	n := len(vertices) / 3
	if n == 0 || dst == nil {
		return
	}
	b := dst.Bounds()
	pw, ph := b.Dx(), b.Dy()
	if pw == 0 || ph == 0 {
		return
	}

	lo, hi, maxLen := modelBounds(vertices)
	p := v.projector(pw, ph, maxLen)

	// Per-vertex screen position, depth, and color.
	placed := vertexPlacesPool.Get().(*vertexPlaces) //nolint:errcheck // the pool holds nothing else
	defer vertexPlacesPool.Put(placed)
	placed.x, placed.y = slices.Grow(placed.x[:0], n)[:n], slices.Grow(placed.y[:0], n)[:n]
	placed.color = slices.Grow(placed.color[:0], n)[:n]
	placed.depth = slices.Grow(placed.depth[:0], n)[:n]
	px, py, cr := placed.x, placed.y, placed.color
	camera := g.Source == SourceCamera && g.Camera != nil && !g.Camera.Rect.Empty()
	reach := max(float64(max(hi[0]-lo[0], hi[1]-lo[1], hi[2]-lo[2])), 1e-3)
	if len(colors) != n {
		colors = nil // the gradient colors every vertex
	}
	for i := range n {
		var z3 float64
		px[i], py[i], z3 = p.at(float64(vertices[i*3]), float64(vertices[i*3+1]), float64(vertices[i*3+2]))
		placed.depth[i] = z3

		age := float32(0)
		switch {
		case len(ages) == n:
			age = ages[i]
		case n > 1:
			age = float32(i) / float32(n-1)
		}
		var c [3]float32
		if camera && g.CameraFit != nil && g.CameraFit.Screen {
			c = g.CameraFit.behind(g.Camera, px[i], py[i], pw, ph)
		} else if camera && g.CameraFit != nil {
			c = g.CameraFit.at(g.Camera, vertices[i*3], vertices[i*3+1], lo, hi)
		} else if camera {
			c = cameraAt(g.Camera, px[i], py[i], pw, ph)
		} else if i < len(colors) {
			c = colors[i]
		} else {
			c = g.colorAt(vertices[i*3], vertices[i*3+1], vertices[i*3+2], lo, hi, age)
		}
		away := g.BackNegative && z3 < 0
		if g.Source == SourceMask {
			near := float32(min(max(0.5+z3/reach, 0), 1))
			c = [3]float32{1, 0, near}
			if away {
				c = [3]float32{0, 1, near}
			}
		} else if away {
			c = [3]float32{1 - c[0], 1 - c[1], 1 - c[2]}
		}
		if z3 < 0 && v.BackDim > 0 {
			dim := float32(1 - v.BackDim)
			c[0] *= dim
			c[1] *= dim
			c[2] *= dim
		}
		cr[i] = c
	}
	indices = v.light(cr, indices)
	if v.Record != nil {
		segFrom, ptFrom := len(v.Record.Segments), len(v.Record.Points)
		p.v.record(image.Pt(pw, ph), px, py, placed.depth, cr, indices)
		if colors == nil && !camera {
			v.modelRecord(p, vertices, indices, g, ages, lo, hi, segFrom, ptFrom)
		}
		return
	}

	// A line LineWidth across is a square brush that wide, centered on it.
	brush := max(v.LineWidth, 1)
	pen := brushOf(dst, brush)
	defer pen.lift()

	// DDA over each segment, color interpolated between endpoints.
	for i := 0; i+1 < len(indices); i += 2 {
		a, bIdx := int(indices[i]), int(indices[i+1])
		if a >= n || bIdx >= n {
			continue
		}
		dx, dy := px[bIdx]-px[a], py[bIdx]-py[a]
		// Only the part on the picture is stepped: a trajectory that blows
		// up puts its ends millions of pixels out, and a step a pixel is
		// then billions of steps.
		t0, t1, ok := clipSegment(px[a], py[a], dx, dy, float64(b.Min.X-brush), float64(b.Min.Y-brush), float64(b.Max.X+brush), float64(b.Max.Y+brush))
		c0, c1, kept := p.v.Cut.span(placed.depth[a], placed.depth[bIdx])
		if t0, t1 = max(t0, c0), min(t1, c1); !ok || !kept || t0 > t1 {
			continue
		}
		steps := int(math.Max(math.Abs(dx), math.Abs(dy))*(t1-t0)) + 1
		for s := 0; s <= steps; s++ {
			t := t0 + (t1-t0)*float64(s)/float64(steps)
			var c [3]float32
			for k := range 3 {
				c[k] = cr[a][k] + float32(t)*(cr[bIdx][k]-cr[a][k])
			}
			pen.put(int(px[a]+dx*t), int(py[a]+dy*t), c)
		}
	}
	if indices == nil {
		for i := max(v.Points[0], 0); i < min(v.Points[1], n); i++ {
			if p.v.Cut.Keeps(placed.depth[i]) {
				pen.put(int(px[i]), int(py[i]), cr[i])
			}
		}
	}
}

// colorAt ports the fragment shader's coloring: t from the source axis
// normalized over the model bounds, then the palette.
func (g Gradient) colorAt(x, y, z float32, minV, maxV [3]float32, age float32) [3]float32 {
	var t float32
	if g.Source == SourceTrail {
		// Age along the trail: the parameter is handed in, because the answer
		// is WHERE IN THE PATH this point is and no coordinate of the point
		// knows that.
		t = clamp01(age)
	} else {
		var val, lo, hi float32
		switch g.Source {
		case 0:
			val, lo, hi = x, minV[0], maxV[0]
		case 1:
			val, lo, hi = y, minV[1], maxV[1]
		default:
			val, lo, hi = z, minV[2], maxV[2]
		}
		span := hi - lo
		if span < 0.001 {
			span = 0.001
		}
		t = clamp01((val - lo) / span)
	}
	t = g.index(t)
	if g.Colors == 4 {
		return colorspace.FromHSV(t, 1, 1)
	}
	switch g.Colors {
	case 1:
		return g.Base
	case 3:
		if t < 0.5 {
			return mix(g.Base, g.Mid, t*2)
		}
		return mix(g.Mid, g.Top, (t-0.5)*2)
	}
	// The named colormaps the page's MAP offers past the first four: heat,
	// blue, gray, turbo, viridis and magma, from the one table both the trace
	// and the spectrogram draw with.
	if idx, ok := colormap.Index(g.Colors); ok {
		r, gg, b, _ := colormap.At(idx, float64(t)).RGBA()
		return [3]float32{float32(r) / 0xffff, float32(gg) / 0xffff, float32(b) / 0xffff}
	}
	return mix(g.Base, g.Top, t)
}

func mix(a, b [3]float32, t float32) [3]float32 {
	return [3]float32{
		a[0] + t*(b[0]-a[0]),
		a[1] + t*(b[1]-a[1]),
		a[2] + t*(b[2]-a[2]),
	}
}

func clamp01(v float32) float32 {
	if !(v > 0) { // or not a number, of a flow that ran off
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ColorAt is colorAt for callers outside this package that draw the same
// trajectory some other way.
//
// The SVG writer is the one that needs it. It emits a path rather than pixels,
// so it cannot go through Render, and without this it had a hardcoded stroke:
// the same model exported twice came out rainbow as a PNG and flat cyan as an
// SVG, from one --colors flag that only half the formats honored.
func (g Gradient) ColorAt(x, y, z float32, lo, hi [3]float32, age float32) [3]float32 {
	return g.colorAt(x, y, z, lo, hi, age)
}

// ModelBounds is the per-axis extent Render normalizes the gradient over.
// A caller coloring the same points itself has to use the same bounds, or the
// two pictures put the palette in different places.
func ModelBounds(vertices []float32) (lo, hi [3]float32) {
	n := len(vertices) / 3
	if n == 0 {
		return lo, hi
	}
	for a := range 3 {
		lo[a], hi[a] = vertices[a], vertices[a]
	}
	for i := range n {
		for a := range 3 {
			v := vertices[i*3+a]
			if v < lo[a] {
				lo[a] = v
			}
			if v > hi[a] {
				hi[a] = v
			}
		}
	}
	return lo, hi
}

// clipSegment is the part of the segment from (x, y) by (dx, dy) inside the
// rectangle, as the span t0..t1 of its parameter (Liang–Barsky); ok is false
// when none of it is inside, or when an end is not a number.
func clipSegment(x, y, dx, dy, xmin, ymin, xmax, ymax float64) (t0, t1 float64, ok bool) {
	for _, v := range [4]float64{x, y, dx, dy} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, 0, false
		}
	}
	t0, t1 = 0, 1
	for _, e := range [4][2]float64{{-dx, x - xmin}, {dx, xmax - x}, {-dy, y - ymin}, {dy, ymax - y}} {
		p, q := e[0], e[1]
		if p == 0 {
			if q < 0 {
				return 0, 0, false
			}
			continue
		}
		r := q / p
		if p < 0 {
			t0 = max(t0, r)
		} else {
			t1 = min(t1, r)
		}
		if t0 > t1 {
			return 0, 0, false
		}
	}
	return t0, t1, true
}

// cameraAt is pic's color at x, y of a pw by ph frame, pic cut to the
// frame's shape and filling it, as BEHIND's camera is drawn.
func cameraAt(pic *image.RGBA, x, y float64, pw, ph int) [3]float32 {
	at := cameraPlace(pic, x, y, pw, ph)
	c := pic.RGBAAt(at.X, at.Y)
	return [3]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

// cameraPlace is where in pic that is.
func cameraPlace(pic *image.RGBA, x, y float64, pw, ph int) image.Point {
	tw, th := pic.Rect.Dx(), pic.Rect.Dy()
	fa, pa := float64(pw)/float64(ph), float64(tw)/float64(th)
	sx, sy := 1.0, pa/fa
	if fa < pa {
		sx, sy = fa/pa, 1
	}
	u := 0.5 + (x/float64(pw)-0.5)*sx
	v := 0.5 + (y/float64(ph)-0.5)*sy
	return image.Pt(pic.Rect.Min.X+min(max(int(u*float64(tw)), 0), tw-1), pic.Rect.Min.Y+min(max(int(v*float64(th)), 0), th-1))
}

// light dims each vertex's color by the beam's light there and gives indices in
// the order to draw them in, both as they are where there are no lights.
func (v View) light(colors [][3]float32, indices []uint16) []uint16 {
	if len(v.Dwells) == len(colors) {
		for i := range colors {
			for k := range colors[i] {
				colors[i][k] = min(colors[i][k]*v.Dwells[i], 1)
			}
		}
	}
	if len(v.Lights) != len(colors) {
		return indices
	}
	for i := range colors {
		for k := range colors[i] {
			colors[i][k] = min(colors[i][k]*v.Lights[i]+linedraw.LightWhite(v.Lights[i]), 1)
		}
	}
	if indices == nil {
		return nil
	}
	return litOrder(indices, v.Lights)
}

// lightSteps is how finely litOrder tells lights apart.
const lightSteps = 24

// litOrder is the pairs of indices with the brighter lines last, without those
// that are dark at both ends.
func litOrder(indices []uint16, lights []float32) []uint16 {
	step := func(i int) int {
		a, b := int(indices[i]), int(indices[i+1])
		if a >= len(lights) || b >= len(lights) {
			return -1
		}
		light := max(lights[a], lights[b])
		if light <= 0 {
			return -1
		}
		return min(int(light*lightSteps/2), lightSteps-1)
	}
	var from [lightSteps + 1]int
	for i := 0; i+1 < len(indices); i += 2 {
		if s := step(i); s >= 0 {
			from[s+1] += 2
		}
	}
	for s := range lightSteps {
		from[s+1] += from[s]
	}
	out := make([]uint16, from[lightSteps])
	for i := 0; i+1 < len(indices); i += 2 {
		if s := step(i); s >= 0 {
			copy(out[from[s]:], indices[i:i+2])
			from[s] += 2
		}
	}
	return out
}

// vertexPlaces is where a draw's vertices are in the frame, and their colors.
type vertexPlaces struct {
	x, y, depth []float64
	color       [][3]float32
}

// vertexPlacesPool keeps them from draw to draw, as a frame has thousands.
var vertexPlacesPool = sync.Pool{New: func() any { return new(vertexPlaces) }}
