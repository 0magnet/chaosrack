package attractor

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/equation"
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/sheet"
)

// Custom's fourth flavor, a drawn shape: x, y and z in terms of u and v. It is a
// curve while none of the three reads v, and else a net of lines. It holds still.

// customKey is the Custom model.
const customKey = "custom"

// CustomKindID is Custom's KIND selector, and CustomFlow and the rest its values.
const CustomKindID = "custom-kind-select"

// CustomKind is what the typed equations are read as.
type CustomKind int

// The kinds, in the order of the KIND selector.
const (
	CustomFlow CustomKind = iota
	CustomMap
	CustomSurface
	CustomShape
	customKinds
)

// CustomKindNames are the KIND selector's positions.
var CustomKindNames = []string{"flow", "iter", "surf", "shape"}

// CustomKindOf is the kind that a value of the KIND selector chooses.
func CustomKindOf(v string) CustomKind {
	k, err := strconv.Atoi(v)
	if err != nil || k < 0 || k >= len(CustomKindNames) {
		return CustomFlow
	}
	return CustomKind(k)
}

// CustomEquationLabel names line i of the editor as kind k reads it. A map's
// lines are not derivatives: x' = 1 − ax² + y is Henon, and dx/dt is not.
func CustomEquationLabel(k CustomKind, i int) string {
	v := "xyzw"[i : i+1]
	switch k {
	case CustomMap:
		return v + "'"
	case CustomSurface:
		return "F"
	case CustomShape:
		return v
	}
	return "d" + v + "/dt"
}

// ShapeRange is where u and v run, and how many lines a net has each way.
type ShapeRange struct {
	U, V  [2]float32
	Lines float32
}

const shapeTau = float32(2 * math.Pi)

// shapeRangeDefault is once round, both ways.
func shapeRangeDefault() ShapeRange {
	return ShapeRange{U: [2]float32{0, shapeTau}, V: [2]float32{0, shapeTau}, Lines: 24}
}

// ShapeKnob is one of the knobs of a shape's ranges. A hyphen is in no name an
// equation can have, so none is the knob of a constant.
type ShapeKnob struct {
	ID, Label, LinkKey  string
	Def, Min, Max, Step float32
	Net                 bool // for a net only, and not a curve
	value               func(r *ShapeRange) *float32
}

// ShapeKnobs are the knobs of a shape's ranges.
var ShapeKnobs = []ShapeKnob{
	{"custom-u-from", "u from", "cua", 0, -50, 50, 0.01, false, func(r *ShapeRange) *float32 { return &r.U[0] }},
	{"custom-u-to", "u to", "cub", shapeTau, -50, 50, 0.01, false, func(r *ShapeRange) *float32 { return &r.U[1] }},
	{"custom-v-from", "v from", "cva", 0, -50, 50, 0.01, true, func(r *ShapeRange) *float32 { return &r.V[0] }},
	{"custom-v-to", "v to", "cvb", shapeTau, -50, 50, 0.01, true, func(r *ShapeRange) *float32 { return &r.V[1] }},
	{"custom-net-lines", "lines", "cnl", 24, 2, shapeLinesMax, 1, true, func(r *ShapeRange) *float32 { return &r.Lines }},
}

// shapeLinesMax is the most lines a net has each way.
const shapeLinesMax = 80

// shapeCurveSteps and shapeNetSteps are how many straight pieces a curve and
// each line of a net are, and shapeNetDraft that while a knob moves.
const shapeCurveSteps, shapeNetSteps, shapeNetDraft = 4096, 240, 96

// Kind is what the equations are read as.
func (c *CustomSystem) Kind() CustomKind {
	switch {
	case c.shape:
		return CustomShape
	case c.surface:
		return CustomSurface
	case c.iterate:
		return CustomMap
	}
	return CustomFlow
}

// KindSet has the equations read as k. Compile reads them.
func (c *CustomSystem) KindSet(k CustomKind) {
	c.iterate, c.surface, c.shape = k == CustomMap, k == CustomSurface, k == CustomShape
}

// ShapeKnobsNow are the range knobs that do something to the shape as it is.
func (c *CustomSystem) ShapeKnobsNow() []ShapeKnob {
	if !c.shape {
		return nil
	}
	if c.shapeNet() {
		return ShapeKnobs
	}
	return slices.DeleteFunc(slices.Clone(ShapeKnobs), func(k ShapeKnob) bool { return k.Net })
}

