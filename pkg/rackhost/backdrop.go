package rackhost

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The Layers module's BEHIND, natively: a second picture filling the scene
// behind a model — the spectrogram, the XY scope, the Terminal,
// the animation, the desk or the camera — so the model floats over it, as
// the page paints its backdrop before the model (backdrop_js.go). Water,
// which the page draws through the finished frame rather than behind it, is
// not here.

// fillsScene reports whether model key leaves nothing of the scene to put a
// picture behind, as the page has it (bgVisualActive).
func fillsScene(key string) bool { return attractor.OnTube(key) || key == "spectrogram" }

// backdrop is the picture behind model key, w by h, or nil: none chosen, the
// choice being the water, or a model that fills the scene itself. Called with r.mu held.
func (r *Rack) backdrop(key string, w, h int) *image.RGBA {
	kind := r.value("bg-visual")
	if kind == "" || kind == "water" || fillsScene(key) {
		return nil
	}
	nowMs := float64(r.sound.now().UnixNano()) / 1e6
	switch kind {
	case "spectrogram":
		if q := r.spectrogram(nowMs, r.backPalette().Map()); q != nil {
			return drawFlat(q, w, h)
		}
	case "xy":
		fig, _, fit := r.audioFigure("xy")
		o := attractor.DrawOptions{
			Width: w, Height: h, Fit: fit, Background: sceneBack,
			View: rasterview.View{Scale: attractor.XYScale, PixelAspect: 1},
		}
		if p := r.backPalette(); attractor.BackdropRecolors(kind, p.Source) {
			o.Gradient = rasterview.Gradient{Colors: 1, Base: attractor.MapTop(p.Map())}
		}
		return attractor.DrawFigure(fig, 0, len(fig.Points), o)
	case "terminal":
		return r.backRecolored(kind, drawFlat(r.shellOf("terminal").figure(), w, h))
	case "termanim":
		if q := r.animFigure(); q != nil {
			return r.backRecolored(kind, drawFlat(q, w, h))
		}
	case "desk":
		r.desk.sync()
		if qs := r.desk.quads("flat"); len(qs) > 0 {
			return r.backRecolored(kind, drawQuads(qs, rasterview.View{Scale: 0.85, PixelAspect: 1}, w, h))
		}
	case "camera":
		return r.camBehind(w, h)
	}
	return nil
}

// withBackdrop is frame m over backdrop bd, a picture of its own: m is kept
// as it was drawn, for Persist and Glow to draw the next over.
func withBackdrop(m, bd *image.RGBA) *image.RGBA {
	if bd == nil || bd.Bounds() != m.Bounds() {
		return m
	}
	out := image.NewRGBA(m.Rect)
	copy(out.Pix, m.Pix)
	under(out, bd)
	return out
}
