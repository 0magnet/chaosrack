package attractor

import (
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/soapfilm"
)

// The Soap Films (pkg/soapfilm).

var modelSoapFilm = Model{
	Key: "soapfilm", Label: "Soap Films", Class: ClassGeometry, Skin: true, Opens: opens(-20, 30, 0, 2, 8), Solid: true,
	Picture: ModelPicture{Pose: [3]float64{0.4, 0.5, 0}, Knob: "soapfilm-bend", From: 0, To: 1},
	Lines: func(k []float64, draft bool) geom.Lines {
		s := soapFilmShape(k)
		s.Draft = draft
		return soapfilm.Draw(s)
	},
	Skinned:  func(k []float64) geom.Skin { return soapfilm.Skin(soapFilmShape(k)) },
	Equation: func(k []float64) [4][2]string { return soapfilm.EquationLines(soapFilmShape(k)) },
	Knobs: []ModelKnob{
		modelDial("soapfilm-form", "form", soapfilm.Catenoid, soapfilm.FormNames, []string{"cat", "enn", "schk", "cost"}),
		modelKnob("soapfilm-bend", "bend", 0, 0, 1, 0.01),
		modelKnob("soapfilm-size", "size", 1, 0.3, 1.3, 0.01),
		modelKnob("soapfilm-lines", "lines", 20, 6, 40, 1),
	},
}

func soapFilmShape(k []float64) soapfilm.Shape {
	return soapfilm.Shape{Form: knobInt(k[0]), Bend: knobSteps(float32(k[1])), Size: knobSteps(float32(k[2])), Lines: knobInt(k[3])}
}
