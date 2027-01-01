package rasterview

import (
	"image"
	"slices"

	"github.com/0magnet/chaosrack/pkg/linedraw"
)

// Lines are the segments and points a View records instead of drawing them
// (View.Record), for a GPU to draw at the frame's full size. Each vertex is
// five numbers: x and y in the frame's pixels, then red, green and blue.
type Lines struct {
	// Size is the frame the vertices are placed in.
	Size image.Point
	// Segments are pairs of vertices, a line between each pair.
	Segments []float32
	// Points are vertices each drawn as a point.
	Points []float32
	// Width is how many pixels across a line or point is: the widest
	// recorded.
	Width int
	// Halo draws each line with a dim glow round it, as the page's XY scope
	// draws its beam.
	Halo bool
	// ModelsWanted asks for Models as well as the segments and points.
	ModelsWanted bool
	// Models are what was drawn in the model's own coordinates, with the
	// pose, projection and gradient to draw it with pkg/linedraw, the
	// page's shaders: one for each draw that can go that way, in order.
	Models []Model
}

// Model is one draw's figure for pkg/linedraw, and the part of the
// segments and points it stands for.
type Model struct {
	Mesh linedraw.Mesh
	// Uniforms pose and color the mesh. P places it in the frame's
	// pixels with row 0 at clip y -1, as the segments are placed.
	Uniforms linedraw.Uniforms
	// Segments and Points are the floats of Lines.Segments and
	// Lines.Points the model was also recorded as, [from, to).
	Segments, Points [2]int
	// Width is how many pixels across its lines are.
	Width int
}

// modelWidthMax is the widest line a Model is drawn with: wider ones are
// the segments' quads.
const modelWidthMax = 4

// modelRecord appends the draw to l.Models when it can be drawn that way:
// colored by the gradient, nothing dimmed, no halo, no wider than
// modelWidthMax. segFrom and ptFrom are where the draw's segments and
// points start.
func (v View) modelRecord(p projector, vertices []float32, indices []uint16, g Gradient, ages []float32, lo, hi [3]float32, segFrom, ptFrom int) {
	l := v.Record
	width := max(v.LineWidth, 1)
	if !l.ModelsWanted || l.Halo || v.BackDim > 0 || width > modelWidthMax {
		return
	}
	if v.Cut.Side != 0 && segFrom == len(l.Segments) && ptFrom == len(l.Points) {
		return // all of it is on the other side
	}
	n := len(vertices) / 3
	m := Model{Width: width, Segments: [2]int{segFrom, len(l.Segments)}, Points: [2]int{ptFrom, len(l.Points)}}
	m.Mesh.Vertices = vertices
	if len(ages) == n {
		m.Mesh.Ages = slices.Clone(ages)
	}
	if len(v.Lights) == n {
		m.Mesh.Lights = slices.Clone(v.Lights)
	}
	if len(v.Dwells) == n {
		m.Mesh.Dwells = v.Dwells
	}
	if indices != nil {
		m.Mesh.Indices = indices
	} else {
		m.Mesh.Points = v.Points
	}
	u := linedraw.UniformsDefault()
	u.P = linedraw.Projection(linedraw.Frame{
		W: l.Size.X, H: l.Size.Y, Scale: p.r, Aspect: p.aspect, Dist: p.v.Dist,
		PanX: v.PanX, PanY: v.PanY, Down: true,
	})
	u.M = linedraw.Rotation(v.AngleX, v.AngleY, v.AngleZ)
	u.Source, u.Colors, u.Reverse, u.BackNegative = g.Source, g.Colors, g.Reverse, g.BackNegative
	if u.Source > SourceTrail || u.Source < 0 {
		u.Source = 2 // colorAt's default: Z
	}
	u.Base, u.Mid, u.Top = g.Base, g.Mid, g.Top
	u.Freq, u.Phase, u.Shift, u.Drift = g.Freq, g.Phase, g.Shift, g.Drift
	u.Min, u.Max = lo, hi
	u.PointSize = linedraw.PointSize(width)
	u.SplitSide, u.SplitZ = v.Cut.Side, float32(v.Cut.Z)
	m.Uniforms = u
	l.Models = append(l.Models, m)
}

// LinesVertex is how many numbers a vertex of Lines takes.
const LinesVertex = 5

// Reset empties l for another frame, keeping its storage.
func (l *Lines) Reset() {
	*l = Lines{Segments: l.Segments[:0], Points: l.Points[:0], ModelsWanted: l.ModelsWanted, Models: l.Models[:0]}
}

