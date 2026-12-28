//go:build js && wasm && !canvasonly

package attractor

// A playing scene's transition in the page (scene.TransitionTracker), as
// pkg/transition's Blend draws it in a render.
//
// When the shown model changes, the canvas still holds the last finished
// frame, as the context preserves its drawing buffer, so that frame is
// copied into a texture before the rack switches. Each frame until the
// transition is over, the new frame is copied too, and one quad gives the
// old picture up over it. It works with no effects on, and it draws after
// them, so it gives up the picture as it was seen.

import (
	"slices"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenemask"
)

// The texture units the transition reads from. They are the effects'
// units, free again once the effects have drawn.
const (
	sceneTransitionOldUnit = sceneFXSceneUnit
	sceneTransitionNewUnit = sceneFXFrameUnit
	// The slit scan's columns and a mask's image.
	sceneTransitionScanUnit  = sceneFXGlowUnit
	sceneTransitionImageUnit = 7
)

// sceneTransitionPass is the transition playing in the page and what it
// keeps.
type sceneTransitionPass struct {
	ready          bool
	prog           sceneFXProgram
	oldTex, newTex js.Value
	// scanTex holds the slit scan's columns, scanned of them from the
	// left, and imageTex the mask image imageOf was uploaded from.
	scanTex, imageTex js.Value
	scanned           int
	imageOf           *scenemask.Image
	held              bool // oldTex holds the picture from before the switch
	step              scene.TransitionStep
	// startAt is the audio context time a timed transition started at,
	// and playlist says it is a playlist's crossfade.
	playlist bool
	startAt  float64
	// over is that newTex has the frame the canvas has the transition over.
	over bool
}

var sceneTransition sceneTransitionPass

func (p *sceneTransitionPass) init() {
	if p.ready {
		return
	}
	sceneFX.init()
	p.prog = newSceneFXProgram(sceneFX.quad, linedraw.TransitionFragment, append(slices.Clone(linedraw.TransitionSamplers), linedraw.TransitionUniformNames...)...)
	p.oldTex, p.newTex, p.scanTex, p.imageTex = newClampedTexture(), newClampedTexture(), newClampedTexture(), newClampedTexture()
	p.ready = true
}

// copyCanvas copies the canvas as it stands into t.
func (p *sceneTransitionPass) copyCanvas(unit int, t js.Value) {
	gl := glctx.GL
	fb := gl.Call("getParameter", gl.Get("FRAMEBUFFER_BINDING"))
	gl.Call("bindFramebuffer", glctx.Types.Framebuffer, nil)
	bindTexture(unit, t)
	gl.Call("copyTexImage2D", glctx.Types.Texture2D, 0, glctx.Types.RGBA, 0, 0, gpu.width, gpu.height, 0)
	gl.Call("bindFramebuffer", glctx.Types.Framebuffer, fb)
	gl.Call("activeTexture", glctx.Types.Texture0)
}

// follow takes the tracker's step for the moment now heard, at is the
// context time its sound plays at. A step that starts keeps the canvas,
// so call it before the rack is switched. A playlist's crossfade plays on
// through steps with no transition.
func (p *sceneTransitionPass) follow(step scene.TransitionStep, at float64) {
	if step.Kind == "" || step.Kind == scenekit.TransitionMorph {
		if !p.playlist {
			p.stop()
		}
		return
	}
	if step.Start {
		p.begin(step, at, false)
	}
	if p.held && !p.playlist {
		p.step = step
	}
}

// followPlaylist starts the picture of a playlist's crossfade, step, heard
// from context time at.
func (p *sceneTransitionPass) followPlaylist(step scene.TransitionStep, at float64) {
	p.begin(step, at, true)
}

// begin keeps the canvas as the picture step gives up from context time
// at.
func (p *sceneTransitionPass) begin(step scene.TransitionStep, at float64, playlist bool) {
	if !gpu.ready {
		return
	}
	p.init()
	p.copyCanvas(sceneTransitionOldUnit, p.oldTex)
	p.held, p.step, p.startAt, p.playlist = true, step, at, playlist
	p.scanned = 0
	gl := glctx.GL
	bindTexture(sceneTransitionScanUnit, p.scanTex)
	gl.Call("texImage2D", glctx.Types.Texture2D, 0, glctx.Types.RGBA, gpu.width, gpu.height, 0, glctx.Types.RGBA, glctx.Types.UnsignedByte, nil)
	gl.Call("activeTexture", glctx.Types.Texture0)
}

// stop ends the transition playing.
func (p *sceneTransitionPass) stop() {
	p.step, p.held, p.playlist = scene.TransitionStep{}, false, false
}

// progress is how far along the transition is at context time now: by
// the clock for a timed one, so it moves every frame, and by the old
// layer's fade for a LayerFade.
func (p *sceneTransitionPass) progress(now float64) float64 {
	if p.step.LayerFade || p.step.Seconds <= 0 {
		return p.step.Progress
	}
	return (now - p.startAt) / p.step.Seconds
}

