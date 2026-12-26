package attractor

import (
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/quasicrystal"
)

// The Quasicrystal (pkg/quasicrystal).

var modelQuasicrystal = Model{
	Key: "quasicrystal", Label: "Quasicrystal", Class: ClassGeometry, Opens: opensHeld(-30, 20, 0, 1, 4), Solid: true,
	Picture: ModelPicture{Pose: [3]float64{0.3, 0.3, 0}, Knob: "quasicrystal-shift", From: 0, To: 1},
	Lines: func(k []float64, draft bool) geom.Lines {
		s := quasicrystalShape(k)
		s.Draft = draft
		return quasicrystal.Draw(s)
	},
	Equation: func(k []float64) [4][2]string { return quasicrystal.EquationLines(quasicrystalShape(k)) },
	Knobs: []ModelKnob{
		modelDial("quasicrystal-form", "form", quasicrystal.Penrose, quasicrystal.FormNames, []string{"5", "8", "12", "icos"}),
		modelKnob("quasicrystal-cells", "cells", 8, 1, quasicrystal.CellsMax, 0.5),
		modelKnob("quasicrystal-shift", "shift", 0, 0, 2, 0.01),
		modelKnob("quasicrystal-roof", "roof", 0, 0, 1, 0.01),
		modelKnob("quasicrystal-apart", "apart", 0, 0, 0.6, 0.01),
	},
}

func quasicrystalShape(k []float64) quasicrystal.Shape {
	return quasicrystal.Shape{
		Form: knobInt(k[0]), Cells: knobSteps(float32(k[1])), Shift: knobSteps(float32(k[2])),
		Roof: knobSteps(float32(k[3])), Apart: knobSteps(float32(k[4])),
	}
}
