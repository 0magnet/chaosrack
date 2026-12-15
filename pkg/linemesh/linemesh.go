// Package linemesh turns what model persistence kept (linedraw.Persistence
// Kept) into a 3D file to print or open elsewhere.
//
// When every kept line was swept by a turn about one fixed axis, a full
// turn round it, the shape the lines trace is a surface of revolution: the
// figure's profile against that axis, revolved. That is built as a closed
// mesh, every edge shared by two triangles (Revolve). Anything else (an
// attractor, a sweep about more than one axis, less than a turn) is the
// line cloud itself, each line thickened into a small prism so it can be
// printed (Tubes), or written as lines (LinesOBJWrite).
//
// Positions are in the model's own units, the kept frame's, unless
// Options.FitMM scales the export so its longest side is that many
// millimeters, the unit a slicer reads an STL in.
package linemesh

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/meshstl"
)

// V3 is a point or a vector.
type V3 = meshstl.V3

// Mesh is an indexed triangle mesh, each face's corners counterclockwise
// seen from outside.
type Mesh struct {
	Vertices []V3
	Faces    [][3]int32
}

// faceAdd adds the triangle a, b, c, skipping one with a repeated corner.
func (m *Mesh) faceAdd(a, b, c int32) {
	if a == b || b == c || a == c {
		return
	}
	m.Faces = append(m.Faces, [3]int32{a, b, c})
}

// vertexAdd adds v and gives its index.
func (m *Mesh) vertexAdd(v V3) int32 {
	m.Vertices = append(m.Vertices, v)
	return int32(len(m.Vertices) - 1) //nolint:gosec // an export's vertices fit an int32
}

// STL is m as meshstl's triangle list, for meshstl.WriteBinarySTL.
func (m *Mesh) STL() meshstl.Mesh {
	out := meshstl.Mesh{Tris: make([]meshstl.Tri, 0, len(m.Faces))}
	for _, f := range m.Faces {
		out.Tris = append(out.Tris, meshstl.Tri{A: m.Vertices[f[0]], B: m.Vertices[f[1]], C: m.Vertices[f[2]]})
	}
	return out
}

// EdgesOpen is how many edges are not shared by exactly two faces: 0 for a
// closed mesh. Edges are told apart by their vertices' indices.
func (m *Mesh) EdgesOpen() int {
	count := map[[2]int32]int{}
	for _, f := range m.Faces {
		for k := range 3 {
			a, b := f[k], f[(k+1)%3]
			if a > b {
				a, b = b, a
			}
			count[[2]int32{a, b}]++
		}
	}
	open := 0
	for _, n := range count {
		if n != 2 {
			open++
		}
	}
	return open
}

// Volume is the signed volume m encloses: positive when its faces face out.
func (m *Mesh) Volume() float64 {
	var v float64
	for _, f := range m.Faces {
		a, b, c := m.Vertices[f[0]], m.Vertices[f[1]], m.Vertices[f[2]]
		v += a.Dot(b.Cross(c)) / 6
	}
	return v
}

// flip turns every face over.
func (m *Mesh) flip() {
	for i := range m.Faces {
		m.Faces[i][1], m.Faces[i][2] = m.Faces[i][2], m.Faces[i][1]
	}
}

func (m *Mesh) scale(s float64) {
	for i := range m.Vertices {
		m.Vertices[i] = m.Vertices[i].Mul(s)
	}
}

// bounds are the smallest and largest of each coordinate of vs.
func bounds(vs []V3) (lo, hi V3) {
	if len(vs) == 0 {
		return
	}
	lo, hi = vs[0], vs[0]
	for _, v := range vs[1:] {
		for k := range 3 {
			lo[k] = math.Min(lo[k], v[k])
			hi[k] = math.Max(hi[k], v[k])
		}
	}
	return lo, hi
}

