package rackhost

import (
	"image"
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/go-gl/mathgl/mgl32"
)

// soundScale is the View.Scale at which figure fig of model key, drawn from the
// sound, fills the view o frames at how loud it is (attractor.SoundFit), and
// whether it is fitted so. Called with s.mu held and not r.mu.
func (r *Rack) soundScale(key string, fig attractor.Figure, o attractor.DrawOptions, turning [3]bool, zoom, reach float64) (float64, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if key == "recurrence" || !r.opening.soundFits(key) || o.Width <= 0 || o.Height <= 0 {
		return 0, false
	}
	aspect := float64(o.Width) / float64(o.Height)
	if o.View.PixelAspect > 0 {
		aspect *= o.View.PixelAspect
	}
	angle := [3]float32{float32(o.View.AngleX), float32(o.View.AngleY), float32(o.View.AngleZ)}
	if key == "xy" {
		turning, zoom = [3]bool{}, 0
	}
	s := attractor.NewGridSpan(mgl32.Ident4(), angle, turning, float32(aspect), 0)
	for i := 0; i < len(fig.Points); i += max(len(fig.Points)/soundScalePoints, 1) {
		p := fig.Points[i]
		s.Add(float32(p[0]), float32(p[1]), float32(p[2]))
	}
	as := key + strconv.FormatFloat(aspect, 'f', 3, 64)
	vg := 1.0
	if key == "stereo" {
		vg = r.number("stereo-vg")
	}
	drawn, full := attractor.SoundFitGains(key, r.audioGain(key), vg)
	room := full * r.opening.soundRoom(as, fig, drawn, float64(s.Span()), r.scene.frames)
	if room <= 0 {
		return 0, false
	}
	// The renderer makes the fit's reach Scale of the view's lesser half, and
	// centers it on the origin.
	scale := attractor.GridFill * farthest(o.Fit, [3]float64{}) / (room * min(aspect, 1))
	if zoom > 0 {
		zoom *= attractor.SnugZoom
	}
	return scale * zoomGrow(zoom, reach), true
}

// soundScalePoints is about how many points soundScale measures.
const soundScalePoints = 2000

// opened is the part of the spectrogram its opening view shows (attractor.
// SpectroView), on the page's plane. Its rows are run together, as a texture's
// are on the page: they are drawn much larger than they are.
func (sp *spectroView) opened(nowMs float64) *rasterview.Quad {
	frames := attractor.FramesElapsed(nowMs - sp.at)
	sp.at = nowMs
	cols, rows := sp.pic.Rect.Dx(), sp.pic.Rect.Dy()
	wide, high := sp.view.Part(sp.ctl, cols, rows, sampleRate, frames)
	w := max(int(math.Round(wide*float64(cols))), 1)
	tall := high * float64(rows)
	h := min(max(rows, 2*int(tall)), 4*max(int(tall), 1))
	if sp.part == nil || sp.part.Rect.Dx() != w || sp.part.Rect.Dy() != h {
		sp.part = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	for y := range h {
		// The middle of this row, in rows up from the bottom.
		up := (float64(h-1-y)+0.5)/float64(h)*tall - 0.5
		low := min(max(int(math.Floor(up)), 0), rows-1)
		over := min(low+1, rows-1)
		t := int(256 * min(max(up-float64(low), 0), 1))
		out := sp.part.Pix[y*sp.part.Stride:]
		a, b := sp.pic.Pix[(rows-1-low)*sp.pic.Stride:], sp.pic.Pix[(rows-1-over)*sp.pic.Stride:]
		for x := range w {
			i := 4 * ((sp.col - w + x + cols) % cols)
			for c := range 3 {
				out[4*x+c] = byte((int(a[i+c])*(256-t) + int(b[i+c])*t) >> 8) //nolint:gosec // between two bytes
			}
			out[4*x+3] = 255
		}
	}
	return &rasterview.Quad{
		Pic:     sp.part,
		BL:      [3]float64{-texHalfW, -texHalf, 0},
		BR:      [3]float64{texHalfW, -texHalf, 0},
		TL:      [3]float64{-texHalfW, texHalf, 0},
		Average: true,
	}
}

// snugView has view v, of a w by h scene, show h's picture as large as the scene
// holds it, in an opening view.
func (h *heard) snugView(v *rasterview.View, w, ht int) {
	if h.quad == nil || h.fill || !h.wide && !h.snug || w <= 0 || ht <= 0 {
		return
	}
	aspect := float64(w) / float64(ht)
	if v.PixelAspect > 0 {
		aspect *= v.PixelAspect
	}
	q := *h.quad
	if h.wide {
		half := texHalf * aspect
		q.BL[0], q.BR[0], q.TL[0] = -half, half, -half
	}
	h.quad = &q
	halfW, halfH := q.BR[0], q.TL[1]
	size := attractor.GridFill * min(aspect/halfW, 1/halfH) / min(aspect, 1)
	v.Scale *= size * math.Hypot(halfW, halfH) / zoomScale(0, 0)
}