// ShapeValue is where knob k stands, and ShapeValueSet turns it.
func (c *CustomSystem) ShapeValue(k ShapeKnob) float32 { return *k.value(&c.ranges) }

// ShapeValueSet turns range knob k to v.
func (c *CustomSystem) ShapeValueSet(k ShapeKnob, v float32) { *k.value(&c.ranges) = v }

// shapeNet reports whether the shape is a surface and not a curve.
func (c *CustomSystem) shapeNet() bool {
	return slices.ContainsFunc(c.expr[:3], func(e *equation.Expr) bool { return e != nil && e.ShapeUsesV() })
}

// ShapeKey is what the drawing is made from: it is kept until this changes.
func (c *CustomSystem) ShapeKey() string {
	var b strings.Builder
	for _, eq := range c.eq[:3] {
		b.WriteString(eq + "|")
	}
	number := func(v float32) { b.WriteString(strconv.FormatFloat(float64(v), 'g', -1, 32) + "|") }
	for _, k := range ShapeKnobs {
		number(*k.value(&c.ranges))
	}
	for _, p := range c.paramList {
		if v := c.paramVal[p]; v != nil {
			number(*v)
		}
	}
	return b.String()
}

// shapeAt is where the shape is at u and v, with the constants as they stand.
func (c *CustomSystem) shapeAt() func(u, v float64) [3]float64 {
	stack := make([]float64, len(c.stack))
	var constants [3][]float64
	for i, e := range c.expr[:3] {
		if e == nil {
			continue
		}
		for _, p := range e.Params {
			constants[i] = append(constants[i], float64(*c.paramVal[p]))
		}
	}
	return func(u, v float64) (p [3]float64) {
		for i, e := range c.expr[:3] {
			if e != nil {
				p[i] = e.EvalShape([2]float64{u, v}, constants[i], stack)
			}
		}
		return p
	}
}

// ShapeFigure is the shape as a figure.
func (c *CustomSystem) ShapeFigure() Figure { return linesFigure(c.ShapeLines(false)) }

// ShapeLines draws the shape, coarser as a draft. There is none while the
// equations do not compile.
func (c *CustomSystem) ShapeLines(draft bool) geom.Lines {
	if c.err != "" || c.expr[0] == nil {
		return geom.Lines{}
	}
	return shapeCut(c.shapeDrawn(draft))
}

func (c *CustomSystem) shapeDrawn(draft bool) (out geom.Lines) {
	at := c.shapeAt()
	u, v := shapeSpan(c.ranges.U), shapeSpan(c.ranges.V)
	if !c.shapeNet() {
		shapeLine(&out, shapeCurveSteps, func(s float64) [3]float64 { return at(u(s), 0) })
		return out
	}
	steps := shapeNetSteps
	if draft {
		steps = shapeNetDraft
	}
	n := min(max(int(math.Round(float64(c.ranges.Lines))), 2), shapeLinesMax)
	for i := range n + 1 {
		fixed := float64(i) / float64(n)
		shapeLine(&out, steps, func(s float64) [3]float64 { return at(u(fixed), v(s)) })
		shapeLine(&out, steps, func(s float64) [3]float64 { return at(u(s), v(fixed)) })
	}
	return out
}

// shapeSpan is the place in a range that a share of the way through it is.
func shapeSpan(r [2]float32) func(share float64) float64 {
	from, to := float64(r[0]), float64(r[1])
	return func(share float64) float64 { return from + (to-from)*share }
}

// shapeLine adds a line of steps pieces to out, broken where it is nowhere.
func shapeLine(out *geom.Lines, steps int, at func(share float64) [3]float64) {
	joined := false
	for i := range steps + 1 {
		p := at(float64(i) / float64(steps))
		if !shapeSomewhere(p) {
			joined = false
			continue
		}
		n := len(out.Vertices) / 3
		out.Vertices = append(out.Vertices, float32(p[0]), float32(p[1]), float32(p[2]))
		if joined {
			out.Indices = append(out.Indices, uint16(n-1), uint16(n)) //nolint:gosec // shapeLinesMax keeps it within
		}
		joined = true
	}
}

