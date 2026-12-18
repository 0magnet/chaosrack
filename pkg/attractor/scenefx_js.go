//go:build js && wasm && !canvasonly

package attractor

// A playing scene's frame effects (scenekit.Effects) in the page, as
// pkg/scene draws them in a render: feedback, mirror, then bloom.
//
// Like the water lens, this re-reads the finished frame. The drawn frame is
// copied into a texture and a full-screen quad folds it and keeps the
// brighter of it and the last frame, warped. That result is copied again,
// to be the next frame's last, before the glow is added, so a glow never
// feeds itself. The glow is the frame's bright part at a quarter of its
// size, blurred three times each way and added back.

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// The texture units the effects read from, past the trace's three and the
// water's reflection, so nothing a model left bound is disturbed.
const (
	sceneFXSceneUnit = 4
	sceneFXFrameUnit = 5
	sceneFXGlowUnit  = 6
)

// sceneFXProgram is a compiled program and where its quad and uniforms are.
type sceneFXProgram struct {
	p     js.Value
	aPos  js.Value
	array js.Value // the vertex array drawing the quad through p
	u     map[string]js.Value
}

// sceneEffects is the effects pass and what it keeps between frames.
type sceneEffects struct {
	ready                         bool
	quad                          js.Value
	composite, bright, blur, glow sceneFXProgram
	sceneTex, frameTex            js.Value
	glowTex, glowFB               [2]js.Value
	w, h, gw, gh                  int
	frameKept                     bool // frameTex holds the last frame, for feedback
}

var sceneFX sceneEffects

func newSceneFXProgram(quad js.Value, fs string, uniforms ...string) sceneFXProgram {
	gl := glctx.GL
	p := compileProgram(linedraw.EffectsQuadVertex, fs)
	out := sceneFXProgram{p: p, aPos: gl.Call("getAttribLocation", p, "aPos"), u: map[string]js.Value{}}
	out.array = glctx.VertexArrayCreate()
	gl.Call("bindBuffer", glctx.Types.ArrayBuffer, quad)
	gl.Call("enableVertexAttribArray", out.aPos)
	gl.Call("vertexAttribPointer", out.aPos, 2, glctx.Types.Float, false, 0, 0)
	for _, name := range uniforms {
		out.u[name] = glctx.GL.Call("getUniformLocation", p, name)
	}
	return out
}

func (e *sceneEffects) init() {
	if e.ready {
		return
	}
	gl := glctx.GL
	e.quad = gl.Call("createBuffer")
	gl.Call("bindBuffer", glctx.Types.ArrayBuffer, e.quad)
	gl.Call("bufferData", glctx.Types.ArrayBuffer, glctx.SliceToTypedArray([]float32{-1, -1, 1, -1, -1, 1, 1, 1}), glctx.Types.StaticDraw)
	e.composite = newSceneFXProgram(e.quad, linedraw.EffectsCompositeFragment, "uScene", "uLast", "uRes", "uKeep", "uZoom", "uTurn", "uFold")
	e.bright = newSceneFXProgram(e.quad, linedraw.EffectsBrightFragment, "uFrame", "uTexel")
	e.blur = newSceneFXProgram(e.quad, linedraw.EffectsBlurFragment, "uGlow", "uStep")
	e.glow = newSceneFXProgram(e.quad, linedraw.EffectsAddFragment, "uGlow", "uStrength")
	e.sceneTex, e.frameTex = newClampedTexture(), newClampedTexture()
	for i := range e.glowTex {
		e.glowTex[i] = newClampedTexture()
		e.glowFB[i] = gl.Call("createFramebuffer")
	}
	e.ready = true
}

// resize fits the glow to a w by h frame. A new size has no last frame.
func (e *sceneEffects) resize(w, h int) {
	if w == e.w && h == e.h {
		return
	}
	gl := glctx.GL
	e.w, e.h, e.frameKept = w, h, false
	e.gw, e.gh = linedraw.EffectsGlowSize(w, h)
	tex2D := glctx.Types.Texture2D
	for i := range e.glowTex {
		gl.Call("bindTexture", tex2D, e.glowTex[i])
		gl.Call("texImage2D", tex2D, 0, glctx.Types.RGBA, e.gw, e.gh, 0, glctx.Types.RGBA, glctx.Types.UnsignedByte, nil)
		gl.Call("bindFramebuffer", glctx.Types.Framebuffer, e.glowFB[i])
		gl.Call("framebufferTexture2D", glctx.Types.Framebuffer, glctx.Types.ColorAttachment0, tex2D, e.glowTex[i], 0)
	}
	gl.Call("bindFramebuffer", glctx.Types.Framebuffer, nil)
}

// use makes p the program, its quad bound.
func (e *sceneEffects) use(p sceneFXProgram) {
	gl := glctx.GL
	gl.Call("useProgram", p.p)
	glctx.VertexArrayBind(p.array)
}

// bindTexture binds t on texture unit unit.
func bindTexture(unit int, t js.Value) {
	gl := glctx.GL
	gl.Call("activeTexture", glctx.Types.Texture0.Int()+unit)
	gl.Call("bindTexture", glctx.Types.Texture2D, t)
}

