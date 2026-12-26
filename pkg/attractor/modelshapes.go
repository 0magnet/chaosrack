package attractor

import (
	"github.com/0magnet/lattice"

	"github.com/0magnet/chaosrack/pkg/chester"
	"github.com/0magnet/chaosrack/pkg/sacred"
)

// The descriptors (Model) of what is built rather than integrated: the solids
// and terminals of the Solids group, and the shapes of the Geometry group.
// The Minimal Surfaces' and the Algebraic Surface's are in implicitsurface.go.

var modelSTLFile = Model{Key: "stlfile", Label: "STL File", Class: ClassGeometry, Opens: opens(-20, 30, 0, 1, 3), Solid: true}

// A terminal is not audio and not a dynamical system; it is a live picture
// on a plane, which is what ClassGeometry already covers for the modes that
// are a surface rather than a trajectory.
var modelTerminal = Model{Key: "terminal", Label: "Terminal", Class: ClassGeometry, Plane: true, Native: NativeTerminal}

// The same kind of thing as the terminal — a live picture on a plane —
// with one of tuiwasm's demos running on it instead of a shell.
var modelTermAnim = Model{Key: "termanim", Label: "Terminal Animation", Class: ClassGeometry, Plane: true, Native: NativeTerminal}

var modelHostTerm = Model{Key: "hostterm", Label: "Host Shell", Class: ClassGeometry, Plane: true, Native: NativeTerminal}

var modelDesk = Model{Key: "desk", Label: "Desk", Class: ClassGeometry, Plane: true, Native: NativeTerminal}

// Not a picture on a plane but terminals in depth: 0magnet/lattice drawn
// across 3N transparent sheets (lattice_js.go). Geometry, so it turns.
var modelLattice = Model{
	Key: "lattice", Label: "Lattice", Class: ClassGeometry, Native: NativeMoving,
	Knobs: []ModelKnob{
		// The model's own knobs are its solid's, and SHP is set from SRC rather
		// than a position of its own (bankHidden). How the lattice draws, and what
		// it draws, are the cells it brings into the bank (latticebank_js.go).
		modelDial("lattice-shape", "shp", latticeSphere, lattice.ShapeNames(), nil),
		{ID: "lattice-spin", Label: "spin", Def: 20, Min: -90, Max: 90, Step: 1, Unswept: true},
		{ID: "lattice-tilt", Label: "tilt", Def: 20, Min: -90, Max: 90, Step: 1, Unswept: true},
	},
}

var modelPolyhedron = Model{
	Key: "polyhedron", Label: "Polyhedron", Class: ClassGeometry, Opens: opens(-10, 70, 0, 1, 3), Skin: true, Solid: true,
	Figure:  figurePolyhedron,
	Skinned: polyhedronSkinned,
	Knobs: []ModelKnob{
		// {p,q} on two knobs, then what is done to the solid. See conway_js.go.
		// The operator keeps the id the five seeds shared.
		modelKnob("polyhedron-p", "sides", 3, 3, 6, 1),
		modelKnob("polyhedron-q", "meet", 3, 3, 6, 1),
		modelKnob("polyhedron-morph", "morph", 0, 0, 2, 0.01),
		modelDial("polyhedron-op", "op", 0, polyOpNames(), nil),
		modelKnob("polyhedron-kis", "kis", 0, -0.9, 1, 0.01),
		modelKnob("polyhedron-dim", "dim", 3, 2, 3, 1),
	},
}

var modelChestahedron = Model{
	Key: "chestahedron", Label: "Chestahedron", Class: ClassGeometry, Opens: opens(-10, 100, 0, 1, 3), Skin: true, Solid: true,
	Lines:    linesChestahedron,
	Skinned:  chestahedronSkinned,
	Equation: func(k []float64) [4][2]string { return chester.Info(knobInt(k[0]), k[1], k[2]) },
	Knobs: []ModelKnob{
		// Which of Frank Chester's forms, how far through its transformation
		// (1 is the form as he shows it), and how much of what is inside or
		// around it. See chester_js.go.
		modelDial("chestahedron-form", "form", 0, chester.FormNames, nil),
		modelKnob("chestahedron-morph", "morph", 1, 0, 2, 0.01),
		modelKnob("chestahedron-detail", "detail", 1, 0, chester.MaxDetail, 1),
	},
}

var modelSacred = Model{
	Key: "sacred", Label: "Sacred Geometry", Class: ClassGeometry, Opens: ModelOpening{Still: true, Colors: modelColors(0, 8)}, Solid: true,
	Lines: linesSacred,
	Equation: func(k []float64) [4][2]string {
		return sacred.EquationLines(knobInt(k[0]), k[1], k[2], sacredDim(knobInt(k[3])))
	},
	Knobs: []ModelKnob{
		// Which figure, how far its construction is drawn (1 the figure as
		// usually shown, past it a vortex), and how much of it. It starts on
		// the Flower of Life, drawn whole, at its usual two rings, flat.
		modelDial("sacred-form", "form", sacred.Flower, sacred.FormNames, nil),
		modelKnob("sacred-morph", "morph", 1, 0, 2, 0.01),
		modelKnob("sacred-detail", "detail", 1, 0, sacred.MaxDetail, 1),
		modelKnob("sacred-dim", "dim", 2, 2, 3, 1),
	},
}

var modelNestedCube = Model{
	Key: "nestedcube", Label: "Nested Cube", Class: ClassGeometry, Opens: opens(-10, 30, 0, 1, 3), Skin: true, Solid: true,
	Figure: figureNestedCube,
	Knobs: []ModelKnob{
		modelKnob("nestedcube-dim", "dim", 3, 2, 3, 1),
	},
}

var modelGlobe = Model{
	Key: "globe", Label: "Globe", Class: ClassGeometry, Opens: opens(-10, 10, 30, 2, 2), Skin: true, Solid: true,
	Figure: figureGlobe,
	Knobs: []ModelKnob{
		modelKnob("globe-lat", "lat", 18, 0, 90, 1),
		modelKnob("globe-lon", "lon", 36, 0, 180, 1),
		modelDial("globe-par", "par", 0, []string{"rings", "spiral"}, []string{"ring", "spir"}),
		modelDial("globe-rev", "dir", 0, []string{"cw", "ccw"}, []string{"cw", "ccw"}),
		modelKnob("globe-twist", "twist", 0, -8, 8, 0.25),
		modelKnob("globe-dim", "dim", 3, 2, 3, 1),
	},
}

var modelTorus = Model{
	Key: "torus", Label: "Torus", Class: ClassGeometry, Opens: opens(-10, 160, 0, 1, 4), Skin: true, Solid: true,
	Figure: figureTorus,
	Shape:  shapeTorus,
	Knobs: []ModelKnob{
		modelKnob("torus-R", "R", 1.5, 0.1, 5, 0.1),
		modelKnob("torus-r", "r", 0.5, 0.1, 3, 0.1),
		modelKnob("torus-stacks", "stacks", 30, 3, 100, 1),
		modelKnob("torus-slices", "slices", 30, 3, 100, 1),
		modelKnob("torus-roll", "roll", 0, -8, 8, 0.1),
		modelKnob("torus-dim", "dim", 3, 2, 3, 1),
	},
}

var modelMagnetosphere = Model{Key: "magnetosphere", Label: "Magnetosphere", Class: ClassGeometry, Opens: opens(-40, 20, 45, 1, 8), Solid: true}