// draw lays the transition over the frame on the canvas, at context time
// now.
func (p *sceneTransitionPass) draw(now float64) {
	if !p.held || p.step.Kind == "" {
		return
	}
	f := p.progress(now)
	if f >= 1 {
		p.stop()
		return
	}
	p.copyCanvas(sceneTransitionNewUnit, p.newTex)
	p.over = true
	step := p.step
	step.Progress = f
	if step.Kind == scenekit.TransitionCut {
		// A playlist cuts at the middle of its crossfade, as render's set does.
		step.Progress = 0
		if f >= 0.5 {
			step.Progress = 1
		}
	}
	p.lay(step)
}

// newShow has the canvas be as it was before the last draw.
func (p *sceneTransitionPass) newShow() {
	p.lay(scene.TransitionStep{Kind: scenekit.TransitionCut, Progress: 1})
}

// lay draws step between oldTex and newTex over the whole canvas.
func (p *sceneTransitionPass) lay(step scene.TransitionStep) {
	gl := glctx.GL
	viewport := gl.Call("getParameter", glctx.Types.Viewport)
	blending := gl.Call("isEnabled", glctx.Types.Blend).Bool()
	gl.Call("disable", glctx.Types.DepthTest)
	gl.Call("disable", glctx.Types.Blend)
	gl.Call("viewport", 0, 0, gpu.width, gpu.height)
	bindTexture(sceneTransitionNewUnit, p.newTex)
	bindTexture(sceneTransitionOldUnit, p.oldTex)
	sceneFX.use(p.prog)
	gl.Call("uniform1i", p.prog.u["uOld"], sceneTransitionOldUnit)
	gl.Call("uniform1i", p.prog.u["uNew"], sceneTransitionNewUnit)
	w, h := gpu.width, gpu.height
	u := scene.TransitionUniforms(step, w, h)
	gl.Call("uniform1i", p.prog.u["uKind"], u.Kind)
	gl.Call("uniform1f", p.prog.u["uMix"], u.Mix)
	gl.Call("uniform3f", p.prog.u["uColor"], u.Color[0], u.Color[1], u.Color[2])
	gl.Call("uniform1f", p.prog.u["uZoom"], u.Zoom)
	gl.Call("uniform2f", p.prog.u["uRes"], w, h)
	gl.Call("uniform2f", p.prog.u["uDir"], u.Dir[0], u.Dir[1])
	gl.Call("uniform1f", p.prog.u["uEdge"], u.Edge)
	gl.Call("uniform1f", p.prog.u["uSoft"], u.Soft)
	gl.Call("uniform1f", p.prog.u["uBlock"], u.Block)
	gl.Call("uniform1f", p.prog.u["uAmp"], u.Amp)
	gl.Call("uniform1f", p.prog.u["uWave"], u.Wave)
	gl.Call("uniform1f", p.prog.u["uPhase"], u.Phase)
	gl.Call("uniform1i", p.prog.u["uStep"], u.Step)
	gl.Call("uniform1i", p.prog.u["uScan"], sceneTransitionScanUnit)
	gl.Call("uniform1i", p.prog.u["uMaskImage"], sceneTransitionImageUnit)
	u.Mask.Set(scenemask.UniformSetter{
		Int:    func(name string, v int32) { gl.Call("uniform1i", p.prog.u[name], v) },
		Float:  func(name string, v float32) { gl.Call("uniform1f", p.prog.u[name], v) },
		Float2: func(name string, a, b float32) { gl.Call("uniform2f", p.prog.u[name], a, b) },
	}, u.MaskThreshold)
	p.extrasBind(u, step.MaskImage)
	sceneFX.quadDraw()
	gl.Call("viewport", viewport.Index(0), viewport.Index(1), viewport.Index(2), viewport.Index(3))
	if blending {
		gl.Call("enable", glctx.Types.Blend)
	}
	gl.Call("activeTexture", glctx.Types.Texture0)
}

// extrasBind binds what a slit scan and a mask read: the columns the slit
// passed since the last frame copied from the canvas into the scan, and
// img, an image mask's picture, uploaded when it changes.
func (p *sceneTransitionPass) extrasBind(u linedraw.TransitionUniforms, img *scenemask.Image) {
	gl := glctx.GL
	if u.Kind == linedraw.TransitionKindSlitscan {
		upTo := min(int(float64(u.Edge)+0.5), gpu.width)
		if upTo > p.scanned {
			fb := gl.Call("getParameter", gl.Get("FRAMEBUFFER_BINDING"))
			gl.Call("bindFramebuffer", glctx.Types.Framebuffer, nil)
			bindTexture(sceneTransitionScanUnit, p.scanTex)
			gl.Call("copyTexSubImage2D", glctx.Types.Texture2D, 0, p.scanned, 0, p.scanned, 0, upTo-p.scanned, gpu.height)
			gl.Call("bindFramebuffer", glctx.Types.Framebuffer, fb)
			p.scanned = upTo
		}
	}
	bindTexture(sceneTransitionScanUnit, p.scanTex)
	bindTexture(sceneTransitionImageUnit, p.imageTex)
	if img != nil && img != p.imageOf {
		p.imageOf = img
		gl.Call("texImage2D", glctx.Types.Texture2D, 0, glctx.Types.RGBA, img.W, img.H, 0, glctx.Types.RGBA, glctx.Types.UnsignedByte, glctx.SliceToTypedArray(img.RGBA()))
	}
	gl.Call("activeTexture", glctx.Types.Texture0)
}
