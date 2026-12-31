//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/go-gl/mathgl/mgl32"
)

// The page's half of ruttbehind.go. The lines are the model's own (ruttetra_js.go),
// through a trace program of their own, so the model in front finds its buffers,
// uniforms and vertex arrays as it left them.

// ruttBackdrop is what they are drawn with.
type ruttBackdrop struct {
	gpu    renderer
	pal    paletteTex
	colors audioColor
}

var ruttBehind = ruttBackdrop{
	gpu: renderer{stride: 4, staticDirty: true}, pal: paletteTex{built: -1}, colors: audioColor{AudioColor: NewAudioColor()},
}

// ruttBehindNow reports whether they are behind the model that is on.
func ruttBehindNow() bool {
	return bgVisual == modelRuttEtra.Key && bgVisualActive()
}

// ruttBehindColors are RuttBehindColors as the rack is set.
func ruttBehindColors() (lines LayerPalette, within *LayerPalette) {
	p, inside := back.pal, ""
	if back.editing {
		p = currentPalette()
	}
	if insides.on {
		inside = insides.model
	}
	return RuttBehindColors(p, inside, rutt.knob)
}

// draw paints them over the stage.
func (b *ruttBackdrop) draw() {
	if !gpu.ready {
		return
	}
	lines, _ := ruttBehindColors()
	defer b.swapIn(lines)()

	gl, t := glctx.GL, &glctx.Types
	gl.Call("enable", t.DepthTest)
	gl.Call("clear", t.DepthBufferBit)
	gpu.ownColors = false
	setTraceUniforms(false)
	b.view(rutt.lines.Aspect)
	shaped := rutt.lines.Aspect
	rutt.draw()
	if rutt.lines.Aspect != shaped { // of another picture: right the next time it is drawn
		b.view(rutt.lines.Aspect)
	}
	gl.Call("disable", t.DepthTest)
}

// swapIn puts the backdrop's pipeline and colors in for the model's, and returns what
// puts the model's back.
func (b *ruttBackdrop) swapIn(lines LayerPalette) (undo func()) {
	gpuWas, palWas, colorsWas := gpu, pal, acolor
	simWas, styleWas, phosWas, passWas, tintWas := sim, style, phos.index, viewPass, passTint
	shiftWas, driftWas, pointsWas := gradientShift, paletteDrift.phase, pointCount
	dutyWas, countWas := dashDuty, dashCount

	gpu, pal, acolor = b.gpu, b.pal, b.colors
	rutt.behind = true
	phos.index, viewPass, passTint = 0, -1, nil
	paletteDrift.phase, pointCount = 0, 0
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	style.gradientReverse, style.gradientPhase, style.trailModFrac = false, 0, 1
	lines.install()
	if !gpu.ready {
		gpu.width, gpu.height = gpuWas.width, gpuWas.height
		gpu.vbuf, gpu.ibuf = glctx.GL.Call("createBuffer"), glctx.GL.Call("createBuffer")
		gpu.vertRoomMake(4) // for a frame of no lines, which may be the first
		gpu.setupShaders()
		glctx.GL.Call("clearColor", style.bgColor[0], style.bgColor[1], style.bgColor[2], 0) // as it was
	}
	gpu.width, gpu.height, gpu.vpW, gpu.vpH = gpuWas.width, gpuWas.height, gpuWas.width, gpuWas.height
	glctx.GL.Call("useProgram", gpu.program)
	if gpu.lineWidth != gpuWas.lineWidth {
		gpu.lineWidthSet(gpuWas.lineWidth)
	}
	uploadSwatches()
	return func() {
		b.gpu, b.pal, b.colors = gpu, pal, acolor
		gpu, pal, acolor = gpuWas, palWas, colorsWas
		rutt.behind = false
		sim, style, phos.index, viewPass, passTint = simWas, styleWas, phosWas, passWas, tintWas
		gradientShift, paletteDrift.phase, pointCount = shiftWas, driftWas, pointsWas
		dashDuty, dashCount = dutyWas, countWas
		glctx.GL.Call("useProgram", gpu.program)
		gpu.bindTraceArray()
		pal.bindAgain()
	}
}

// view has the program see them from where the backdrop is seen, whatever the camera does.
func (b *ruttBackdrop) view(aspect float32) {
	v := RuttBehindViewOf(float64(aspect), float64(stageAspect(gpu.width, gpu.height)), float64(rutt.dispF), RuttListens(rutt.knob))
	turn, size := TurnOf(v.Pose), RuttBehindEye/v.Dist
	model := mgl32.Ident4()
	for i := range 3 {
		for j := range 3 {
			model.Set(i, j, float32(turn[i][j]*size))
		}
	}
	model = model.Mul4(mgl32.Translate3D(float32(-v.Mid[0]), float32(-v.Mid[1]), float32(-v.Mid[2])))
	eye := mgl32.Translate3D(0, 0, -RuttBehindEye)
	gpu.proj = stageProjection(gpu.width, gpu.height)
	gl := glctx.GL
	gl.Call("uniformMatrix4fv", gpu.u.model, false, texp.mat4ToTyped(&model))
	gl.Call("uniformMatrix4fv", gpu.u.view, false, texp.mat4ToTyped(&eye))
	gl.Call("uniformMatrix4fv", gpu.u.proj, false, texp.mat4ToTyped(&gpu.proj))
}

// bindAgain binds the colormap that is in the texture, for a draw of a frame again.
func (p *paletteTex) bindAgain() {
	if p.built < 0 {
		return
	}
	gl, t := glctx.GL, &glctx.Types
	gl.Call("activeTexture", t.Texture0.Int()+paletteUnit)
	gl.Call("bindTexture", t.Texture2D, p.texture)
	gl.Call("activeTexture", t.Texture0)
}
