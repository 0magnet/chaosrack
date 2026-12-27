//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
)

// The Video model on the page (videoplane.go): the texture that BEHIND and SKIN
// show, on a plane of the picture's own shape. Nothing is read back from it.

// videoPlaneModel is the plane, and half the sides it was last made with.
type videoPlaneModel struct {
	plane, buffer js.Value
	halfW, halfH  float64
}

var videoPlane videoPlaneModel

// videoPlaneOutline is the box's corners, for the view to be fitted to.
var videoPlaneOutline = [][3]float64{
	{-VideoPlaneHalfW, -VideoPlaneHalfH, 0}, {VideoPlaneHalfW, -VideoPlaneHalfH, 0},
	{-VideoPlaneHalfW, VideoPlaneHalfH, 0}, {VideoPlaneHalfW, VideoPlaneHalfH, 0},
}

func (v *videoPlaneModel) generate() {
	tex, live := cam.texture()
	w, h := cam.size()
	if !live {
		cam.offSay("Video")
		tex = cam.testTexture()
		w, h = cam.test.W, cam.test.H
	}
	keyed := live && pictures.keyed()
	if spect.fill {
		cam.coverDraw(tex, w, h, keyed)
		return
	}
	v.shape(VideoPlaneHalves(w, h))
	texp.holesDraw(keyed, func() {
		texp.useTexProgram()
		texp.drawTexQuad(v.plane, tex, 0)
	})
}

// shape makes the plane, or makes it anew when the picture is of another shape.
func (v *videoPlaneModel) shape(halfW, halfH float64) {
	if v.plane.Truthy() && halfW == v.halfW && halfH == v.halfH {
		return
	}
	v.halfW, v.halfH = halfW, halfH
	if !v.plane.Truthy() {
		v.plane = glctx.VertexArrayCreate()
		v.buffer = glctx.GL.Call("createBuffer")
		glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, v.buffer)
		texp.pointAttributes()
	}
	x, y := float32(halfW), float32(halfH)
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, v.buffer)
	glctx.GL.Call("bufferData", glctx.Types.ArrayBuffer, glctx.SliceToTypedArray([]float32{
		-x, -y, 0, 0, 0,
		x, -y, 0, 1, 0,
		-x, y, 0, 0, 1,
		x, y, 0, 1, 1,
	}), glctx.Types.StaticDraw)
}
