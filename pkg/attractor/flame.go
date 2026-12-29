package attractor

import (
	"fmt"
	"image"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/flame"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// modelFlame is the Fractal Flame (pkg/flame): a map of maps, seen as the light of
// where its point has been. It is a parametric figure and not a map to the rack,
// which has one map's constants to reach for in those.
var modelFlame = Model{
	Key: "flame", Label: "Fractal Flame", Class: ClassParametric, Window: true, Opens: opens(0, 0, 0, 3, 8), FaceOn: true, Silent: true, Native: NativeMoving,
	Picture: ModelPicture{Knob: "flame-turn", From: -12, To: 12},
	Knobs: []ModelKnob{
		modelDial("flame-form", "form", 0, flame.FormNames, []string{"glxy", "veil", "star", "cres", "tref", "hart", "fern", "ring"}),
		modelKnob("flame-morph", "morph", 0, 0, 1, 0.01),
		modelDial("flame-var", "vari", float32(flame.Swirl), flame.VariationNames, nil),
		modelKnob("flame-bend", "bend", 0, 0, 1, 0.01),
		modelKnob("flame-apart", "apart", 1, flame.ApartMin, flame.ApartMax, 0.01),
		modelKnob("flame-turn", "turn", 0, -180, 180, 1),
		modelKnob("flame-sym", "sym", 1, 1, flame.SymmetryMax, 1),
		modelKnob("flame-gamma", "gamma", 2.4, 1, 5, 0.1),
		modelKnob("flame-vib", "vib", 0.8, 0, 1, 0.01),
	},
	SoundFigure: soundFigureOf(newFlamePicture),
	Equation: func(k []float64) [4][2]string {
		f := newFlamePicture()
		for i, knob := range modelFlameKnobIDs {
			f.Set(knob, float32(k[i]))
		}
		return f.equationLines()
	},
}

// modelFlameKnobIDs are its knobs in their order, for Equation, which is a part of
// what they are read from.
var modelFlameKnobIDs = []string{
	"flame-form", "flame-morph", "flame-var", "flame-bend", "flame-apart", "flame-turn", "flame-sym", "flame-gamma", "flame-vib",
}

// flamePicture is the Fractal Flame at a panel's knobs, on a sheet that is lit as it
// has come to be.
type flamePicture struct {
	shape           flame.Shape
	gamma, vibrancy float64
	place           int // the Grid's cell it is drawn in, 0 for none (cellular)
	live            flame.Live
	surface         rasterview.Surface

	cycled flame.Shape
	cycle  beampath.Cycle
}

// flameStands is how large a form is made: a page's camera comes no nearer than three
// times this (fitDistFor), so a smaller one would leave most of the view empty.
const flameStands = 5.0 / 3

func newFlamePicture() *flamePicture {
	f := &flamePicture{shape: flame.ShapeDefault(), gamma: 2.4, vibrancy: 0.8}
	const w, h = flameStands * flame.HalfWide, flameStands * flame.HalfHigh
	f.surface.Verts = []float32{-w, -h, 0, 0, 0, w, -h, 0, 1, 0, -w, h, 0, 0, 1, w, h, 0, 1, 1}
	f.surface.Faces = []uint16{0, 1, 2, 1, 3, 2}
	return f
}

func (f *flamePicture) Set(id string, v float32) bool {
	x := knobSteps(v)
	switch id {
	case "flame-form":
		f.shape.Form = knobInt(x)
	case "flame-morph":
		f.shape.Morph = x
	case "flame-var":
		f.shape.Variation = flame.Variation(min(max(knobInt(x), 0), len(flame.VariationNames)-1))
	case "flame-bend":
		f.shape.Bend = x
	case "flame-apart":
		f.shape.Apart = x
	case "flame-turn":
		f.shape.Turn = x
	case "flame-sym":
		f.shape.Symmetry = knobInt(x)
	case "flame-gamma":
		f.gamma = x
	case "flame-vib":
		f.vibrancy = x
	default:
		return false
	}
	return true
}

// Hear does nothing: a flame is what its knobs make of it, and they can be routed.
func (*flamePicture) Hear([4][]float32, int) {}

// Reach is how far a form goes from the middle. The thin light outside it runs off
// the sides of a narrow view.
func (*flamePicture) Reach() float64 { return flameStands }

// CellAt is the place its next picture is for (cellular).
func (f *flamePicture) CellAt(place int) { f.place = place }

// Settle has every picture made whole before it is shown (settling).
func (f *flamePicture) Settle() { f.live.Settled = true }

// lightOf is how f is lit in g's colors. A rainbow does not run along it, as it does
// along a trail: every frame would be another flame, begun again.
func (f *flamePicture) lightOf(g rasterview.Gradient) *flame.Light {
	g.Phase = 0
	l := &flame.Light{Gamma: f.gamma, Vibrancy: f.vibrancy}
	for i := range l.Palette {
		t := float32(i) / float32(len(l.Palette)-1)
		l.Palette[i] = g.ColorAt(t, t, t, [3]float32{}, [3]float32{1, 1, 1}, t)
	}
	return l
}

func (f *flamePicture) SurfaceNext(float64) *rasterview.Surface {
	// What it is of is kept as it is now: it may be drawn when the knobs are others.
	of := flamePicture{shape: f.shape, gamma: f.gamma, vibrancy: f.vibrancy}
	place := f.place
	f.surface.Paint = func(g rasterview.Gradient) (*image.RGBA, int) {
		return f.live.Show(place, of.shape, of.lightOf(g))
	}
	return &f.surface
}

func (f *flamePicture) FigureNext(dt float64) Figure {
	return surfaceFigure(f.SurfaceNext(dt), f.Reach())
}

// Cycle is the point's first places in their order (CycledFigure).
func (f *flamePicture) Cycle() beampath.Cycle {
	if f.cycle.Places == nil || f.cycled != f.shape {
		f.cycled, f.cycle = f.shape, flame.CycleOf(f.shape)
	}
	return f.cycle
}

// equationLines say what is done at every step.
func (f *flamePicture) equationLines() [4][2]string {
	step := "p' = Σ v V(A p)"
	if f.shape.Symmetry > 1 {
		step = fmt.Sprintf("p' = R(360°k/%d) Σ v V(A p)", f.shape.Symmetry)
	}
	return [4][2]string{
		{"pick", fmt.Sprintf("one of %d maps, by weight", flame.MapCount(f.shape))},
		{"step", step},
		{"color", "c' = (c + c of the map)/2"},
		{"light", fmt.Sprintf("log(count)^(1/%.3g)", f.gamma)},
	}
}

// cellular is a figure that keeps something for every cell of a Grid drawn from it.
type cellular interface{ CellAt(place int) }

// FigureCell says which cell of a Grid, from 1, f's next figure is for, and 0 that
// it is the model's own.
func FigureCell(f SoundFigure, place int) {
	if c, ok := f.(cellular); ok {
		c.CellAt(place)
	}
}

// settling is a figure that goes on being made while it is shown.
type settling interface{ Settle() }

// FigureSettle has f whole whenever it is drawn, however long that takes: for a
// picture that is written to a file, the same every time.
func FigureSettle(f SoundFigure) {
	if s, ok := f.(settling); ok {
		s.Settle()
	}
}

// FigureFrame tells f how many pixels across the frame is that it is drawn in next,
// for one whose whole pictures (FigureSettle) take long.
func FigureFrame(f SoundFigure, pixels int) {
	if s, ok := f.(interface{ FrameAcross(pixels int) }); ok {
		s.FrameAcross(pixels)
	}
}