// copyFrame copies the drawn frame into t.
func (e *sceneEffects) copyFrame(unit int, t js.Value) {
	gl := glctx.GL
	bindTexture(unit, t)
	gl.Call("copyTexImage2D", glctx.Types.Texture2D, 0, glctx.Types.RGBA, 0, 0, e.w, e.h, 0)
}

func (e *sceneEffects) quadDraw() {
	glctx.GL.Call("drawArrays", glctx.Types.TriangleStrip, 0, 4)
}

// draw works fx on the frame on the canvas. Nil, or effects that do
// nothing, leaves the frame as it is and forgets the last one.
func (e *sceneEffects) draw(fx *scenekit.Effects) {
	if fx == nil || (fx.Feedback <= 0 && fx.Mirror == "" && fx.Bloom <= 0) {
		e.frameKept = false
		return
	}
	gl := glctx.GL
	e.init()
	e.resize(gpu.width, gpu.height)
	viewport := gl.Call("getParameter", glctx.Types.Viewport)
	blending := gl.Call("isEnabled", glctx.Types.Blend).Bool()
	gl.Call("disable", glctx.Types.DepthTest)
	gl.Call("disable", glctx.Types.Blend)
	gl.Call("viewport", 0, 0, e.w, e.h)

	if fx.Feedback > 0 || fx.Mirror != "" {
		e.copyFrame(sceneFXSceneUnit, e.sceneTex)
		bindTexture(sceneFXFrameUnit, e.frameTex)
		c := e.composite
		e.use(c)
		gl.Call("uniform1i", c.u["uScene"], sceneFXSceneUnit)
		gl.Call("uniform1i", c.u["uLast"], sceneFXFrameUnit)
		m := fx.Mirror
		cu := linedraw.EffectsCompositeOf(fx.Feedback, fx.Zoom, fx.Turn,
			m == scenekit.MirrorX || m == scenekit.MirrorXY, m == scenekit.MirrorY || m == scenekit.MirrorXY, e.frameKept)
		gl.Call("uniform1f", c.u["uKeep"], cu.Keep)
		gl.Call("uniform1f", c.u["uZoom"], cu.Zoom)
		gl.Call("uniform1f", c.u["uTurn"], cu.Turn)
		gl.Call("uniform2f", c.u["uFold"], cu.Fold[0], cu.Fold[1])
		gl.Call("uniform2f", c.u["uRes"], e.w, e.h)
		e.quadDraw()
	}
	if fx.Feedback > 0 || fx.Bloom > 0 {
		e.copyFrame(sceneFXFrameUnit, e.frameTex)
	}
	e.frameKept = fx.Feedback > 0
	if fx.Bloom > 0 {
		e.drawGlow(fx.Bloom)
	}

	gl.Call("viewport", viewport.Index(0), viewport.Index(1), viewport.Index(2), viewport.Index(3))
	if blending {
		gl.Call("enable", glctx.Types.Blend)
	}
	gl.Call("activeTexture", glctx.Types.Texture0)
}

// drawGlow adds the blurred bright part of frameTex over the canvas.
func (e *sceneEffects) drawGlow(strength float64) {
	gl := glctx.GL
	fb := glctx.Types.Framebuffer
	gl.Call("viewport", 0, 0, e.gw, e.gh)
	gl.Call("bindFramebuffer", fb, e.glowFB[0])
	bindTexture(sceneFXFrameUnit, e.frameTex)
	e.use(e.bright)
	gl.Call("uniform1i", e.bright.u["uFrame"], sceneFXFrameUnit)
	gl.Call("uniform2f", e.bright.u["uTexel"], 1/float64(e.w), 1/float64(e.h))
	e.quadDraw()
	e.use(e.blur)
	gl.Call("uniform1i", e.blur.u["uGlow"], sceneFXGlowUnit)
	for range linedraw.EffectsBlurRounds {
		for i, step := range [2][2]float64{{1 / float64(e.gw), 0}, {0, 1 / float64(e.gh)}} {
			gl.Call("bindFramebuffer", fb, e.glowFB[1-i])
			bindTexture(sceneFXGlowUnit, e.glowTex[i])
			gl.Call("uniform2f", e.blur.u["uStep"], step[0], step[1])
			e.quadDraw()
		}
	}
	gl.Call("bindFramebuffer", fb, nil)
	gl.Call("viewport", 0, 0, e.w, e.h)
	gl.Call("enable", glctx.Types.Blend)
	var was [4]js.Value
	for i, p := range []string{"BLEND_SRC_RGB", "BLEND_DST_RGB", "BLEND_SRC_ALPHA", "BLEND_DST_ALPHA"} {
		was[i] = gl.Call("getParameter", gl.Get(p))
	}
	gl.Call("blendFunc", glctx.Types.One, glctx.Types.One)
	bindTexture(sceneFXGlowUnit, e.glowTex[0])
	e.use(e.glow)
	gl.Call("uniform1i", e.glow.u["uGlow"], sceneFXGlowUnit)
	gl.Call("uniform1f", e.glow.u["uStrength"], strength)
	e.quadDraw()
	gl.Call("blendFuncSeparate", was[0], was[1], was[2], was[3])
	gl.Call("disable", glctx.Types.Blend)
}
