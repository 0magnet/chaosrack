//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"

	"github.com/go-gl/mathgl/mgl32"
)

const autoRotYDelta = AutoRotY

// setAutoRotate turns the gentle auto-spin on or off. It sets a flag and the
// switch, and nothing else: the contribution itself is added to the Y rate in
// the render loop (see render.go), NOT written into the Y rate slider.
//
// It used to add and remove autoRotYDelta from that slider, which made the
// switch and the rate two representations of one thing. Every path that
// touched either had to keep them in step and they came apart repeatedly —
// most visibly through the permalink, which serializes ar and ry as
// independent fields.
func setAutoRotate(on bool) {
	view.ctl.autoRotate = on
	if el := dom.Doc.Call("getElementById", "auto-rotate"); el.Truthy() {
		el.Set("checked", on)
	}
}

// clearAutoRotateFlag marks auto-rotate off. Kept as its own name because the
// callers that use it (grabbing the Y knob, resetting Y, the spectrogram
// camera) mean "the user has taken the spin into their own hands", which reads
// differently from flipping the switch even though it now does the same thing.
func clearAutoRotateFlag() { setAutoRotate(false) }

// normalizeOrientation resets the current model to the default identity
// pose and zeroes the per-axis spin rates, so it faces the camera head-on.
func normalizeOrientation() { setPose([3]float32{}) }

// setPose puts the model at the X→Y→Z euler pose p, with no drag and no
// spin: the rate knobs zeroed and auto-rotate off.
func setPose(p [3]float32) {
	view.angleX, view.angleY, view.angleZ = p[0], p[1], p[2]
	view.ball.orient = mgl32.Ident4()
	zeroRotationSliders()
	clearAutoRotateFlag()
	view.rebuildModelMatrix()
	rotKnobs.update()
	view.updateModelMatrix()
}

// randomizeOrientation gives the model a fresh random starting pose
// and a small random rotation rate on each of X/Y/Z. Called on Run()
// startup and from Reset All so the user gets a varied view each
// time instead of always starting at the identity-matrix pose. Only the
// pose is randomized — NOT the X/Y/Z spin-rate sliders. Setting random
// rates made the model spin perpetually and, because the sliders show one
// decimal, it was easy to leave a hidden nonzero rate that kept it turning
// even with auto-rotate off. Spin now comes only from auto-rotate or an
// explicit slider, so unchecking auto-rotate (with the sliders at 0)
// fully stops it.
func randomizeOrientation() {
	mathJS := js.Global().Get("Math")
	randSym := func() float32 { return float32(mathJS.Call("random").Float()*2 - 1) }

	view.angleX = wrapTwoPi(randSym() * float32(math.Pi))
	view.angleY = wrapTwoPi(randSym() * float32(math.Pi))
	view.angleZ = wrapTwoPi(randSym() * float32(math.Pi))
	view.rebuildModelMatrix()

	// Ensure the spin-rate sliders (and their cache) are zeroed.
	zeroRotationSliders()
	rotKnobs.update()
}

// timebaseCorrect is the Timing module's TBC switch: whether the pose is
// advanced by frameScale, at a rate per second, or by the bare step per
// frame. On by default. Off, a late frame is a slower frame and a faster
// display a faster spin, as the rack behaved before the correction; which
// is wanted depends on what is being watched — a steady angular velocity,
// or every frame advanced alike.
var timebaseCorrect = true

// viewSquare reports whether the model is held square to the screen: no
// pose, no spin, no auto-rotate. The Turtle's body is simulated in the plane
// of the screen, so with Physics on it has to be (turtle.go).
func viewSquare() bool {
	return view.angleX == 0 && view.angleY == 0 && view.angleZ == 0 &&
		view.ball.orient == mgl32.Ident4() &&
		view.ctl.spinX == 0 && view.ctl.spinY == 0 && view.ctl.spinZ == 0 && !view.ctl.autoRotate
}

// faceFlatModel puts a plane figure (isFlatScope, and the Poincaré section
// in its flat and map views) face-on and still as it is chosen. Edge-on a
// plane is a line, and turned past edge-on it is seen from behind: the Scope
// Clock read a quarter turn off and then ran backwards while the spin another
// model left kept turning it. Only on entry, so a drag, the angle knobs or
// the rate knobs may turn it after (docs/controls.md).
func faceFlatModel(mode string) {
	if flatNow(mode) {
		opening.stilled = opening.stilled || view.ctl.autoRotate
		normalizeOrientation()
		if p, posed := OpeningPose(mode, openingFlat(mode)); posed && !opening.off {
			setPose([3]float32{wrapTwoPi(float32(p[0])), wrapTwoPi(float32(p[1])), wrapTwoPi(float32(p[2]))})
		}
	}
}

// opensStill reports whether mode comes up face-on with auto-rotate off.
func opensStill(mode string) bool { return isTexturePlane(mode) || flatNow(mode) }

// flatNow reports whether mode draws a plane figure as its knobs stand.
func flatNow(mode string) bool {
	return isFlatScope(mode) || !opening.off && OpeningStill(mode, openingFlat(mode)) || (mode == "poincare" && sect.View() != sectViewPlane)
}
