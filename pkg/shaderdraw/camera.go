package shaderdraw

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// cameraTexture is the camera a front end handed in as pixels (CameraSet).
type cameraTexture struct {
	tex  any
	size image.Point
	seq  uint64
	on   bool
	rows []byte
}

// CameraSet gives the shaders the camera's frame f, nil while there is
// none: for a front end that has the camera as pixels, as the native rack
// does. The texture is filled again only when f is a new frame.
func (d *Drawer) CameraSet(f *videoin.Frame) {
	c := &d.cam
	if f == nil || f.W == 0 || f.H == 0 {
		c.on = false
		return
	}
	c.on = true
	if c.tex != nil && f.Seq == c.seq && f.Seq != 0 && c.size == image.Pt(f.W, f.H) {
		return
	}
	if c.tex == nil || c.size != image.Pt(f.W, f.H) {
		if c.tex != nil {
			d.gl.TextureDelete(c.tex)
		}
		c.tex = d.gl.TextureNew(f.W, f.H, false)
		c.size = image.Pt(f.W, f.H)
	}
	c.rows = videoin.FlippedRows(f, c.rows)
	d.gl.TextureUpload(c.tex, f.W, f.H, c.rows)
	c.seq = f.Seq
}

// cameraOf is the camera's texture and size, false while there is none.
func (d *Drawer) cameraOf() (any, image.Point, bool) {
	if d.Camera != nil {
		return d.Camera()
	}
	if d.cam.on {
		return d.cam.tex, d.cam.size, true
	}
	return nil, image.Point{}, false
}

func (c *cameraTexture) release(gl GL) {
	if c.tex != nil {
		gl.TextureDelete(c.tex)
	}
	*c = cameraTexture{}
}