// OBJWrite writes m as a Wavefront OBJ, comment on its first line.
func (m *Mesh) OBJWrite(w io.Writer, comment string) error {
	b := objHead(nil, comment)
	for _, v := range m.Vertices {
		b = objVertex(b, v)
	}
	for _, f := range m.Faces {
		b = fmt.Appendf(b, "f %d %d %d\n", f[0]+1, f[1]+1, f[2]+1)
	}
	_, err := w.Write(b)
	return err
}

// LinesOBJWrite writes lines as a Wavefront OBJ of line elements, comment
// on its first line: the line cloud as it was kept, nothing thickened.
func LinesOBJWrite(w io.Writer, lines [][2]V3, comment string) error {
	b := objHead(nil, comment)
	for _, l := range lines {
		b = objVertex(objVertex(b, l[0]), l[1])
	}
	for i := range lines {
		b = fmt.Appendf(b, "l %d %d\n", 2*i+1, 2*i+2)
	}
	_, err := w.Write(b)
	return err
}

func objHead(b []byte, comment string) []byte {
	return fmt.Appendf(b, "# %s\no chaosrack\n", comment)
}

func objVertex(b []byte, v V3) []byte {
	b = append(b, 'v')
	for k := range 3 {
		b = append(b, ' ')
		b = strconv.AppendFloat(b, float64(float32(v[k])), 'g', -1, 32)
	}
	return append(b, '\n')
}

// Options are how an export is built.
type Options struct {
	// Sides is how many steps a revolution makes round its axis.
	Sides int
	// Levels is how many heights along the axis the profile is measured
	// at, besides the figure's own vertices' heights.
	Levels int
	// TubeSides is how many sides a thickened line's prism has.
	TubeSides int
	// TubeMax is the most lines thickened. Past it, lines are taken evenly
	// from all of them.
	TubeMax int
	// TubeRadius is a prism's radius in the model's units; 0 is
	// TubeRadiusShare of the figure's diagonal.
	TubeRadius float64
	// FitMM, when above 0, scales the export so its longest side is that
	// many millimeters. 0 leaves it in the model's units.
	FitMM float64
}

// TubeRadiusShare is a prism's radius, 0 Options.TubeRadius, as a share of
// the figure's diagonal: thick enough to print at 100 mm across.
const TubeRadiusShare = 0.004

// FitMMDefault is the size an export is fitted to for printing.
const FitMMDefault = 100

// OptionsDefault are 128 sides round a revolution, 256 levels, hexagonal
// prisms of TubeRadiusShare, at most 10000 of them, in the model's units.
func OptionsDefault() Options {
	return Options{Sides: 128, Levels: 256, TubeSides: 6, TubeMax: 10000}
}

// Export is a mesh built from kept lines.
type Export struct {
	// Method is "revolution", "tubes" or "points".
	Method string
	Mesh   Mesh
	// Lines are the kept lines, posed as they were kept and scaled as the
	// mesh is.
	Lines [][2]V3
	// Axis is a revolution's axis, through the origin.
	Axis V3
	// Scale is the export's units per model unit: 1, or what FitMM made it.
	Scale float64
	// Note says in a line what was built.
	Note string
}

// ErrNothingKept is Build's error when there are no lines to export.
var ErrNothingKept = errors.New("nothing is kept: turn PERSIST's M on and let the model trace")

