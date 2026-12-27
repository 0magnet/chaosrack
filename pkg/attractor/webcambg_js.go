//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// BEHIND's video, and the Video model filling the screen: the picture over the
// stage, cut to the stage's shape rather than stretched, as a camera's view is
// shown.

const webcamBackdropVertex = `#version 300 es
out vec2 vUV;
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	vUV = p;
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

const webcamBackdropFragment = `#version 300 es
precision mediump float;
uniform sampler2D uCam;
uniform vec2 uScale;
uniform bool uHoles;
// The stage, the part of the canvas the panel leaves: its corner and size.
uniform vec4 uStage;
in vec2 vUV;
out vec4 fragColor;
void main() {
	vec2 st = (vUV - uStage.xy) / uStage.zw;
	fragColor = texture(uCam, 0.5 + (st - 0.5) * uScale);
	if (!uHoles) fragColor.a = 1.0;
}
`

// webcamBackdrop is the program the picture is drawn over the stage with.
type webcamBackdrop struct {
	prog, vao, uCam, uScale, uStage, uHoles js.Value
}

// drawBehind draws the camera over the canvas, if there is a picture.
func (c *webcam) drawBehind() {
	tex, ok := c.texture()
	if !ok {
		c.offSay("BEHIND")
		return
	}
	glctx.GL.Call("disable", glctx.Types.DepthTest)
	w, h := c.size()
	c.coverDraw(tex, w, h, pictures.keyed())
}

// coverDraw draws tex, a w by h picture, over the stage, or over the Grid's cell
// that is being drawn.
func (c *webcam) coverDraw(tex js.Value, w, h int, holes bool) {
	b := &c.bg
	gl := glctx.GL
	if !b.prog.Truthy() {
		b.prog = compileProgram(webcamBackdropVertex, webcamBackdropFragment)
		b.vao = glctx.VertexArrayCreate()
		b.uCam = gl.Call("getUniformLocation", b.prog, "uCam")
		b.uScale = gl.Call("getUniformLocation", b.prog, "uScale")
		b.uStage = gl.Call("getUniformLocation", b.prog, "uStage")
		b.uHoles = gl.Call("getUniformLocation", b.prog, "uHoles")
	}
	x0, y0, x1, y1, aspect := stage.x0, stage.y0, stage.x1, stage.y1, stageAspect(gpu.width, gpu.height)
	if viewPass >= 0 && !grid.overlay {
		x0, y0, x1, y1, aspect = 0, 0, 1, 1, float32(gpu.vpW)/float32(max(gpu.vpH, 1))
	}
	sx, sy := videoin.CoverScale(float32(w)/float32(max(h, 1)), aspect)
	gl.Call("useProgram", b.prog)
	glctx.VertexArrayBind(b.vao)
	gl.Call("activeTexture", glctx.Types.Texture0)
	gl.Call("bindTexture", glctx.Types.Texture2D, tex)
	gl.Call("uniform1i", b.uCam, 0)
	gl.Call("uniform2f", b.uScale, sx, sy)
	gl.Call("uniform4f", b.uStage, x0, 1-y1, x1-x0, y1-y0)
	gl.Call("uniform1i", b.uHoles, holes)
	holesBlend(holes, func() { gl.Call("drawArrays", glctx.Types.Triangles, 0, 3) })
	glctx.VertexArrayBind(js.Null())
	gl.Call("useProgram", gpu.program)
}
