package rackmcp

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// What perform_observe's fit crops to.
const (
	fitLit = 24   // the least of a pixel's brightest channel that is lit, of 255
	fitPad = 0.08 // the margin kept around what is lit, of its size
)

// fitBox is the box, in frames w by h, that holds every lit pixel of every
// frame, with a margin, widened to the shape w by h; the whole frame when
// nothing is lit.
func fitBox(frames []*rackpic.Image, w, h int) (x0, y0, x1, y1 float64) {
	lx, ly, hx, hy := w, h, -1, -1
	for _, f := range frames {
		if f == nil || f.W != w || f.H != h || len(f.Px) < w*h*3 {
			continue
		}
		for y := range h {
			for x := range w {
				i := (y*w + x) * 3
				if max(f.Px[i], f.Px[i+1], f.Px[i+2]) >= fitLit {
					lx, ly, hx, hy = min(lx, x), min(ly, y), max(hx, x), max(hy, y)
				}
			}
		}
	}
	if hx < 0 {
		return 0, 0, float64(w), float64(h)
	}
	bw, bh := float64(hx-lx+1), float64(hy-ly+1)
	x0, y0 = float64(lx)-fitPad*bw, float64(ly)-fitPad*bh
	x1, y1 = float64(hx+1)+fitPad*bw, float64(hy+1)+fitPad*bh
	// Widen the short side to the frame's shape, about the middle.
	want := float64(w) / float64(h)
	if (x1-x0)/(y1-y0) < want {
		grow := (y1-y0)*want - (x1 - x0)
		x0, x1 = x0-grow/2, x1+grow/2
	} else {
		grow := (x1-x0)/want - (y1 - y0)
		y0, y1 = y0-grow/2, y1+grow/2
	}
	// At most the whole frame, kept inside it.
	if x1-x0 > float64(w) || y1-y0 > float64(h) {
		return 0, 0, float64(w), float64(h)
	}
	shift := func(a, b, limit float64) (float64, float64) {
		if a < 0 {
			return 0, b - a
		}
		if b > limit {
			return a - (b - limit), limit
		}
		return a, b
	}
	x0, x1 = shift(x0, x1, float64(w))
	y0, y1 = shift(y0, y1, float64(h))
	return x0, y0, x1, y1
}

// fitted is f's box x0, y0 to x1, y1, scaled to ow by oh, bilinear.
func fitted(f *rackpic.Image, x0, y0, x1, y1 float64, ow, oh int) *rackpic.Image {
	out := &rackpic.Image{W: ow, H: oh, Px: make([]byte, ow*oh*3)}
	sx, sy := (x1-x0)/float64(ow), (y1-y0)/float64(oh)
	for y := range oh {
		fy := y0 + (float64(y)+0.5)*sy - 0.5
		iy := int(math.Floor(fy))
		ty := fy - float64(iy)
		for x := range ow {
			fx := x0 + (float64(x)+0.5)*sx - 0.5
			ix := int(math.Floor(fx))
			tx := fx - float64(ix)
			for c := range 3 {
				p := func(px, py int) float64 {
					px, py = min(max(px, 0), f.W-1), min(max(py, 0), f.H-1)
					return float64(f.Px[(py*f.W+px)*3+c])
				}
				v := (p(ix, iy)*(1-tx)+p(ix+1, iy)*tx)*(1-ty) + (p(ix, iy+1)*(1-tx)+p(ix+1, iy+1)*tx)*ty
				out.Px[(y*ow+x)*3+c] = byte(min(max(math.Round(v), 0), 255))
			}
		}
	}
	return out
}

// shotsFitted crops every shot to what is lit in any, at w by h.
func shotsFitted(shots []shot, w, h int) {
	var imgs []*rackpic.Image
	for _, s := range shots {
		imgs = append(imgs, s.img)
	}
	if len(imgs) == 0 || imgs[0] == nil {
		return
	}
	fw, fh := imgs[0].W, imgs[0].H
	x0, y0, x1, y1 := fitBox(imgs, fw, fh)
	for i := range shots {
		if shots[i].img != nil && shots[i].img.W == fw && shots[i].img.H == fh {
			shots[i].img = fitted(shots[i].img, x0, y0, x1, y1, w, h)
		}
	}
}