// record adds the segments of indices, and points Points[0] up to
// Points[1] when there are no indices, at the frame positions px, py in
// colors cr: the part of each segment in the frame, as Render steps it.
func (v View) record(size image.Point, px, py, depth []float64, cr [][3]float32, indices []uint16) {
	l := v.Record
	l.Size = size
	l.Width = max(l.Width, v.LineWidth, 1)
	n := len(px)
	brush := float64(max(v.LineWidth, 1))
	most := v.Spill
	if most.Empty() {
		most = image.Rectangle{Max: size}
	}
	// Room for every segment, so appending never copies what is recorded.
	l.Segments = slices.Grow(l.Segments, len(indices)/2*2*LinesVertex)
	vertex := func(dst []float32, x, y float64, c [3]float32) []float32 {
		return append(dst, float32(x), float32(y), clamp01(c[0]), clamp01(c[1]), clamp01(c[2]))
	}
	for i := 0; i+1 < len(indices); i += 2 {
		a, b := int(indices[i]), int(indices[i+1])
		if a >= n || b >= n {
			continue
		}
		dx, dy := px[b]-px[a], py[b]-py[a]
		c0, c1, kept := v.Cut.span(depth[a], depth[b])
		if !kept {
			continue
		}
		if c0 == 0 && c1 == 1 && within(px[a], py[a], brush, most) && within(px[b], py[b], brush, most) {
			l.Segments = vertex(l.Segments, px[a], py[a], cr[a])
			l.Segments = vertex(l.Segments, px[b], py[b], cr[b])
			continue
		}
		t0, t1, ok := clipSegment(px[a], py[a], dx, dy, float64(most.Min.X)-brush, float64(most.Min.Y)-brush, float64(most.Max.X)+brush, float64(most.Max.Y)+brush)
		if t0, t1 = max(t0, c0), min(t1, c1); !ok || t0 > t1 {
			continue
		}
		var from, to [3]float32
		for k := range 3 {
			from[k] = cr[a][k] + float32(t0)*(cr[b][k]-cr[a][k])
			to[k] = cr[a][k] + float32(t1)*(cr[b][k]-cr[a][k])
		}
		l.Segments = vertex(l.Segments, px[a]+dx*t0, py[a]+dy*t0, from)
		l.Segments = vertex(l.Segments, px[a]+dx*t1, py[a]+dy*t1, to)
	}
	if indices == nil {
		for i := max(v.Points[0], 0); i < min(v.Points[1], n); i++ {
			if !v.Cut.Keeps(depth[i]) || !within(px[i], py[i], brush, most) {
				continue
			}
			l.Points = vertex(l.Points, px[i], py[i], cr[i])
		}
	}
}

// Raster draws l into dst on the CPU, its frame scaled by k with its top
// left at at, one pixel across: a small copy, as for a monitor.
func (l *Lines) Raster(dst *image.RGBA, k float64, at image.Point) {
	b := dst.Bounds()
	set := func(x, y float64, c []float32) {
		ix, iy := int(x*k)+at.X, int(y*k)+at.Y
		if ix < b.Min.X || iy < b.Min.Y || ix >= b.Max.X || iy >= b.Max.Y {
			return
		}
		o := dst.PixOffset(ix, iy)
		dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = uint8(c[0]*255), uint8(c[1]*255), uint8(c[2]*255), 255
	}
	const n = LinesVertex
	for i := 0; i+2*n <= len(l.Segments); i += 2 * n {
		a, e := l.Segments[i:i+n], l.Segments[i+n:i+2*n]
		dx, dy := float64(e[0]-a[0]), float64(e[1]-a[1])
		// Comparisons, not math.Max or max: calls per segment under wasm.
		ax, ay := dx, dy
		if ax < 0 {
			ax = -ax
		}
		if ay < 0 {
			ay = -ay
		}
		longest := ax
		if ay > ax {
			longest = ay
		}
		steps := int(longest*k) + 1
		// A strip's segment starts where the last one ended: that pixel is set.
		from := 0
		if i > 0 && [n]float32(a) == [n]float32(l.Segments[i-n:i]) {
			from = 1
		}
		var c [3]float32
		for s := from; s <= steps; s++ {
			t := float32(s) / float32(steps)
			for j := range 3 {
				c[j] = a[2+j] + t*(e[2+j]-a[2+j])
			}
			set(float64(a[0])+dx*float64(t), float64(a[1])+dy*float64(t), c[:])
		}
	}
	for i := 0; i+n <= len(l.Points); i += n {
		p := l.Points[i : i+n]
		set(float64(p[0]), float64(p[1]), p[2:5])
	}
}

// within reports whether x, y is in r, widened by brush on every side; never for NaN.
func within(x, y, brush float64, r image.Rectangle) bool {
	return x >= float64(r.Min.X)-brush && y >= float64(r.Min.Y)-brush && x <= float64(r.Max.X)+brush && y <= float64(r.Max.Y)+brush
}