// Build makes the export of what persistence kept: a revolution when the
// pushes were swept a full turn about one axis, otherwise the lines as
// prisms, or the points as small octahedra.
func Build(mode linedraw.Mode, pushes []linedraw.KeptPush, o Options) (Export, error) {
	d := OptionsDefault()
	if o.Sides < 3 {
		o.Sides = d.Sides
	}
	if o.Levels < 2 {
		o.Levels = d.Levels
	}
	if o.TubeSides < 3 {
		o.TubeSides = d.TubeSides
	}
	if o.TubeMax <= 0 {
		o.TubeMax = d.TubeMax
	}
	var ex Export
	per := 2
	if mode == linedraw.Points {
		per = 1
	}
	var pts []V3
	for _, p := range pushes {
		for i := 0; i+3*per <= len(p.Positions); i += 3 * per {
			for k := range per {
				q := p.Positions[i+3*k : i+3*k+3]
				pts = append(pts, V3{float64(q[0]), float64(q[1]), float64(q[2])})
			}
		}
	}
	if len(pts) < per || (per == 2 && len(pts) < 2) {
		return ex, ErrNothingKept
	}
	if per == 2 {
		ex.Lines = make([][2]V3, 0, len(pts)/2)
		for i := 0; i+1 < len(pts); i += 2 {
			ex.Lines = append(ex.Lines, [2]V3{pts[i], pts[i+1]})
		}
	}
	lo, hi := bounds(pts)
	diag := hi.Sub(lo).Len()
	if diag == 0 {
		return ex, errors.New("everything kept is one point")
	}
	if axis, ok := revolutionAxis(pushes); ok && per == 2 {
		ex.Method, ex.Axis = "revolution", axis
		ex.Mesh = Revolve(unswept(pushes), axis, o.Sides, o.Levels)
		ex.Note = fmt.Sprintf("revolution about %.3f %.3f %.3f, %d sides", axis[0], axis[1], axis[2], o.Sides)
	} else {
		r := o.TubeRadius
		if r <= 0 {
			r = TubeRadiusShare * diag
		}
		if per == 2 {
			lines := strided(ex.Lines, o.TubeMax)
			ex.Method, ex.Mesh = "tubes", Tubes(lines, r, o.TubeSides)
			ex.Note = fmt.Sprintf("%d of %d lines as %d-sided prisms of radius %.4g", len(lines), len(ex.Lines), o.TubeSides, r)
		} else {
			ps := strided(pts, o.TubeMax)
			ex.Method, ex.Mesh = "points", Octahedra(ps, r)
			ex.Note = fmt.Sprintf("%d of %d points as octahedra of radius %.4g", len(ps), len(pts), r)
		}
	}
	ex.Scale = 1
	if o.FitMM > 0 {
		lo, hi := bounds(ex.Mesh.Vertices)
		s := hi.Sub(lo)
		if big := math.Max(s[0], math.Max(s[1], s[2])); big > 0 {
			ex.Scale = o.FitMM / big
		}
	}
	if ex.Scale != 1 {
		ex.Mesh.scale(ex.Scale)
		for i := range ex.Lines {
			ex.Lines[i] = [2]V3{ex.Lines[i][0].Mul(ex.Scale), ex.Lines[i][1].Mul(ex.Scale)}
		}
		ex.Note += fmt.Sprintf(", fitted to %g mm", o.FitMM)
	} else {
		ex.Note += ", in the model's units"
	}
	ex.Note += fmt.Sprintf(": %d triangles", len(ex.Mesh.Faces))
	return ex, nil
}

// strided is at most most of s, taken evenly.
func strided[T any](s []T, most int) []T {
	if len(s) <= most {
		return s
	}
	out := make([]T, 0, most)
	for i := range most {
		out = append(out, s[i*len(s)/most])
	}
	return out
}

// mat3 is a matrix's turn, row r column c at [r][c].
type mat3 [3][3]float64

func mat3Of(m [16]float32) mat3 {
	var out mat3
	for r := range 3 {
		for c := range 3 {
			out[r][c] = float64(m[4*c+r])
		}
	}
	return out
}

// timesTransposed is a·bᵀ, the turn from b's pose to a's for turns.
func (a mat3) timesTransposed(b mat3) mat3 {
	var out mat3
	for r := range 3 {
		for c := range 3 {
			for k := range 3 {
				out[r][c] += a[r][k] * b[c][k]
			}
		}
	}
	return out
}

// applyTransposed is mᵀ·v, the turn m undone.
func (a mat3) applyTransposed(v V3) V3 {
	return V3{
		a[0][0]*v[0] + a[1][0]*v[1] + a[2][0]*v[2],
		a[0][1]*v[0] + a[1][1]*v[1] + a[2][1]*v[2],
		a[0][2]*v[0] + a[1][2]*v[1] + a[2][2]*v[2],
	}
}

