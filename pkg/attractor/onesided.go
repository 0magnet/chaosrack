package attractor

import (
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/onesided"
)

// The One-Sided Surfaces (pkg/onesided).

var modelOneSided = Model{
	Key: "onesided", Label: "One-Sided Surfaces", Class: ClassGeometry, Skin: true, Opens: opens(-30, 30, 0, 2, 8), Solid: true,
	Picture: ModelPicture{Pose: [3]float64{0.5, 0.5, 0}, Knob: "onesided-morph", From: 0, To: 1},
	Lines: func(k []float64, draft bool) geom.Lines {
		s := oneSidedShape(k)
		s.Draft = draft
		return onesided.Draw(s)
	},
	Skinned:  func(k []float64) geom.Skin { return onesided.Skin(oneSidedShape(k)) },
	Equation: func(k []float64) [4][2]string { return onesided.EquationLines(oneSidedShape(k)) },
	Shape:    shapeOneSided,
	Knobs: []ModelKnob{
		modelDial("onesided-form", "form", onesided.Mobius, onesided.FormNames, []string{"mob", "kl8", "klbt", "rom", "boy"}),
		modelKnob("onesided-morph", "morph", 0, 0, 1, 0.01),
		modelKnob("onesided-twists", "twist", 1, 0, onesided.TwistsMax, 1),
		modelKnob("onesided-part", "part", 1, 0.05, 1, 0.01),
		modelKnob("onesided-lines", "lines", 24, 6, 48, 1),
	},
}

func oneSidedShape(k []float64) onesided.Shape {
	return onesided.Shape{
		Form: knobInt(k[0]), Morph: knobSteps(float32(k[1])), Twists: knobInt(k[2]), Part: knobSteps(float32(k[3])), Lines: knobInt(k[4]),
	}
}
