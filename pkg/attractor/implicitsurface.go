package attractor

import (
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/implicit"
)

// The Gyroid and the Algebraic Surface (pkg/implicit): their knobs, and the
// surface those make. The page, the native rack and `chaosrack render` all
// draw from here.

var modelGyroid = Model{
	Key: "gyroid", Label: "Gyroid", Class: ClassGeometry, Solid: true,
	// The gyroid alone, a period and a half across the cube.
	Knobs: []ModelKnob{
		modelDial("gyroid-form", "form", implicit.Gyroid, implicit.PeriodicNames, []string{"gyr", "P", "D", "neo", "iwp", "S", "lid"}),
		modelKnob("gyroid-morph", "morph", 0, 0, 1, 0.01),
		modelKnob("gyroid-level", "level", 0, -1, 1, 0.01),
		modelKnob("gyroid-wall", "wall", 0, 0, 1, 0.01),
		modelKnob("gyroid-cells", "cells", 1.5, 0.5, 4, 0.25),
		modelKnob("gyroid-lines", "lines", 18, 4, 40, 1),
		modelDial("gyroid-cut", "cut", implicit.CutCube, implicit.CutNames, implicitCutRing),
	},
}

var modelAlgebraic = Model{
	Key: "algebraic", Label: "Algebraic Surface", Class: ClassGeometry, Solid: true,
	// The tanglecube, whole.
	Knobs: []ModelKnob{
		modelDial("algebraic-form", "form", implicit.Tanglecube, implicit.AlgebraicNames, []string{"tang", "cleb", "cayl", "kumm", "brth"}),
		modelKnob("algebraic-level", "level", 0, -1, 1, 0.01),
		modelKnob("algebraic-size", "size", 1, 0.3, 2, 0.05),
		modelKnob("algebraic-lines", "lines", 24, 4, 40, 1),
		modelDial("algebraic-cut", "cut", implicit.CutBall, implicit.CutNames, implicitCutRing),
	},
}

// implicitCutRing is what fits around a CUT dial.
var implicitCutRing = []string{"cube", "ball", "blok", "sbal"}

// ImplicitKnobs are each model's knobs, and ImplicitDefaults their defaults:
// the gyroid alone, a period and a half across the cube, and the tanglecube whole.
var (
	ImplicitKnobs = map[string][]string{
		"gyroid":    {"gyroid-form", "gyroid-morph", "gyroid-level", "gyroid-wall", "gyroid-cells", "gyroid-lines", "gyroid-cut"},
		"algebraic": {"algebraic-form", "algebraic-level", "algebraic-size", "algebraic-lines", "algebraic-cut"},
	}
	ImplicitDefaults = map[string][]float32{
		"gyroid":    {implicit.Gyroid, 0, 0, 0, 1.5, 18, implicit.CutCube},
		"algebraic": {implicit.Tanglecube, 0, 1, 24, implicit.CutBall},
	}
)

// periodicShape and algebraicShape read the settings from the knobs, whose
// values are in ImplicitKnobs' order.
func periodicShape(k []float32) implicit.PeriodicShape {
	return implicit.PeriodicShape{
		Shape: implicit.Shape{Form: int(k[0] + 0.5), Level: float64(k[2]), Lines: int(k[5] + 0.5), Cut: int(k[6] + 0.5)},
		Morph: float64(k[1]), Wall: float64(k[3]), Cells: float64(k[4]),
	}
}

func algebraicShape(k []float32) implicit.AlgebraicShape {
	return implicit.AlgebraicShape{
		Shape: implicit.Shape{Form: int(k[0] + 0.5), Level: float64(k[1]), Lines: int(k[3] + 0.5), Cut: int(k[4] + 0.5)},
		Size:  float64(k[2]),
	}
}

// implicitLines draws the model at its knobs' values. draft is for a drawing
// made while a knob moves.
func implicitLines(model string, k []float32, draft bool) geom.Lines {
	if model == "algebraic" {
		s := algebraicShape(k)
		s.Draft = draft
		return implicit.Algebraic(s)
	}
	s := periodicShape(k)
	s.Draft = draft
	return implicit.Periodic(s)
}

// ImplicitFigure is the model at its knobs, for a rack without the page.
// knob is a control's value. A rack whose catalog predates the model has no
// lines to draw it with and gets the defaults.
func ImplicitFigure(model string, knob func(id string) float64) Figure {
	k := append([]float32(nil), ImplicitDefaults[model]...)
	v := make([]float32, len(k))
	lines := false
	for i, id := range ImplicitKnobs[model] {
		v[i] = float32(knob(id))
		lines = lines || (id == model+"-lines" && v[i] >= 1)
	}
	if lines {
		k = v
	}
	return linesFigure(implicitLines(model, k, false))
}

// implicitEquationLines is the Equation module's four lines for the model,
// and implicitExtent how far either side of the center it is drawn, in the
// x, y and z of the function the second of them is.
func implicitEquationLines(model string, k []float32) [4][2]string { //nolint:unused // only the js build has the Equation module
	if model == "algebraic" {
		return implicit.AlgebraicEquationLines(algebraicShape(k))
	}
	return implicit.PeriodicEquationLines(periodicShape(k))
}

func implicitExtent(model string, k []float32) float64 { //nolint:unused // only the js build has the Equation module
	if model == "algebraic" {
		return implicit.AlgebraicExtent(algebraicShape(k))
	}
	return implicit.PeriodicExtent(periodicShape(k))
}