// axisAngle is the turn m as a unit axis and an angle from 0 to π.
func (a mat3) axisAngle() (V3, float64) {
	w := V3{a[2][1] - a[1][2], a[0][2] - a[2][0], a[1][0] - a[0][1]}
	s := w.Len() / 2
	c := (a[0][0] + a[1][1] + a[2][2] - 1) / 2
	ang := math.Atan2(s, c)
	if s > 1e-6 {
		return w.Norm(), ang
	}
	if c > 0 {
		return V3{}, 0
	}
	// Half a turn: the axis is the longest column of a + I.
	var best V3
	for col := range 3 {
		v := V3{a[0][col], a[1][col], a[2][col]}
		v[col]++
		if v.Len() > best.Len() {
			best = v
		}
	}
	return best.Norm(), math.Pi
}

// revolutionBins is how finely a sweep's angles must cover a turn: every
// 10° has a push.
const revolutionBins = 36

// revolutionAxis is the axis every push was turned about from the first,
// when there is one and the turns cover a whole turn round it.
func revolutionAxis(pushes []linedraw.KeptPush) (V3, bool) {
	if len(pushes) < revolutionBins {
		return V3{}, false
	}
	first := mat3Of(pushes[0].Sweep)
	var axis V3
	var covered [revolutionBins]bool
	covered[0] = true
	for _, p := range pushes[1:] {
		a, ang := mat3Of(p.Sweep).timesTransposed(first).axisAngle()
		if ang < 1e-4 {
			covered[0] = true
			continue
		}
		if axis == (V3{}) {
			axis = a
		}
		dot := a.Dot(axis)
		if math.Abs(dot) < 0.9995 {
			return V3{}, false
		}
		if dot < 0 {
			ang = 2*math.Pi - ang
		}
		covered[int(ang/(2*math.Pi)*revolutionBins)%revolutionBins] = true
	}
	if axis == (V3{}) {
		return V3{}, false
	}
	for _, c := range covered {
		if !c {
			return V3{}, false
		}
	}
	return axis, true
}

// unswept is every push's lines turned back to the first push's pose: the
// figure, one pose of it, from all the pushes that each hold part of it.
func unswept(pushes []linedraw.KeptPush) [][2]V3 {
	first := mat3Of(pushes[0].Sweep)
	var out [][2]V3
	for _, p := range pushes {
		turn := mat3Of(p.Sweep).timesTransposed(first)
		v := p.Positions
		for i := 0; i+6 <= len(v); i += 6 {
			a := V3{float64(v[i]), float64(v[i+1]), float64(v[i+2])}
			b := V3{float64(v[i+3]), float64(v[i+4]), float64(v[i+5])}
			out = append(out, [2]V3{turn.applyTransposed(a), turn.applyTransposed(b)})
		}
	}
	return out
}

// basis is two unit vectors square to a and each other, u × v = a.
func basis(a V3) (V3, V3) {
	ref := V3{1, 0, 0}
	if math.Abs(a[0]) > 0.6 {
		ref = V3{0, 1, 0}
	}
	u := ref.Sub(a.Mul(ref.Dot(a))).Norm()
	return u, a.Cross(u)
}

// profilePoint is a point of the profile: its distance from the axis and
// its height along it.
type profilePoint struct{ r, h float64 }

