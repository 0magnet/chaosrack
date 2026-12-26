package attractor

import (
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/implicit"
)

// The Minimal Surfaces and the Algebraic Surface (pkg/implicit). These descriptors are
// all there is to them here: the page, the native rack and `chaosrack render`
// draw their Lines.

var modelGyroid = Model{
	Key: "gyroid", Label: "Minimal Surfaces", Class: ClassGeometry, Opens: opens(10, 300, 0, 2, 8), Solid: true,
	// Its sheets stand one behind another seen along an axis.
	Picture:  ModelPicture{Pose: [3]float64{0.4, 0.5, 0}, Knob: "gyroid-morph", From: 0, To: 1},
	Lines:    func(k []float64, draft bool) geom.Lines { return implicit.Periodic(periodicShape(k, draft)) },
	Equation: func(k []float64) [4][2]string { return implicit.PeriodicEquationLines(periodicShape(k, false)) },
	Extent:   func(k []float64) float64 { return implicit.PeriodicExtent(periodicShape(k, false)) },
	Heard:    func() HeardLines { return &periodicHeard{} },
	// The gyroid alone, a period and a half across the cube.
	Knobs: []ModelKnob{
		modelDial("gyroid-form", "form", implicit.Gyroid, implicit.PeriodicNames, nil), // more names than a ring holds
		modelKnob("gyroid-morph", "morph", 0, 0, 1, 0.01),
		modelKnob("gyroid-level", "level", 0, -1, 1, 0.01),
		modelKnob("gyroid-wall", "wall", 0, 0, 1, 0.01),
		modelKnob("gyroid-cells", "cells", 1.5, 0.5, 4, 0.25),
		modelKnob("gyroid-lines", "lines", 18, 4, 40, 1),
		modelDial("gyroid-cut", "cut", implicit.CutCube, implicit.CutNames, implicitCutRing),
		// Added later, so no sweep has them.
		unswept(modelKnob("gyroid-ripple", "ripple", 0, 0, 1, 0.01)),
		unswept(modelKnob("gyroid-speed", "speed", 2.5, 0.5, 8, 0.1)),
		unswept(modelDial("gyroid-chord", "chord", 0, []string{"off", "on"}, nil)),
	},
}

var modelAlgebraic = Model{
	Key: "algebraic", Label: "Algebraic Surface", Class: ClassGeometry, Opens: opens(-10, 30, 0, 2, 8), Solid: true,
	Picture:  ModelPicture{Pose: [3]float64{0.4, 0.5, 0}, Knob: "algebraic-level", From: 0, To: 0.5},
	Lines:    func(k []float64, draft bool) geom.Lines { return implicit.Algebraic(algebraicShape(k, draft)) },
	Equation: func(k []float64) [4][2]string { return implicit.AlgebraicEquationLines(algebraicShape(k, false)) },
	Extent:   func(k []float64) float64 { return implicit.AlgebraicExtent(algebraicShape(k, false)) },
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

// periodicShape and algebraicShape read the settings from the knobs, as
// precisely as the page holds them.
func periodicShape(k []float64, draft bool) implicit.PeriodicShape {
	return implicit.PeriodicShape{
		Shape: implicit.Shape{Form: knobInt(k[0]), Level: float64(float32(k[2])), Lines: knobInt(k[5]), Cut: knobInt(k[6]), Draft: draft},
		Morph: float64(float32(k[1])), Wall: float64(float32(k[3])), Cells: float64(float32(k[4])),
	}
}

func algebraicShape(k []float64, draft bool) implicit.AlgebraicShape {
	return implicit.AlgebraicShape{
		Shape: implicit.Shape{Form: knobInt(k[0]), Level: float64(float32(k[1])), Lines: knobInt(k[3]), Cut: knobInt(k[4]), Draft: draft},
		Size:  float64(float32(k[2])),
	}
}