// shapeSomewhere reports whether p is a place that can be drawn.
func shapeSomewhere(p [3]float64) bool {
	const far = 1e6
	for _, x := range p {
		if !(math.Abs(x) <= far) { // NaN is not within either
			return false
		}
	}
	return true
}

// shapeCut ends the lines that a pole throws far out: at twice as far from the
// center as nearly all of the shape is. The view is fitted to what is drawn.
func shapeCut(l geom.Lines) geom.Lines {
	far := shapeFar(l)
	if len(far) == 0 {
		return l
	}
	sorted := slices.Sorted(slices.Values(far))
	most := 2 * sorted[len(sorted)*19/20]
	if sorted[len(sorted)-1] <= most {
		return l
	}
	var out geom.Lines
	place := make([]int, len(far))
	for i, r := range far {
		if place[i] = -1; r <= most {
			place[i] = len(out.Vertices) / 3
			out.Vertices = append(out.Vertices, l.Vertices[3*i:3*i+3]...)
		}
	}
	for i := 0; i+1 < len(l.Indices); i += 2 {
		if a, b := place[l.Indices[i]], place[l.Indices[i+1]]; a >= 0 && b >= 0 {
			out.Indices = append(out.Indices, uint16(a), uint16(b)) //nolint:gosec // there are fewer than in l
		}
	}
	return out
}

// shapeFar is how far from the center each point is.
func shapeFar(l geom.Lines) []float32 {
	var far []float32
	for v := l.Vertices; len(v) >= 3; v = v[3:] {
		x, y, z := float64(v[0]), float64(v[1]), float64(v[2])
		far = append(far, float32(math.Sqrt(x*x+y*y+z*z)))
	}
	return far
}

// ShapeReach is how far from the center the view is fitted to.
func ShapeReach(l geom.Lines) float32 {
	if far := shapeFar(l); len(far) > 0 {
		return slices.Max(far)
	}
	return 0
}

// ShapeSkinned reports whether the shape is a surface, for SKIN to paint.
func (c *CustomSystem) ShapeSkinned() bool { return c.shape && c.err == "" && c.shapeNet() }

// shapeSkinSteps is how fine a skin on the shape is, each way.
const shapeSkinSteps = 128

// ShapeSkin is the shape with a picture once across its u and up its v. Where a
// pole throws it far out it is cut, as its lines are.
func (c *CustomSystem) ShapeSkin() (out geom.Skin) {
	if !c.ShapeSkinned() {
		return out
	}
	at, u, v := c.shapeAt(), shapeSpan(c.ranges.U), shapeSpan(c.ranges.V)
	net := sheet.Sheet{
		At:    func(a, b float64) [3]float64 { return at(u(a), v(b)) },
		Along: shapeSkinSteps, Across: shapeSkinSteps,
		Trim: float64(ShapeReach(c.ShapeLines(true))),
	}
	mesh := net.Mesh()
	points := make([][3]float64, len(mesh))
	for i, m := range mesh {
		if points[i] = net.At(m[0], m[1]); !shapeSomewhere(points[i]) {
			points[i] = [3]float64{math.NaN(), 0, 0}
		}
	}
	// A little over, for what is flat against the rim not to be cut in shreds.
	net.Trim *= 1.0001
	net.Skin(&out, points, func(a, b float64) (float64, float64) { return a, b })
	out.Triangles = skinSomewhere(out)
	return out
}

// skinSomewhere are the triangles of s with every corner at a place.
func skinSomewhere(s geom.Skin) []uint16 {
	kept := s.Triangles[:0]
	for t := s.Triangles; len(t) >= 3; t = t[3:] {
		if !slices.ContainsFunc(t[:3], func(n uint16) bool { return s.Vertices[5*int(n)] != s.Vertices[5*int(n)] }) {
			kept = append(kept, t[:3]...)
		}
	}
	return kept
}

// isCustomLinkKey is whether a link key is the Custom model's own: its
// flavor, its surface's extent, its dt, its integrator and its parameters
// (the equations themselves are eq, applied last, after the flavor that says
// what they mean).
func isCustomLinkKey(key string) bool {
	switch key {
	case "cit", "csf", "csh", "cex", "cdt", "crk":
		return true
	}
	return strings.HasPrefix(key, "cp.") || slices.ContainsFunc(ShapeKnobs, func(k ShapeKnob) bool { return k.LinkKey == key })
}
