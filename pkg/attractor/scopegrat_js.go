//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/scope"
	"syscall/js"

	"github.com/go-gl/mathgl/mgl32"
)

// Drawing the scope graticule. The geometry is in pkg/scope; this is only
// the part that has to know about GL.
//
// Three draw calls rather than one, because the three weights are the point:
// a graticule whose ticks are as bright as its center axes is a grid, and a
// grid behind a trace is something to look past rather than something to
// read against. The brightness ladder is what a photo-etched face does with
// line width, which a one-pixel line renderer cannot do.

// scopeGratBuf is the per-weight vertex scratch, kept between frames for the
// reason gratBuf is: the figure is fixed and reallocating it every frame
// would be the largest thing this function does.
var scopeGratBuf []float32

// drawScopeGraticule puts the scope's ruled face up behind the trace.
//
// halfH is the world half-height of the screen — the divisions are scaled to
// it, and the width follows from the 10-by-8 aspect rather than from the
// canvas, so a division is SQUARE. That is not cosmetic: a division is the
// unit both axes are read in, and a graticule whose divisions are oblong
// makes every volts-per-division reading a different size from every
// seconds-per-division one.
func drawScopeGraticule(halfH float32) {
	if !(halfH > 0) {
		return
	}
	// Face-on, always. The graticule is the FACE OF THE TUBE and not an
	// object in the scene: it does not tumble when the model is dragged, it
	// does not foreshorten, and the trace moves across it rather than with
	// it. Drawn under an identity model matrix and put back afterwards, the
	// way the color uniforms below are — the pose the operator set is still
	// the pose, and the next thing drawn has to see it.
	glctx.GL.Call("useProgram", gpu.program)
	glctx.GL.Call("uniformMatrix4fv", gpu.u.model, false, texp.mat4ToTyped(&identMatrix))
	defer view.updateModelMatrix()

	perDiv := halfH / float32(scope.HalfH)
	lines := scope.Graticule()
	if cap(scopeGratBuf) < len(lines)*8 {
		scopeGratBuf = make([]float32, 0, len(lines)*8)
	}

	for _, pass := range ScopeFacePasses {
		v := scopeGratBuf[:0]
		for _, l := range lines {
			if l.W != pass.Weight {
				continue
			}
			// The fourth float is the color coordinate, which the flat
			// override ignores; a constant keeps it out of any gradient
			// still bound. Same convention as drawGraticule.
			v = append(v,
				l.X0*perDiv, l.Y0*perDiv, 0, 0,
				l.X1*perDiv, l.Y1*perDiv, 0, 0)
		}
		if len(v) == 0 {
			continue
		}
		gpu.u.gradientColors.set1i(1)
		gpu.u.baseColor.set3f(pass.Color[0], pass.Color[1], pass.Color[2])
		gpu.uploadVerticesOnly(v, glctx.Types.Lines, len(v)/4)
	}

	// Hand the uniforms back, exactly as drawGraticule does: the trail's own
	// gradient is whatever the color knobs say, and leaving the override set
	// paints the next thing drawn in graticule gray.
	if phos.active() {
		// The phosphor owns these two while it is on.
		phos.applyPhosphorColor()
		return
	}
	gpu.u.gradientColors.set1i(gradientColorsUniform())
	gpu.u.baseColor.set3f(float32(style.baseColor[0]), float32(style.baseColor[1]), float32(style.baseColor[2]))
}

// scopeFaceOn reports whether the scope face should be drawn: the CRT look is
// showing, and the operator has not switched the graticule off.
func scopeFaceOn() bool { return phos.crtLook() && scopeGratWanted() }

func scopeGratEl() js.Value { return dom.Doc.Call("getElementById", "scope-grat") }

// scopeGratWanted reads the switch. Absent, the face is on: the graticule is
// what makes a scope trace measurable, so it is the default and the switch is
// there to take it away.
func scopeGratWanted() bool {
	el := scopeGratEl()
	if !el.Truthy() {
		return true
	}
	return el.Get("checked").Bool()
}

// identMatrix is the face-on pose the graticule is drawn under. A package
// variable rather than a literal because mat4ToTyped takes its address.
var identMatrix = mgl32.Ident4()
