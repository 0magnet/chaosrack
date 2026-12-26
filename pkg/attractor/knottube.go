package attractor

import (
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/knottube"
)

// The Knots (pkg/knottube).

var modelKnots = Model{
	Key: "knots", Label: "Knots", Class: ClassGeometry, Skin: true, Opens: opens(-20, 20, 0, 1, 4), Solid: true,
	Picture: ModelPicture{Pose: [3]float64{0.3, 0.3, 0}, Knob: "knots-depth", From: 0.15, To: 0.6},
	Lines: func(k []float64, draft bool) geom.Lines {
		s := knotShape(k)
		s.Draft = draft
		return knottube.Draw(s)
	},
	Skinned:  func(k []float64) geom.Skin { return knottube.Skin(knotShape(k)) },
	Equation: func(k []float64) [4][2]string { return knottube.EquationLines(knotShape(k)) },
	Shape:    shapeKnot,
	// The trefoil.
	Knobs: []ModelKnob{
		modelDial("knots-form", "form", knottube.Torus, knottube.FormNames, []string{"tor", "fig8", "3tw", "stev", "sqr"}),
		modelKnob("knots-around", "round", 2, 1, knottube.WindMax, 1),
		modelKnob("knots-through", "thru", 3, 1, knottube.WindMax, 1),
		modelKnob("knots-depth", "depth", 0.35, 0.1, 0.65, 0.01),
		modelKnob("knots-thick", "thick", 0.12, 0, 0.3, 0.01),
		modelKnob("knots-lines", "lines", 20, 6, 40, 1),
	},
}

func knotShape(k []float64) knottube.Shape {
	return knottube.Shape{
		Form: knobInt(k[0]), Around: knobInt(k[1]), Through: knobInt(k[2]),
		Depth: knobSteps(float32(k[3])), Thick: knobSteps(float32(k[4])), Lines: knobInt(k[5]),
	}
}
