//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// portholeFragment is PortholeColor over the viewport. uMask has the front in red and the
// back in green, pixel for pixel, and the video is read as the trace's shader reads it.
const portholeFragment = `#version 300 es
precision highp float;
uniform sampler2D uMask;
uniform sampler2D uVideo;
uniform vec3 uMap;
uniform vec3 uShift;
uniform float uWhole; // 1 is black where nothing is lit, and 0 what was there
out vec4 fragColor;
void main() {
	vec2 lit = texelFetch(uMask, ivec2(gl_FragCoord.xy), 0).rg;
	vec3 video = texture(uVideo, fract(gl_FragCoord.xy * uMap.xy + uShift.xy)).rgb;
	float back = lit.g * (1.0 - lit.r);
	fragColor = vec4(video * lit.r + (1.0 - video) * back, max(max(lit.r, back), uWhole));
}
`

// portholeRack draws it, and keeps the one of a model that is not inside another.
type portholeRack struct {
	masking bool // the trace draws where it is, and no colors
	prog    js.Value
	vao     js.Value
	u       struct{ mask, video, at, shift, whole js.Value }
	kept    insideCorner
	under   insideCorner
	of      string
}

var porthole portholeRack

// backNegativeRack is SRC's N: the half of the model turned away has its colors inverted.
type backNegativeRack struct{ sw js.Value }

var backNegative backNegativeRack

const backNegativeSwitch = "back-negative-sw"

func (b *backNegativeRack) uniform() int {
	if insideColored() != insides.drawing {
		return 0 // it is the other one's
	}
	if !b.sw.Truthy() {
		b.sw = dom.Doc.Call("getElementById", backNegativeSwitch)
	}
	if b.sw.Truthy() && b.sw.Get("checked").Bool() {
		return 1
	}
	return 0
}

func persistsInside() bool { return PersistsInside(run.selectedMode, insides.on) }

// persistsTrail reports whether TRAIL's persist keeps what is on the screen.
func persistsTrail() bool { return style.persistTrail && !persistsInside() && !reveals.ofScene() }

// persistKeep is how much of the last frame a picture keeps now.
func persistKeep() float32 {
	if !persistsInside() {
		return 0
	}
	return float32(PersistKeep(checkedOn("persist-trail"), mpersist.model, mpersist.life, 1./60))
}

// mask has the lines drawn until the returned function light where they are, and nothing
// go dark that was lit.
func (p *portholeRack) mask() func() {
	gl := glctx.GL
	p.masking = true
	gl.Call("enable", glctx.Types.Blend)
	gl.Call("blendEquation", gl.Get("MAX"))
	gl.Call("disable", glctx.Types.DepthTest)
	return func() {
		p.masking = false
		gl.Call("blendEquation", glctx.Types.FuncAdd)
		gl.Call("disable", glctx.Types.Blend)
	}
}

// draw draws the video on camUnit, wide by high, over the viewport where mask is lit, as
// large and as far to the side as period and move say.
func (p *portholeRack) draw(mask js.Value, wide, high int, period, move float32) {
	gl, t := glctx.GL, &glctx.Types
	if !p.prog.Truthy() {
		p.prog, p.vao = compileProgram(webcamBackdropVertex, portholeFragment), glctx.VertexArrayCreate()
		for name, at := range map[string]*js.Value{"uMask": &p.u.mask, "uVideo": &p.u.video, "uMap": &p.u.at, "uShift": &p.u.shift, "uWhole": &p.u.whole} {
			*at = gl.Call("getUniformLocation", p.prog, name)
		}
	}
	at, shift := pictureMap(wide, high, false, period, move)
	gl.Call("useProgram", p.prog)
	glctx.VertexArrayBind(p.vao)
	gl.Call("activeTexture", t.Texture0)
	gl.Call("bindTexture", t.Texture2D, mask)
	gl.Call("uniform1i", p.u.mask, 0)
	gl.Call("uniform1i", p.u.video, camUnit)
	gl.Call("uniform3f", p.u.at, at[0], at[1], at[2])
	gl.Call("uniform3f", p.u.shift, shift[0], shift[1], shift[2])
	gl.Call("uniform1f", p.u.whole, map[bool]int{true: 1}[insides.drawing])
	gl.Call("disable", t.DepthTest)
	gl.Call("drawArrays", t.Triangles, 0, 3)
	glctx.VertexArrayBind(js.Null())
	gl.Call("useProgram", gpu.program)
}

// portholeDraw draws the one of the model inside, each of the Video Cube's cameras with
// the whole video.
func (n *insideRack) portholeDraw(wide, high int) {
	w, h := videoChannels.colorBind()
	if w == 0 || h == 0 {
		return
	}
	if n.glowOf.shows != VideoCubeCameras {
		setViewport([4]int{0, 0, wide, high})
		porthole.draw(n.glow.texture, w, h, style.gradientFreq, gradientShift)
	} else {
		for face := range VideoCubeSides {
			column, row := VideoCubeTile(face)
			x, y := column*wide/3, (1-row)*high/2
			setViewport([4]int{x, y, (column+1)*wide/3 - x, (2-row)*high/2 - y})
			porthole.draw(n.glow.texture, w, h, style.gradientFreq, gradientShift)
		}
	}
	setViewport([4]int{0, 0, gpu.width, gpu.height})
}

// begin has what is drawn until the returned function open the porthole of the model on
// the screen, over what was there, with TRAIL on persist. Otherwise it does nothing.
func (p *portholeRack) begin() func() {
	if reveals.ofScene() {
		p.of = ""
		return reveals.begin()
	}
	if !style.persistTrail || !PortholeOpen(style.gradientSource) || phos.active() || len(viewRects()) != 1 ||
		InsideContains(run.selectedMode, spect.fill, rutt.knob) || !cam.ready() {
		p.of = ""
		return func() {}
	}
	gl, t := glctx.GL, &glctx.Types
	wide, high := gpu.width, gpu.height
	if p.of == "" && !bgVisualActive() {
		gl.Call("clear", t.ColorDepthBufferBit) // what was kept of other colors
	}
	p.under.keep(wide, high)
	gl.Call("clearColor", 0, 0, 0, 1)
	gl.Call("clear", t.ColorDepthBufferBit)
	gl.Call("clearColor", style.bgColor[0], style.bgColor[1], style.bgColor[2], 0)
	if p.of == run.selectedMode && p.kept.wide == wide && p.kept.high == high {
		p.kept.draw()
	}
	p.of = run.selectedMode
	unmask := p.mask()
	return func() {
		unmask()
		p.kept.keep(wide, high)
		p.under.draw()
		if cam.traceBind() {
			w, h := cam.size()
			gl.Call("enable", t.Blend)
			gl.Call("blendFunc", t.One, t.OneMinusSrcAlpha)
			p.draw(p.kept.texture, w, h, 1, 0) // PERIOD has no say in it there
			gl.Call("blendFunc", t.SrcAlpha, t.OneMinusSrcAlpha)
			gl.Call("disable", t.Blend)
		}
		gl.Call("enable", t.DepthTest)
	}
}