// Revolve is the solid lines sweep turning about axis through the origin:
// at each height, everything from the axis out to the farthest line, or,
// where the lines leave a hole round the axis (a torus), from the nearest
// to the farthest; revolved in sides steps. The profile is measured at
// levels heights and at every line end's own. The mesh is closed.
func Revolve(lines [][2]V3, axis V3, sides, levels int) Mesh {
	a := axis.Norm()
	u, v := basis(a)
	type end struct{ h, x, y float64 }
	segs := make([][2]end, 0, len(lines))
	var hs []float64
	hmin, hmax := math.Inf(1), math.Inf(-1)
	rmax := 0.0
	for _, l := range lines {
		var s [2]end
		for k := range 2 {
			p := l[k]
			s[k] = end{p.Dot(a), p.Dot(u), p.Dot(v)}
			hmin, hmax = math.Min(hmin, s[k].h), math.Max(hmax, s[k].h)
			rmax = math.Max(rmax, math.Hypot(s[k].x, s[k].y))
			hs = append(hs, s[k].h)
		}
		segs = append(segs, s)
	}
	if len(segs) == 0 || hmax <= hmin {
		return Mesh{}
	}
	// Kept positions are float32: nearer than a few of its steps is the same
	// place, so an apex on the axis stays one vertex and not a hair-thin ring.
	tiny := 1e-6 * math.Max(rmax, hmax-hmin)
	for i := range levels + 1 {
		hs = append(hs, hmin+(hmax-hmin)*float64(i)/float64(levels))
	}
	sort.Float64s(hs)
	if len(hs) > 4*(levels+1) {
		// Too many line ends to measure at each: the even levels only.
		hs = hs[:0]
		for i := range levels + 1 {
			hs = append(hs, hmin+(hmax-hmin)*float64(i)/float64(levels))
		}
	}
	var outer, inner []profilePoint
	annulus := 0
	measured := 0
	last := math.Inf(-1)
	var xs, ys []float64
	for _, h := range hs {
		if h-last <= tiny {
			continue
		}
		last = h
		xs, ys = xs[:0], ys[:0]
		for _, s := range segs {
			ha, hb := s[0].h, s[1].h
			switch {
			case math.Abs(ha-hb) <= tiny:
				if math.Abs(ha-h) <= tiny {
					xs = append(xs, s[0].x, s[1].x)
					ys = append(ys, s[0].y, s[1].y)
					// The nearest the line comes to the axis.
					dx, dy := s[1].x-s[0].x, s[1].y-s[0].y
					if d := dx*dx + dy*dy; d > 0 {
						t := math.Min(math.Max(-(s[0].x*dx+s[0].y*dy)/d, 0), 1)
						xs = append(xs, s[0].x+t*dx)
						ys = append(ys, s[0].y+t*dy)
					}
				}
			case (ha-h)*(hb-h) <= 0:
				t := (h - ha) / (hb - ha)
				xs = append(xs, s[0].x+t*(s[1].x-s[0].x))
				ys = append(ys, s[0].y+t*(s[1].y-s[0].y))
			}
		}
		if len(xs) == 0 {
			continue
		}
		rin, rout, hole := crossSection(xs, ys)
		measured++
		if hole {
			annulus++
		}
		outer = append(outer, profilePoint{rout, h})
		inner = append(inner, profilePoint{rin, h})
	}
	if len(outer) < 2 {
		return Mesh{}
	}
	// The profile, a closed polygon in the half plane r ≥ 0: up the outside,
	// then down the inside, or down the axis where there is no hole.
	poly := append([]profilePoint(nil), outer...)
	if 2*annulus > measured {
		for i := len(inner) - 1; i >= 0; i-- {
			poly = append(poly, inner[i])
		}
	} else {
		poly = append(poly, profilePoint{0, outer[len(outer)-1].h}, profilePoint{0, outer[0].h})
	}
	return lathe(poly, a, u, v, sides, tiny)
}

