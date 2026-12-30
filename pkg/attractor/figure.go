package attractor

import (
	"image"
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/conway"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The models that can be drawn with no browser, beyond the flows.
//
// headless.go draws a flow's trajectory. The catalog has more than flows that
// need nothing a browser provides: a map's iterates are arithmetic, the
// polyhedra and the sphere, torus, globe and magnetosphere are line lists from
// pkg/geom and pkg/conway, and the Lissajous figure is three sines. Each is
// built here from the same code the page's generator uses, so `chaosrack
// render` draws what the page draws.

// FigureKind is how a figure's points are joined.
type FigureKind int

const (
	// FigurePath joins the points in order: a trajectory or a curve.
	FigurePath FigureKind = iota
	// FigurePoints leaves them unjoined: a map's iterates, which are
	// far apart on the attractor and would draw a hairball if joined.
	FigurePoints
	// FigureLines joins the pairs listed in Edges: a wireframe.
	FigureLines
)

// Figure is a model's geometry, ready to draw.
type Figure struct {
	Kind   FigureKind
	Points [][3]float64
	Edges  []uint16 // endpoint pairs into Points, for FigureLines
	// Ages is each point's place along the trail, 0..1, which a gradient
	// sourced from the trail colors by; none, and it is the point's order.
	Ages []float32
	// Colors is each point's own color, for a picture whose colors are its
	// own: none, and the gradient colors it.
	Colors [][3]float32
	// Lights is how bright a beam is at each point, 1 as a trace is: none, and
	// it is alike all along. A piece between two of 0 is not drawn.
	Lights []float32
	// Surface is triangles drawn under the lines, or nil: Points then has
	// what frames them at least.
	Surface *rasterview.Surface
	// Outline is what a sound's figure takes up at its largest (Outlined), or
	// nil: a view is then framed by Points.
	Outline [][3]float64
	// Noted has Ages be notes, C at 0 round to C at 1, as SRC's note colors by.
	Noted bool
	// Placed has Ages be places on the color ramp, whatever SRC is on.
	Placed bool
	// DotSize is how many times as wide its points are as another's, 0 for as wide.
	DotSize int
}

// StaticFigure builds a model that is not a flow. points is the point budget
// for a map or a curve; wireframes have a fixed size and ignore it. It reports
// false for flows (see dynamics.Trajectory) and for models that need a
// browser.
func StaticFigure(key string, points int) (Figure, bool) {
	if pts := dynamics.MapPoints(key, points); pts != nil {
		return Figure{Kind: FigurePoints, Points: pts}, true
	}
	if m := ModelOf(key); m.Lines != nil {
		// At its defaults, or as --set has it.
		return ShapeFigure(key, m.figureKnob, 0)
	}
	switch key {
	case "polyhedron":
		// At its defaults, {3,3}: the tetrahedron. See conway_js.go.
		return polyFigure(conway.Regular(3, 3)), true
	case "nestedcube":
		return linesFigure(geom.Lines{Vertices: verticesCube, Indices: indicesCube}), true
	case "torus":
		v, i := geom.Torus(1.5, 0.5, 30, 30, 0)
		return linesFigure(geom.Lines{Vertices: v, Indices: i}), true
	case "globe":
		return linesFigure(geom.Globe(18, 36, 60)), true
	case "magnetosphere":
		return linesFigure(geom.Magnetosphere()), true
	case "lissajou":
		return Figure{Kind: FigurePath, Points: lissajous(points)}, true
	case "graphicartist":
		g := NewGraphicArtist()
		// The rack's generators at their defaults, for a source set to one: a
		// still has no rack signal or sends to draw, and reads them as flat.
		g.FeedsSet(GraphicArtistFeeds{Gen: audiosrc.NewFuncGen().Voice})
		for _, id := range GraphicArtistKnobs {
			if v, ok := figureSets[id]; ok {
				g.Set(id, v)
			}
		}
		f := Figure{Kind: FigurePath, Points: make([][3]float64, max(points, 2))}
		g.Trace(len(f.Points), func(i int, x, y, z float64) { f.Points[i] = [3]float64{x, y, z} })
		return f, true
	case "sprottmorph":
		// Parked on one system, D by default: a still is one wiring.
		sp := NewSprottMorph(func() float64 { return 0.5 })
		sp.Set("smorph-rate", 0)
		if v, ok := figureSets["smorph-sys"]; ok {
			sp.Set("smorph-sys", v)
		}
		n := max(points, 2)
		sp.Enter(n)
		f := Figure{Kind: FigurePath, Points: make([][3]float64, n)}
		sp.Trail(n, func(k int, x, y, z float64) { f.Points[k] = [3]float64{x, y, z} })
		return f, true
	case "turtle":
		return turtleFigure(points), true
	}
	return Figure{}, false
}

// Drawable reports whether a model can be drawn with no browser.
func Drawable(key string) bool {
	if dynamics.HasFlow(key) {
		return true
	}
	_, ok := StaticFigure(key, 2)
	return ok
}

func polyFigure(p conway.Solid) Figure {
	f := Figure{Kind: FigureLines}
	for _, v := range p.Verts {
		f.Points = append(f.Points, [3]float64{v.X, v.Y, v.Z})
	}
	for _, e := range p.Edges() {
		f.Edges = append(f.Edges, uint16(e[0]), uint16(e[1])) //nolint:gosec // a polyhedron has far fewer than 65536 vertices
	}
	return f
}

func linesFigure(l geom.Lines) Figure {
	f := Figure{Kind: FigureLines, Edges: l.Indices}
	for i := 0; i+2 < len(l.Vertices); i += 3 {
		f.Points = append(f.Points, [3]float64{
			float64(l.Vertices[i]), float64(l.Vertices[i+1]), float64(l.Vertices[i+2]),
		})
	}
	return f
}

// lissajous is the page's figure at its default 3:2:5 ratios and zero phase:
// one full period, which is a closed curve.
func lissajous(n int) [][3]float64 { return lissajousOf(3, 2, 5, n) }

// lissajousOf is the figure at ratios a:b:c and zero phase, over one period
// of the base: closed, as the knobs' whole ratios make it.
func lissajousOf(a, b, c float64, n int) [][3]float64 {
	if n < 2 {
		n = 2
	}
	out := make([][3]float64, n)
	for i := range out {
		t := 2 * math.Pi * float64(i) / float64(n-1)
		out[i] = [3]float64{math.Sin(a * t), math.Sin(b * t), math.Sin(c * t)}
	}
	return out
}

func figureLissajous(knob func(id string) float64, _ float64) (Figure, bool) {
	a, b, c := knob("lissajou-a"), knob("lissajou-b"), knob("lissajou-c")
	if a <= 0 || b <= 0 || c <= 0 {
		return Figure{}, false
	}
	return Figure{Kind: FigurePath, Points: lissajousOf(a, b, c, 20000)}, true
}

// DrawFigure renders a figure into a new image. For FigurePoints and
// FigurePath only points lo..hi are drawn, so an animation
// can reveal a figure while the frame stays fitted to all of it.
func DrawFigure(f Figure, lo, hi int, o DrawOptions) *image.RGBA {
	if f.Kind == FigurePath && len(f.Ages) != len(f.Points) && len(f.Colors) != len(f.Points) {
		return DrawSpan(f.Points, lo, hi, o)
	}
	o = o.withDefaults()
	img := frameImage(o)
	v, view := o.place(f.Points)
	if s := f.Surface; s != nil && o.View.Record == nil {
		verts, pic := skinShifted(f, o, s.Verts), surfacePicture(s, o.Gradient)
		faces, over := s.Layers()
		view.RenderMesh(img, verts, faces, pic, reach(v))
		if len(over) > 0 {
			view.RenderMesh(img, verts, over, pic, reach(v))
		}
	}
	idx := f.Edges
	if f.Kind == FigurePoints {
		// Every point, by range rather than by index: uint16 indices stopped a
		// point figure at 65536, and a density view has more cells than that.
		idx, view.Points = nil, [2]int{lo, hi}
	}
	if f.Kind == FigurePath {
		idx = SpanIndices(len(f.Points), lo, hi)
	}
	view.Lights = f.Lights
	if f.Lights == nil && f.Colors == nil && f.Kind != FigureLines {
		view.Dwells = trailDwells(f.Points)
	}
	view.RenderColors(img, v, idx, o.Gradient, f.Ages, f.Colors)
	return img
}

// trailDwells is the dwell of a trail at each of pts, as the page has it for whatever it
// draws from a trail (uploadDwell).
func trailDwells(pts [][3]float64) []float32 {
	steps := make([]float32, len(pts))
	for i := range steps[min(1, len(steps)):] {
		a, b := pts[i], pts[i+1]
		dx, dy, dz := b[0]-a[0], b[1]-a[1], b[2]-a[2]
		steps[i+1] = float32(math.Sqrt(dx*dx + dy*dy + dz*dz))
	}
	linedraw.StepDwells(steps)
	return steps
}

// surfacePicture is the picture s is drawn with, g's where it has none.
func surfacePicture(s *rasterview.Surface, g rasterview.Gradient) *image.RGBA {
	switch {
	case s.Paint != nil:
		pic, _ := s.Paint(g)
		return pic
	case s.Pic != nil:
		return s.Pic
	case s.Painting != nil:
		return s.Painting.Picture(g, false)
	}
	return rasterview.GradientPicture(g, nil, s.Whitened)
}

// SurfaceTriangles is f's surface and its picture for a GPU to draw as
// DrawFigure draws f under o: x, y, u and v as SkinTriangles has them, or
// none.
func SurfaceTriangles(f Figure, o DrawOptions) ([]float32, *image.RGBA) {
	if f.Surface == nil {
		return nil, nil
	}
	faces, over := f.Surface.Layers()
	tris := SkinTriangles(f, o, f.Surface.Verts, faces)
	if len(over) > 0 {
		tris = append(tris, SkinTriangles(f, o, f.Surface.Verts, over)...)
	}
	return tris, surfacePicture(f.Surface, o.withDefaults().Gradient)
}

// turtleFigure is the Turtle Path at its defaults, walked far enough to be the
// figure the page shows: the page extends the walk at the Speed knob's rate
// forever; this walks it five seconds of the page's frames, about as long as
// a visitor has watched it, then takes the trail.
func turtleFigure(points int) Figure {
	var r TurtleRun
	budget := max(points, 2)
	knobs := figureTurtleKnobs()
	f := Figure{Kind: FigurePath}
	for range 5 {
		r.Step(knobs, budget, 60, 1, 1, true, nil, func(_, _, _, _ float32) {})
	}
	r.Step(knobs, budget, 0, 1, 1, false, nil, func(x, y, z, tint float32) {
		f.Points = append(f.Points, [3]float64{float64(x), float64(y), float64(z)})
		f.Ages = append(f.Ages, tint)
	})
	return f
}

// figureSets are the knobs the scope models are drawn at, beyond their
// defaults: a renderer's --set, by the page's ids.
var figureSets = map[string]float32{}

// FigureKnobs are the knobs of the models StaticFigure draws from the page's
// own state rather than a parameter registry — the Turtle Path, the Graphic
// Artist, the Sprott Morph and the models with Lines — each with its default.
func FigureKnobs() []struct {
	ID  string
	Def float32
} {
	var out []struct {
		ID  string
		Def float32
	}
	add := func(id string, def float32) {
		out = append(out, struct {
			ID  string
			Def float32
		}{id, def})
	}
	for i, id := range TurtleKnobs {
		add(id, TurtleDefaults[i])
	}
	g := NewGraphicArtist()
	for _, id := range GraphicArtistKnobs {
		add(id, g.value(id))
	}
	add("smorph-sys", 3)
	for _, g := range modelGroups {
		for i := range g.Models {
			if g.Models[i].Lines == nil && !slices.Contains(SoundFigures, g.Models[i].Key) {
				continue
			}
			for _, k := range g.Models[i].Knobs {
				add(k.ID, k.Def)
			}
		}
	}
	return out
}

// SetFigureKnob turns one of FigureKnobs for the figures StaticFigure draws
// from then on, reporting whether id is one.
func SetFigureKnob(id string, v float32) bool {
	for _, k := range FigureKnobs() {
		if k.ID == id {
			figureSets[id] = v
			return true
		}
	}
	return false
}

// figureTurtleKnobs is TurtleDefaults with figureSets over it.
func figureTurtleKnobs() [11]float32 {
	k := TurtleDefaults
	for i, id := range TurtleKnobs {
		if v, ok := figureSets[id]; ok {
			k[i] = v
		}
	}
	return k
}

// figureKnob is the model's knob id as --set has it, or its default.
func (m *Model) figureKnob(id string) float64 {
	if v, ok := figureSets[id]; ok {
		return float64(v)
	}
	for _, k := range m.Knobs {
		if k.ID == id {
			return float64(k.Def)
		}
	}
	return 0
}
