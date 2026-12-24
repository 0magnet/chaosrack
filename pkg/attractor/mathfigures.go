package attractor

import (
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/hullcost"
	"github.com/0magnet/chaosrack/pkg/padic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/unitdistance"
)

// The Math models: pictures of ideas from mathematics that the notes light,
// each the path of one beam (pkg/beampath) unless LOOK has it solid.

var flatOrSolid = []string{"2-D", "3-D"}

// mathModel is what the Math models have in common.
func mathModel(key, label string, colors ModelColors, opens ModelOpening, knobs ...ModelKnob) Model {
	opens.Links = true
	return Model{
		Key: key, Label: label, Class: ClassParametric, Sound: true, Window: true, Traced: true, Native: NativeMoving,
		Colors: colors, Opens: opens, Knobs: knobs,
	}
}

// lookDial is LOOK, which has a figure drawn by the beam or as solid shapes.
func lookDial(id string) ModelKnob {
	return unswept(modelDial(id, "look", 0, []string{"beam", "solid"}, nil))
}

// unswept is a knob whose picture goes on from the last frame's, so that a
// Grid's cell at its value would not show what it does.
func unswept(k ModelKnob) ModelKnob {
	k.Unswept = true
	return k
}

var modelNumberTree = mathModel("padic", "Number Tree", modelColors(3, 8), ModelOpening{Pose: [3]float64{12, 25, 0}, Flat: "padic-dim"},
	modelDial("padic-prime", "prime", 0, []string{"2", "3", "5", "7"}, nil),
	modelKnob("padic-slide", "slide", 1, 0, 1, 0.01),
	modelKnob("padic-levels", "level", 7, 1, 8, 1),
	modelDial("padic-dim", "dim", 1, flatOrSolid, nil),
	unswept(modelKnob("padic-move", "move", 0, 0, 1, 0.05)),
	modelDial("padic-names", "name", 0, []string{"off", "on"}, nil),
	unswept(modelKnob("padic-slew", "slew", 0.25, 0, 1, 0.05)),
	lookDial("padic-look"),
)

var modelRubberBands = mathModel("bands", "Rubber Bands", modelColors(3, 8), ModelOpening{Pose: [3]float64{20, 25, 0}, Flat: "bands-dim"},
	modelKnob("bands-dots", "dots", 7, hullcost.BeadsMin, hullcost.BeadsMax, 1),
	modelDial("bands-share", "share", 0, hullcost.SharingNames, []string{"mix", "all", "2", "3"}),
	modelKnob("bands-values", "vals", 2, 2, 16, 1),
	modelDial("bands-dim", "dim", 0, flatOrSolid, nil),
	unswept(modelKnob("bands-drift", "drift", 0, 0, 1, 0.05)),
	modelDial("bands-notes", "notes", 1, []string{"off", "on"}, nil),
	modelDial("bands-names", "name", 0, []string{"off", "on"}, nil),
	lookDial("bands-look"),
)

var modelUnitDistances = mathModel("unitdist", "Unit Distances", modelColors(3, 4), ModelOpening{Pose: [3]float64{20, 25, 0}, Flat: "unitdist-dim"},
	modelDial("unitdist-set", "set", float32(unitdistance.PatternField), unitdistance.PatternNames, []string{"sqr", "tri", "field", "sum"}),
	modelKnob("unitdist-step", "step", 3, 1, unitdistance.StepCount, 1),
	modelKnob("unitdist-size", "size", 8, 1, unitdistance.SizeMax, 1),
	modelDial("unitdist-dim", "dim", 0, flatOrSolid, nil),
	unswept(modelKnob("unitdist-sweep", "sweep", 0, 0, 1, 0.05)),
	modelDial("unitdist-names", "name", 0, []string{"off", "on"}, nil),
	lookDial("unitdist-look"),
)

// numberTree is the Number Tree (pkg/padic) at a panel's knobs.
type numberTree struct {
	*padic.Tree
	*beamLook
}

func newNumberTree() numberTree { return numberTree{padic.NewTree(), &beamLook{}} }

