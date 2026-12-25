package rackhost

import (
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// opened is the part of the spectrogram its opening view shows (attractor.
// SpectroOpened), on the page's plane. Its rows are run together, as a texture's
// are on the page: they are drawn larger than they are. The scene is pixels wide.
func (sp *spectroView) opened(pixels int) *rasterview.Quad {
	cols, rows := sp.pic.Rect.Dx(), sp.pic.Rect.Dy()
	w := max(int(math.Round(attractor.SpectroOpened(cols, int(attractor.GridFill*float64(pixels)))*float64(cols))), 1)
	h := 2 * rows
	if sp.part == nil || sp.part.Rect.Dx() != w || sp.part.Rect.Dy() != h {
		sp.part = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	for y := range h {
		// The middle of this row, in rows up from the bottom.
		up := (float64(h-1-y)+0.5)/2 - 0.5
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