// crossSection is the nearest and farthest a level's points (x, y in the
// plane square to the axis) are from the axis, and whether they leave a
// hole round it: the axis outside them all, or most directions out from
// it meeting the figure twice, near and far, as a torus's meridians do.
func crossSection(xs, ys []float64) (rin, rout float64, hole bool) {
	const bins = 72
	var lo, hi [bins]float64
	var seen [bins]bool
	angles := make([]float64, 0, len(xs))
	rin = math.Inf(1)
	for i := range xs {
		r := math.Hypot(xs[i], ys[i])
		rin, rout = math.Min(rin, r), math.Max(rout, r)
		ang := math.Atan2(ys[i], xs[i])
		angles = append(angles, ang)
		b := int((ang + math.Pi) / (2 * math.Pi) * bins)
		b = min(max(b, 0), bins-1)
		if !seen[b] {
			seen[b], lo[b], hi[b] = true, r, r
			continue
		}
		lo[b], hi[b] = math.Min(lo[b], r), math.Max(hi[b], r)
	}
	sort.Float64s(angles)
	gap := angles[0] + 2*math.Pi - angles[len(angles)-1]
	for i := 1; i < len(angles); i++ {
		gap = math.Max(gap, angles[i]-angles[i-1])
	}
	if gap >= math.Pi {
		return rin, rout, true
	}
	occupied, double := 0, 0
	for b := range bins {
		if !seen[b] {
			continue
		}
		occupied++
		if hi[b] > 1.25*lo[b]+1e-9*rout {
			double++
		}
	}
	return rin, rout, 2*double > occupied
}

// lathe revolves the closed polygon poly (r, h) about axis a, u and v
// square to it, in sides steps. Points on the axis are one vertex, and
// lines along the axis make nothing, so the mesh is closed.
func lathe(poly []profilePoint, a, u, v V3, sides int, tiny float64) Mesh {
	// Repeated points make zero-length edges.
	clean := poly[:0:0]
	for _, p := range poly {
		if p.r <= tiny {
			p.r = 0
		}
		if n := len(clean); n > 0 && math.Abs(clean[n-1].r-p.r) <= tiny && math.Abs(clean[n-1].h-p.h) <= tiny {
			continue
		}
		clean = append(clean, p)
	}
	for len(clean) > 1 {
		f, l := clean[0], clean[len(clean)-1]
		if math.Abs(f.r-l.r) > tiny || math.Abs(f.h-l.h) > tiny {
			break
		}
		clean = clean[:len(clean)-1]
	}
	var m Mesh
	if len(clean) < 3 {
		return m
	}
	cos, sin := make([]float64, sides), make([]float64, sides)
	for j := range sides {
		cos[j], sin[j] = math.Cos(2*math.Pi*float64(j)/float64(sides)), math.Sin(2*math.Pi*float64(j)/float64(sides))
	}
	// Each profile point's ring of vertices, or its one on the axis.
	ring := make([][]int32, len(clean))
	for i, p := range clean {
		c := a.Mul(p.h)
		if p.r == 0 {
			ring[i] = []int32{m.vertexAdd(c)}
			continue
		}
		ring[i] = make([]int32, sides)
		for j := range sides {
			ring[i][j] = m.vertexAdd(c.Add(u.Mul(p.r * cos[j])).Add(v.Mul(p.r * sin[j])))
		}
	}
	at := func(i, j int) int32 {
		r := ring[i]
		if len(r) == 1 {
			return r[0]
		}
		return r[j%sides]
	}
	for i := range clean {
		k := (i + 1) % len(clean)
		if len(ring[i]) == 1 && len(ring[k]) == 1 {
			continue
		}
		for j := range sides {
			m.faceAdd(at(i, j), at(k, j), at(k, j+1))
			m.faceAdd(at(i, j), at(k, j+1), at(i, j+1))
		}
	}
	if m.Volume() < 0 {
		m.flip()
	}
	return m
}

// Tubes is each line as a closed prism of sides sides and radius r, all in
// one mesh. Overlapping prisms are left overlapping: a slicer joins them.
func Tubes(lines [][2]V3, r float64, sides int) Mesh {
	var m Mesh
	m.Vertices = make([]V3, 0, len(lines)*2*sides)
	m.Faces = make([][3]int32, 0, len(lines)*4*sides)
	for _, l := range lines {
		d := l[1].Sub(l[0])
		length := d.Len()
		if length <= 1e-12 {
			continue
		}
		d = d.Mul(1 / length)
		ref := V3{1, 0, 0}
		if math.Abs(d[0]) > 0.6 {
			ref = V3{0, 1, 0}
		}
		n1 := ref.Sub(d.Mul(ref.Dot(d))).Norm()
		n2 := d.Cross(n1)
		base := int32(len(m.Vertices)) //nolint:gosec // an export's vertices fit an int32
		for _, c := range []V3{l[0], l[1]} {
			for j := range sides {
				t := 2 * math.Pi * float64(j) / float64(sides)
				m.vertexAdd(c.Add(n1.Mul(r * math.Cos(t))).Add(n2.Mul(r * math.Sin(t))))
			}
		}
		s := int32(sides) //nolint:gosec // a prism's sides
		for j := range s {
			k := (j + 1) % s
			a0, a1, b0, b1 := base+j, base+k, base+s+j, base+s+k
			m.faceAdd(a0, a1, b1)
			m.faceAdd(a0, b1, b0)
		}
		for j := int32(1); j+1 < s; j++ {
			m.faceAdd(base, base+j+1, base+j)
			m.faceAdd(base+s, base+s+j, base+s+j+1)
		}
	}
	return m
}