func (t numberTree) Set(id string, v float32) bool {
	switch id {
	case "padic-prime":
		t.Prime = padic.Primes[min(max(knobInt(float64(v)), 0), len(padic.Primes)-1)]
	case "padic-slide":
		t.Slide = float64(v)
	case "padic-levels":
		t.Levels = knobInt(float64(v))
	case "padic-dim":
		t.Solid = v > 0.5
	case "padic-move":
		t.Move = float64(v)
	case "padic-slew":
		t.Slew = float64(v)
	case "padic-look":
		t.solid = v > 0.5
	case "padic-names":
		t.Names = v > 0.5
	default:
		return false
	}
	return true
}

func (t numberTree) Hear(signals [4][]float32, rate int) {
	t.Tree.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (t numberTree) SurfaceNext(dt float64) *rasterview.Surface {
	t.Advance(dt)
	return t.Surface()
}

func (t numberTree) FigureNext(dt float64) Figure {
	return t.figureNext(t, dt)
}

// rubberBands is the Rubber Bands (pkg/hullcost) at a panel's knobs.
type rubberBands struct {
	*hullcost.Bands
	*beamLook
}

func (b rubberBands) EyeAt(dist float64) { b.Eye = dist }

func newRubberBands() rubberBands { return rubberBands{hullcost.NewBands(), &beamLook{}} }

func (b rubberBands) Set(id string, v float32) bool {
	switch id {
	case "bands-dots":
		b.Beads = knobInt(float64(v))
	case "bands-share":
		b.Share = hullcost.Sharing(knobInt(float64(v)))
	case "bands-values":
		b.Values = knobInt(float64(v))
	case "bands-dim":
		b.Solid = v > 0.5
	case "bands-drift":
		b.Drift = float64(v)
	case "bands-notes":
		b.Notes = v > 0.5
	case "bands-look":
		b.solid = v > 0.5
		b.Beamed = !b.solid
	case "bands-names":
		b.Names = v > 0.5
	default:
		return false
	}
	return true
}

func (b rubberBands) Hear(signals [4][]float32, rate int) {
	b.Bands.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (b rubberBands) SurfaceNext(dt float64) *rasterview.Surface {
	b.Advance(dt)
	return b.Surface()
}

func (b rubberBands) FigureNext(dt float64) Figure {
	return b.figureNext(b, dt)
}

// unitDistances is the Unit Distances (pkg/unitdistance) at a panel's knobs.
type unitDistances struct {
	*unitdistance.Net
	*beamLook
}

func newUnitDistances() unitDistances { return unitDistances{unitdistance.NewNet(), &beamLook{}} }

func (u unitDistances) Set(id string, v float32) bool {
	switch id {
	case "unitdist-set":
		u.Pattern = unitdistance.Pattern(knobInt(float64(v)))
	case "unitdist-step":
		u.Step = knobInt(float64(v))
	case "unitdist-size":
		u.Size = knobInt(float64(v))
	case "unitdist-dim":
		u.Solid = v > 0.5
	case "unitdist-sweep":
		u.Sweep = float64(v)
	case "unitdist-look":
		u.solid = v > 0.5
	case "unitdist-names":
		u.Names = v > 0.5
	default:
		return false
	}
	return true
}

func (u unitDistances) Hear(signals [4][]float32, rate int) {
	u.Net.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (u unitDistances) SurfaceNext(dt float64) *rasterview.Surface {
	u.Advance(dt)
	return u.Surface()
}

func (u unitDistances) FigureNext(dt float64) Figure {
	return u.figureNext(u, dt)
}

// SilentFigure reports whether a sound figure is a picture with nothing to
// hear too, so that a renderer needs no signal for it.
func SilentFigure(key string) bool {
	return key == modelNumberTree.Key || key == modelRubberBands.Key || key == modelUnitDistances.Key || key == modelCoupledPair.Key
}

// SeenFrom is the side each is seen from, for its names.
func (t numberTree) SeenFrom(v beampath.View)    { t.View = v }
func (b rubberBands) SeenFrom(v beampath.View)   { b.View = v }
func (u unitDistances) SeenFrom(v beampath.View) { u.View = v }
