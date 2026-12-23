//go:build js && wasm && !canvasonly

package attractor

import "syscall/js"

// The camera is fitted to a model when it is chosen, to the figure it draws
// then. A parameter moved afterwards can grow the figure far past that fit:
// Lorenz chosen at ρ 22, below its threshold, draws its trail collapsed onto
// a fixed point, the fit is to almost nothing, and turning ρ to 28 then
// showed a few strands of the butterfly across the whole screen. So a moved
// parameter asks for one look at the fit a little later, once the figure has
// grown back, and the camera is fitted again if the figure outgrew it.

// fitRecheckMS is how long after a parameter moves the fit is looked at: time
// for the trail to grow back after the restart a moved parameter makes.
const fitRecheckMS = 1200

// fitRecheck is the look at the fit that is waiting, if one is.
var fitRecheck struct {
	pending bool
	again   bool // a parameter has moved since it was asked for
	grown   fitGrown
	fn      js.Func
}

// fitRecheckArm asks for a look at the fit fitRecheckMS from now, or for one
// more after the one already waiting: a scene's glide moves a parameter every
// frame, and gets one look every fitRecheckMS while it runs.
func fitRecheckArm() {
	if !isAttractorMode(run.selectedMode) {
		return
	}
	if fitRecheck.pending {
		fitRecheck.again = true
		return
	}
	if fitRecheck.fn.IsUndefined() {
		fitRecheck.fn = js.FuncOf(func(js.Value, []js.Value) any {
			fitRecheck.pending = false
			fitRecheckRun()
			if fitRecheck.again {
				fitRecheck.again = false
				fitRecheckArm()
			}
			return nil
		})
	}
	fitRecheck.pending = true
	js.Global().Call("setTimeout", fitRecheck.fn, fitRecheckMS)
}

// fitRecheckRun fits the camera again if the figure outgrew its fit, or came
// back from having done so (fitGrown).
func fitRecheckRun() {
	if !isAttractorMode(run.selectedMode) || isTexturePlane(run.selectedMode) {
		return
	}
	if to := fitRecheck.grown.next(vertsExtent(), view.fitExtent, view.ctl.zoom); to > 0 {
		view.fitTo(to)
	}
}

// vertsExtent is how far the figure last uploaded reaches from the origin,
// in any coordinate.
func vertsExtent() float32 {
	maxAbs := float32(0)
	for _, v := range gpu.verts {
		if v < 0 {
			v = -v
		}
		maxAbs = max(maxAbs, v)
	}
	return maxAbs
}

// figureReach is how far the figure on screen reaches, as the camera is
// fitted to it.
func figureReach() float32 {
	if reach := soundReach(run.selectedMode); reach > 0 {
		return reach
	}
	if m := lineModels[run.selectedMode]; m != nil {
		return m.reach()
	}
	return vertsExtent()
}
