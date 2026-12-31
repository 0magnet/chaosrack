package rackhost

import (
	"image"
	"image/color"
	"slices"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The Layers module's BEHIND, natively: a second picture filling the scene
// behind a model — the spectrogram, the XY scope, the Terminal,
// the animation, the desk, the camera or the Rutt-Etra — so the model floats over it, as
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
	if kind == "" || kind == "water" || fillsScene(key) || kind == "ruttetra" && !attractor.RuttBehindShown(kind, key) {
		return nil
	}
	nowMs := float64(r.sound.now().UnixNano()) / 1e6
	of := backdropOf{kind: kind, size: image.Pt(w, h), palette: r.backPalette(), ground: sceneBack}
	switch kind {
	case "spectrogram":
		if q := r.spectrogram(nowMs, of.palette.Map()); q != nil {
			of.columns = r.analyzers.spect.columns
			return r.behind.shown(of, []*rasterview.Quad{q}, nil, func() *image.RGBA { return drawFlat(q, w, h) })
		}
	case "xy":
		fig, _, fit := r.audioFigure("xy")
		o := attractor.DrawOptions{
			Width: w, Height: h, Fit: fit, Background: sceneBack,
			View: rasterview.View{Scale: attractor.XYScale, PixelAspect: 1},
		}
		if attractor.BackdropRecolors(kind, of.palette.Source) {
			o.Gradient = rasterview.Gradient{Colors: 1, Base: attractor.MapTop(of.palette.Map())}
		}
		return r.behind.shown(of, nil, [][][3]float64{fig.Points, fit}, func() *image.RGBA {
			return attractor.DrawFigure(fig, 0, len(fig.Points), o)
		})
	case "terminal":
		return r.backdropFlat(of, r.shellOf("terminal").figure())
	case "termanim":
		if q := r.animFigure(); q != nil {
			return r.backdropFlat(of, q)
		}
	case "desk":
		r.desk.sync()
		if qs := r.desk.quads("flat"); len(qs) > 0 {
			return r.behind.shown(of, qs, nil, func() *image.RGBA {
				return r.backRecolored(kind, drawQuads(qs, rasterview.View{Scale: 0.85, PixelAspect: 1}, w, h))
			})
		}
	case "camera":
		return r.camBehind(w, h)
	case "ruttetra":
		return r.ruttBehind(of)
	}
	return nil
}

// backdropFlat is q filling the scene behind the model. Called with r.mu held.
func (r *Rack) backdropFlat(of backdropOf, q *rasterview.Quad) *image.RGBA {
	return r.behind.shown(of, []*rasterview.Quad{q}, nil, func() *image.RGBA {
		return r.backRecolored(of.kind, drawFlat(q, of.size.X, of.size.Y))
	})
}

// backdropOf is what a backdrop is drawn of, besides its pictures and points.
type backdropOf struct {
	kind    string
	size    image.Point
	palette attractor.LayerPalette
	ground  color.RGBA
	columns uint64 // the spectrogram's so far, which are written into one picture
}

// backdropShown is the backdrop last drawn, given again while nothing in it has
// changed, so the GPU is not sent it either. It is not to be drawn into.
type backdropShown struct {
	of     backdropOf
	quads  []rasterview.Quad
	points [][][3]float64
	pic    *image.RGBA
}

// shown is the backdrop of quads and points, drawn by draw where it is another.
func (b *backdropShown) shown(of backdropOf, quads []*rasterview.Quad, points [][][3]float64, draw func() *image.RGBA) *image.RGBA {
	if b.pic != nil && b.of == of &&
		slices.EqualFunc(b.quads, quads, func(a rasterview.Quad, q *rasterview.Quad) bool { return a == *q }) &&
		slices.EqualFunc(b.points, points, slices.Equal[[][3]float64]) {
		return b.pic
	}
	b.of, b.quads, b.pic = of, b.quads[:0], draw()
	for _, q := range quads {
		b.quads = append(b.quads, *q)
	}
	b.points = make([][][3]float64, len(points))
	for i, p := range points {
		b.points[i] = slices.Clone(p)
	}
	return b.pic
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