// Octahedra is each point as a closed octahedron of radius r.
func Octahedra(pts []V3, r float64) Mesh {
	var m Mesh
	dirs := []V3{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	faces := [][3]int32{{0, 2, 4}, {2, 1, 4}, {1, 3, 4}, {3, 0, 4}, {2, 0, 5}, {1, 2, 5}, {3, 1, 5}, {0, 3, 5}}
	for _, p := range pts {
		base := int32(len(m.Vertices)) //nolint:gosec // an export's vertices fit an int32
		for _, d := range dirs {
			m.vertexAdd(p.Add(d.Mul(r)))
		}
		for _, f := range faces {
			m.faceAdd(base+f[0], base+f[1], base+f[2])
		}
	}
	return m
}

// STLWrite writes m as a binary STL, header in its header.
func (m *Mesh) STLWrite(w io.Writer, header string) error {
	return meshstl.WriteBinarySTL(w, m.STL(), header)
}

// OBJWrite writes the export as a Wavefront OBJ of two objects: "mesh",
// the faces, and "lines", the kept lines as line elements.
func (ex *Export) OBJWrite(w io.Writer) error {
	b := fmt.Appendf(nil, "# chaosrack model persistence: %s\no mesh\n", ex.Note)
	for _, v := range ex.Mesh.Vertices {
		b = objVertex(b, v)
	}
	for _, f := range ex.Mesh.Faces {
		b = fmt.Appendf(b, "f %d %d %d\n", f[0]+1, f[1]+1, f[2]+1)
	}
	if len(ex.Lines) > 0 {
		b = append(b, "o lines\n"...)
		base := len(ex.Mesh.Vertices)
		for _, l := range ex.Lines {
			b = objVertex(objVertex(b, l[0]), l[1])
		}
		for i := range ex.Lines {
			b = fmt.Appendf(b, "l %d %d\n", base+2*i+1, base+2*i+2)
		}
	}
	_, err := w.Write(b)
	return err
}

// Files are the export's two files: an STL of the mesh fitted to fitMM
// millimeters for printing (none when fitMM is 0, the model's units), and
// an OBJ of the mesh and the lines in the model's units. It rebuilds
// nothing: the STL is ex's mesh scaled.
func (ex *Export) Files(fitMM float64) (stl, obj []byte, err error) {
	var b bytes.Buffer
	if err := ex.OBJWrite(&b); err != nil {
		return nil, nil, err
	}
	obj = append([]byte(nil), b.Bytes()...)
	m := ex.Mesh
	s := 1.0
	if fitMM > 0 {
		lo, hi := bounds(m.Vertices)
		d := hi.Sub(lo)
		if big := math.Max(d[0], math.Max(d[1], d[2])); big > 0 {
			s = fitMM / big
		}
	}
	scaled := Mesh{Vertices: make([]V3, len(m.Vertices)), Faces: m.Faces}
	for i, v := range m.Vertices {
		scaled.Vertices[i] = v.Mul(s)
	}
	b.Reset()
	if err := scaled.STLWrite(&b, ex.Method); err != nil {
		return nil, nil, err
	}
	return b.Bytes(), obj, nil
}
