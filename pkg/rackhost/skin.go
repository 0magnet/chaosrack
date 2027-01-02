package rackhost

import (
	"errors"
	"image"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/shaderdraw"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// errSkinShaderNeedsGPU is SKIN's shader on a picture drawn on the CPU, as
// BEHIND's shader is left out there.
var errSkinShaderNeedsGPU = errors.New("SKIN's shader draws on the GPU: it needs GL ES 3 (the Gio window) or WebGL 2 (the page)")

// skinPaint is bd with pic drawn under the model: on model key's surface
// (skinMesh), posed and framed as fig is under o. bd as it was
// where key has no surface.
func (r *Rack) skinPaint(key string, fig attractor.Figure, o attractor.DrawOptions, bd, pic *image.RGBA, w, h int, roll float64) *image.RGBA {
	if pic == nil || w <= 0 || h <= 0 {
		return bd
	}
	verts, idx, ok := r.skinMesh(key, roll)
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
	verts, idx, ok := r.skinMesh(key, roll)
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
	if shd == nil || !r.skinnableNow(key) {
		return nil, bd, nil
	}
	if recording {
		return r.shaderSkinTriangles(key, fig, o, roll), bd, nil
	}
	bd, err := r.shaderSkinPaint(key, fig, o, bd, shd, w, h, roll)
	return nil, bd, err
}

// skinCamera is the frame SKIN's camera has for model key. The Video Solids have the test
// picture where there is none.
func (r *Rack) skinCamera(key string) *videoin.Frame {
	if key != attractor.VideoCubeModel {
		return r.camFrame()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.videoChannelsShown() {
		return r.videoChannelsSheet(r.camFrame())
	}
	if attractor.VideoCubeShows(key, true, r.number) == attractor.VideoCubeModels {
		return &faceModelsBack
	}
	return r.camPicture()
}

// faceModelsBack is what is behind the models on the faces: a screen that is on is not
// quite black.
var faceModelsBack = videoin.Frame{W: 1, H: 1, Pix: []byte{13, 11, 17, 255}, Still: true, Seq: 1}

// videoCubeWorn is skin and the lines fig of model key turned by angles, since seconds after
// the frame before: the Video Solids has the camera on, whatever SKIN has, hides the edges
// behind it, and has its faces' own models.
func (r *Rack) videoCubeWorn(key, skin string, fig attractor.Figure, angles [3]float64, since float64, paused bool) (string, attractor.Figure) {
	if key != attractor.VideoCubeModel {
		return skin, fig
	}
	if paused {
		since = 0
	}
	turn := attractor.Turn(poseOf(angles))
	return "camera", r.faceFigures.On(attractor.VideoCubeSeen(fig, r.knobs(), turn), r.knobs(), turn, since)
}

// skinWorn is what a frame's model wears, and how the model is drawn.
type skinWorn struct {
	skin, key string
	shader    *sceneframe.Shader
	fig       attractor.Figure
	o         attractor.DrawOptions
	roll      float64
	cut       foreCut
}

// skinWear puts SKIN's camera or shader on the model's surface behind its cut: the
// camera painted into bd, the shader as triangles for the GPU or painted into bd
// (shaderSkin).
func (r *Rack) skinWear(s skinWorn, recording bool, bd *image.RGBA) ([]float32, *image.RGBA, error) {
	s.o.View.Cut = s.cut.behind()
	switch s.skin {
	case "camera":
		return nil, r.camSkin(s.key, s.fig, s.o, bd, s.o.Width, s.o.Height, s.roll), nil
	case "shader":
		return r.shaderSkin(s.key, s.shader, recording, s.fig, s.o, bd, s.o.Width, s.o.Height, s.roll)
	}
	return nil, bd, nil
}

// skinRecord puts the skin's triangles tris on the model in frame, and the skin nearer
// than the cut on the model in front.
func (r *Rack) skinRecord(rec *sceneRecord, s skinWorn, tris []float32) {
	if len(tris) > 0 {
		rec.frame.Cells[len(rec.frame.Cells)-1].Skin = tris
	}
	if rec.near == nil || len(rec.near.Cells) == 0 {
		return
	}
	s.o.View.Cut = s.cut.before()
	front := &rec.near.Cells[len(rec.near.Cells)-1]
	switch s.skin {
	case "camera":
		if f := r.skinCamera(s.key); f != nil {
			if verts, idx, ok := r.skinMesh(s.key, s.roll); ok {
				front.Quads = append(front.Quads, sceneframe.Quad{Pic: f.RGBA(), Triangles: attractor.SkinTriangles(s.fig, s.o, verts, idx), Smooth: true})
			}
		}
	case "shader":
		if s.shader != nil && r.skinnableNow(s.key) {
			front.Skin = r.shaderSkinTriangles(s.key, s.fig, s.o, s.roll)
		}
	}
}
