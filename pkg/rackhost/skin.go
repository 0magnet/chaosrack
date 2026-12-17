package rackhost

import (
	"errors"
	"image"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/shaderdraw"
)

// errSkinShaderNeedsGPU is SKIN's shader on a picture drawn on the CPU, as
// BEHIND's shader is left out there.
var errSkinShaderNeedsGPU = errors.New("SKIN's shader draws on the GPU: it needs GL ES 3 (the Gio window) or WebGL 2 (the page)")

// skinPaint is bd with pic drawn under the model: on model key's surface
// (attractor.SkinMesh), posed and framed as fig is under o. bd as it was
// where key has no surface.
func (r *Rack) skinPaint(key string, fig attractor.Figure, o attractor.DrawOptions, bd, pic *image.RGBA, w, h int, roll float64) *image.RGBA {
	if pic == nil || w <= 0 || h <= 0 {
		return bd
	}
	verts, idx, ok := attractor.SkinMesh(key, r.knobs(), roll)
	if !ok {
		return bd
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if bd != nil && bd.Bounds() == dst.Bounds() {
		copy(dst.Pix, bd.Pix)
	} else {
		for i := 0; i < len(dst.Pix); i += 4 {
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = sceneBack.R, sceneBack.G, sceneBack.B, 255
		}
	}
	attractor.SkinDraw(dst, fig, o, verts, idx, pic)
	return dst
}

// shaderSkinTriangles is SKIN's shader's mesh on model key for the GPU,
// posed and framed as fig is under o (sceneframe.Cell's Skin), or nil.
func (r *Rack) shaderSkinTriangles(key string, fig attractor.Figure, o attractor.DrawOptions, roll float64) []float32 {
	verts, idx, ok := attractor.SkinMesh(key, r.knobs(), roll)
	if !ok {
		return nil
	}
	return attractor.SkinTriangles(fig, o, verts, idx)
}

// shaderSkinPaint is bd with SKIN's shader under the model for a picture
// drawn without a GPU window: drawn by paint, or BEHIND's frame where the
// shader is that too. errSkinShaderNeedsGPU where there is no paint.
func (r *Rack) shaderSkinPaint(key string, fig attractor.Figure, o attractor.DrawOptions, bd *image.RGBA, shd *sceneframe.Shader, w, h int, roll float64) (*image.RGBA, error) {
	if r.shaders.paint == nil {
		return bd, errSkinShaderNeedsGPU
	}
	if !shd.SkinOnly {
		return r.skinPaint(key, fig, o, bd, bd, w, h, roll), nil // BEHIND's frame
	}
	n := shaderdraw.SkinSide(w, h)
	pic, err := r.shaders.paint(shd, n, n)
	if err != nil {
		return bd, err
	}
	return r.skinPaint(key, fig, o, bd, pic, w, h, roll), nil
}

// shaderSkin is SKIN's shader on model key, where key wears one: its
// triangles for the GPU while recording, or bd with it painted under the
// model.
func (r *Rack) shaderSkin(key string, shd *sceneframe.Shader, recording bool, fig attractor.Figure, o attractor.DrawOptions, bd *image.RGBA, w, h int, roll float64) ([]float32, *image.RGBA, error) {
	if shd == nil || !attractor.SkinMeshKnown(key) {
		return nil, bd, nil
	}
	if recording {
		return r.shaderSkinTriangles(key, fig, o, roll), bd, nil
	}
	bd, err := r.shaderSkinPaint(key, fig, o, bd, shd, w, h, roll)
	return nil, bd, err
}

// skinWear puts SKIN's camera or shader on the model's surface: the camera
// painted into bd, the shader as triangles for the GPU or painted into bd
// (shaderSkin).
func (r *Rack) skinWear(skin, key string, shd *sceneframe.Shader, recording bool, fig attractor.Figure, o attractor.DrawOptions, bd *image.RGBA, w, h int, roll float64) ([]float32, *image.RGBA, error) {
	switch skin {
	case "camera":
		return nil, r.camSkin(key, fig, o, bd, w, h, roll), nil
	case "shader":
		return r.shaderSkin(key, shd, recording, fig, o, bd, w, h, roll)
	}
	return nil, bd, nil
}
