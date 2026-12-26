package attractor

import (
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/polychora"
)

// The 4-D Solids (pkg/polychora).

var modelPolychora = Model{
	Key: "polychora", Label: "4-D Solids", Class: ClassGeometry, Skin: true, Opens: opens(-15, 25, 0, 1, 3), Solid: true,
	Picture:  ModelPicture{Pose: [3]float64{0.3, 0.4, 0}, Knob: "polychora-xw", From: 0, To: 90},
	Lines:    func(k []float64, _ bool) geom.Lines { return polychora.Draw(polychoronShape(k)) },
	Skinned:  func(k []float64) geom.Skin { return polychora.Skin(polychoronShape(k)) },
	Equation: func(k []float64) [4][2]string { return polychora.EquationLines(polychoronShape(k)) },
	Knobs: []ModelKnob{
		modelDial("polychora-form", "form", polychora.Tesseract, polychora.FormNames, []string{"5", "8", "16", "24", "120", "600"}),
		modelKnob("polychora-xw", "xw", 0, -180, 180, 1),
		modelKnob("polychora-yw", "yw", 0, -180, 180, 1),
		modelKnob("polychora-zw", "zw", 0, -180, 180, 1),
		modelKnob("polychora-view", "view", 0.6, 0, polychora.ViewMax, 0.05),
	},
}

func polychoronShape(k []float64) polychora.Shape {
	return polychora.Shape{
		Form: knobInt(k[0]), Turn: [3]float64{knobSteps(float32(k[1])), knobSteps(float32(k[2])), knobSteps(float32(k[3]))},
		View: knobSteps(float32(k[4])),
	}
}
