package rackhost

import (
	"image"
	"image/draw"
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Video model natively (attractor's videoplane.go): the picture BEHIND and
// SKIN show, on a plane of its own shape, with BEHIND seen round it and through
// what is transparent in it.

// isPicture reports whether model key is the camera's picture on a plane.
func isPicture(key string) bool {
	return attractor.ModelOf(key).Native == attractor.NativePicture
}

// camPicture is the camera's newest frame, or the test picture while there is
// none. Called with r.mu held.
func (r *Rack) camPicture() *videoin.Frame {
	if f := r.camFrame(); f != nil {
		return f
	}
	c := &r.cam
	c.test = videoin.TestPicture(float64(r.sound.now().UnixNano())/1e9, 160, 120, c.test)
	return c.test
}

// drawnFlat reports whether model key is a picture and not a figure.
func drawnFlat(key string) bool {
	return isAnalyzer(key) || isTerminalModel(key) || isPicture(key)
}

// videoPlaneHear puts the Video model's plane in h, as large as the box holds
// it. Called with r.mu held.
func (r *Rack) videoPlaneHear(h *heard) {
	f := r.camPicture()
	halfW, halfH := attractor.VideoPlaneHalves(f.W, f.H)
	h.quad = planeQuad(f.RGBA(), halfW, halfH, f.Holes)
	h.boxed, h.holes, h.fill = true, f.Holes, r.value("spect-fill") == "1"
}

func planeQuad(pic *image.RGBA, halfW, halfH float64, holes bool) *rasterview.Quad {
	return &rasterview.Quad{
		Pic:    pic,
		BL:     [3]float64{-halfW, -halfH, 0},
		BR:     [3]float64{halfW, -halfH, 0},
		TL:     [3]float64{-halfW, halfH, 0},
		Smooth: true,
		Holes:  holes,
	}
}

// planePosed is the plane as cell at of the frame shows it in view v: framed by
// the box, whatever the picture's shape is, or filling the cell face-on.
func (h heard) planePosed(v rasterview.View, at image.Rectangle) (*rasterview.Quad, rasterview.View) {
	aspect := float64(at.Dx()) / float64(max(at.Dy(), 1))
	if v.PixelAspect > 0 {
		aspect *= v.PixelAspect
	}
	if h.fill {
		q := planeQuad(cutTo(h.quad.Pic, aspect), aspect, 1, h.holes)
		return q, rasterview.View{Scale: math.Hypot(aspect, 1) / min(aspect, 1), PixelAspect: v.PixelAspect}
	}
	size := attractor.GridFill * min(aspect/attractor.VideoPlaneHalfW, 1/attractor.VideoPlaneHalfH) / min(aspect, 1)
	v.Scale *= size * math.Hypot(h.quad.BR[0], h.quad.TL[1]) / zoomScale(0)
	return h.quad, v
}

// cutTo is the middle of pic, cut to aspect rather than stretched to it.
func cutTo(pic *image.RGBA, aspect float64) *image.RGBA {
	w, h := pic.Rect.Dx(), pic.Rect.Dy()
	sx, sy := videoin.CoverScale(float32(w)/float32(max(h, 1)), float32(aspect))
	cw, ch := max(int(math.Round(float64(sx)*float64(w))), 1), max(int(math.Round(float64(sy)*float64(h))), 1)
	from := pic.Rect.Min.Add(image.Pt((w-cw)/2, (h-ch)/2))
	return pic.SubImage(image.Rectangle{Min: from, Max: from.Add(image.Pt(cw, ch))}).(*image.RGBA) //nolint:errcheck // an RGBA's is one
}

// ground is what a picture is drawn over in cell at of the frame: the scene's
// background, or behind a transparent one what BEHIND has there.
func (h heard) ground(at image.Rectangle) *image.RGBA {
	m := image.NewRGBA(image.Rectangle{Max: at.Size()})
	draw.Draw(m, m.Rect, image.NewUniform(sceneBack), image.Point{}, draw.Src)
	if h.holes && h.behind != nil {
		draw.Draw(m, m.Rect, h.behind, at.Min, draw.Src)
	}
	return m
}

// videoPicture is flatPicture for the Video model. BEHIND's bd is seen behind it.
func videoPicture(h heard, v rasterview.View, g gridSet, w, ht int, bg [3]float32, bd *image.RGBA, rec *sceneRecord, own stageDraw) *rackpic.Image {
	h.behind = bd
	if rec == nil {
		img := &rackpic.Image{W: w, H: ht, Px: make([]byte, 3*w*ht)}
		toPixels(img, bg, withBackdrop(pictureCells(h, v, g, w, ht, own), bd))
		return img
	}
	rec.backdrop = bd
	if h.quad != nil && h.holes {
		// The GPU's planes hide all that is behind them: this one is drawn here.
		h = heard{quad: &rasterview.Quad{Pic: pictureCells(h, v, g, w, ht, own)}, fill: true}
		g = gridSet{n: 1}
	}
	recordPictureCells(h, v, g, w, ht, rec.frame, own)
	rec.used, rec.tint = true, bg
	return nil
}
