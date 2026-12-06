package scene

import (
	"fmt"
	"math"
	"runtime"
	"sync"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// frameEffects applies a scene's Effects to its RGB frames and keeps the
// last frame that Feedback warps.
type frameEffects struct {
	last []byte // the last frame after feedback and mirror, before bloom
	warp []byte
}

// apply works fx on px, a w by h RGB frame, in place.
func (e *frameEffects) apply(px []byte, w, h int, fx *scenekit.Effects) error {
	if fx == nil {
		e.last = nil
		return nil
	}
	if fx.Feedback > 0 && len(e.last) == len(px) {
		e.warp = warpFrame(e.warp, e.last, w, h, fx.Zoom, fx.Turn)
		k := min(fx.Feedback, 1)
		// Lighten, not add: the last frame decays under the new one and a
		// background never brightens by being kept.
		for i, s := range e.warp {
			px[i] = max(px[i], byte(k*float64(s)))
		}
	}
	switch fx.Mirror {
	case "":
	case scenekit.MirrorX:
		mirrorX(px, w, h)
	case scenekit.MirrorY:
		mirrorY(px, w, h)
	case scenekit.MirrorXY:
		mirrorX(px, w, h)
		mirrorY(px, w, h)
	default:
		return fmt.Errorf("mirror %q is not x, y or xy", fx.Mirror)
	}
	if fx.Feedback > 0 {
		e.last = append(e.last[:0], px...)
	} else {
		e.last = nil
	}
	if fx.Bloom > 0 {
		bloom(px, w, h, fx.Bloom)
	}
	return nil
}

// warpFrame is src grown by zoom about the center and turned by turn
// radians, sampled bilinearly into dst, black outside src.
func warpFrame(dst, src []byte, w, h int, zoom, turn float64) []byte {
	if cap(dst) < len(src) {
		dst = make([]byte, len(src))
	}
	dst = dst[:len(src)]
	if zoom <= 0 {
		zoom = 1
	}
	// Each pixel reads from where it was: turned back and shrunk toward the
	// center.
	c, s := math.Cos(-turn)/zoom, math.Sin(-turn)/zoom
	cx, cy := float64(w-1)/2, float64(h-1)/2
	at := func(x, y, ch int) float64 {
		if x < 0 || y < 0 || x >= w || y >= h {
			return 0
		}
		return float64(src[(y*w+x)*3+ch])
	}
	rowsInParallel(h, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			dy := float64(y) - cy
			for x := range w {
				dx := float64(x) - cx
				sx, sy := cx+c*dx-s*dy, cy+s*dx+c*dy
				x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
				fx, fy := sx-float64(x0), sy-float64(y0)
				o := (y*w + x) * 3
				if x0 >= 0 && y0 >= 0 && x0+1 < w && y0+1 < h {
					// All four neighbors are inside: no bounds to check.
					w00, w01 := (1-fx)*(1-fy), fx*(1-fy)
					w10, w11 := (1-fx)*fy, fx*fy
					p := (y0*w + x0) * 3
					q := p + w*3
					for ch := range 3 {
						v := w00*float64(src[p+ch]) + w01*float64(src[p+3+ch]) + w10*float64(src[q+ch]) + w11*float64(src[q+3+ch])
						dst[o+ch] = byte(v + 0.5)
					}
					continue
				}
				for ch := range 3 {
					top := at(x0, y0, ch)*(1-fx) + at(x0+1, y0, ch)*fx
					bot := at(x0, y0+1, ch)*(1-fx) + at(x0+1, y0+1, ch)*fx
					dst[o+ch] = byte(top*(1-fy) + bot*fy + 0.5)
				}
			}
		}
	})
	return dst
}

// rowsInParallel splits rows 0 to h among the CPUs, each calling f with
// its half-open range.
func rowsInParallel(h int, f func(ya, yb int)) {
	n := min(runtime.GOMAXPROCS(0), max(h/16, 1))
	var wg sync.WaitGroup
	for i := range n {
		ya, yb := h*i/n, h*(i+1)/n
		wg.Go(func() { f(ya, yb) })
	}
	wg.Wait()
}

// mirrorX puts the left half's reflection on the right half.
func mirrorX(px []byte, w, h int) {
	for y := range h {
		row := px[y*w*3 : (y+1)*w*3]
		for x := range w / 2 {
			copy(row[(w-1-x)*3:(w-x)*3], row[x*3:x*3+3])
		}
	}
}

// mirrorY puts the top half's reflection on the bottom half.
func mirrorY(px []byte, w, h int) {
	for y := range h / 2 {
		copy(px[(h-1-y)*w*3:(h-y)*w*3], px[y*w*3:(y+1)*w*3])
	}
}

// bloomScale is how much smaller than the frame its glow is worked at.
const bloomScale = 4

// bloomKnee is the brightness, 0 to 1, a pixel glows from.
const bloomKnee = 0.45

// bloom adds a blurred copy of px's bright parts, scaled by strength.
func bloom(px []byte, w, h int, strength float64) {
	bw, bh := (w+bloomScale-1)/bloomScale, (h+bloomScale-1)/bloomScale
	glow := make([]float32, bw*bh*3)
	// The bright part of each pixel, averaged into a smaller frame. Each
	// worker owns whole rows of it.
	rowsInParallel(bh, func(ga, gb int) {
		for y := ga * bloomScale; y < min(gb*bloomScale, h); y++ {
			for x := range w {
				o := (y*w + x) * 3
				luma := (0.2126*float64(px[o]) + 0.7152*float64(px[o+1]) + 0.0722*float64(px[o+2])) / 255
				if luma <= bloomKnee {
					continue
				}
				k := float32((luma - bloomKnee) / (1 - bloomKnee) / (bloomScale * bloomScale))
				g := ((y/bloomScale)*bw + x/bloomScale) * 3
				for ch := range 3 {
					glow[g+ch] += k * float32(px[o+ch])
				}
			}
		}
	})
	// Three box blurs each way are close to a gaussian.
	tmp := make([]float32, len(glow))
	for range 3 {
		boxBlur(tmp, glow, bw, bh, 3, 1, bw)
		boxBlur(glow, tmp, bh, bw, 3, bw, 1)
	}
	// Laid back over the frame, bilinearly from the smaller one.
	xs0, xs1, xf := make([]int, w), make([]int, w), make([]float32, w)
	for x := range w {
		gx := (float64(x)+0.5)/bloomScale - 0.5
		xs0[x] = min(max(int(math.Floor(gx)), 0), bw-1)
		xs1[x] = min(xs0[x]+1, bw-1)
		xf[x] = float32(min(max(gx-float64(xs0[x]), 0), 1))
	}
	k := float32(strength)
	rowsInParallel(h, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			gy := (float64(y)+0.5)/bloomScale - 0.5
			y0 := min(max(int(math.Floor(gy)), 0), bh-1)
			y1 := min(y0+1, bh-1)
			fy := float32(min(max(gy-float64(y0), 0), 1))
			r0, r1 := glow[y0*bw*3:(y0+1)*bw*3], glow[y1*bw*3:(y1+1)*bw*3]
			for x := range w {
				a0, a1, fx := xs0[x]*3, xs1[x]*3, xf[x]
				o := (y*w + x) * 3
				for ch := range 3 {
					top := r0[a0+ch] + (r0[a1+ch]-r0[a0+ch])*fx
					bot := r1[a0+ch] + (r1[a1+ch]-r1[a0+ch])*fx
					v := float32(px[o+ch]) + k*(top+(bot-top)*fy)
					px[o+ch] = byte(min(v, 255))
				}
			}
		}
	})
}

// boxBlur blurs src into dst along one axis with a box r either side:
// lines lines of n pixels each, step apart within a line, stride between
// lines, in RGB.
func boxBlur(dst, src []float32, n, lines, r, step, stride int) {
	norm := 1 / float32(2*r+1)
	for l := range lines {
		base := l * stride
		for ch := range 3 {
			var sum float32
			at := func(i int) float32 {
				if i < 0 || i >= n {
					return 0
				}
				return src[(base+i*step)*3+ch]
			}
			for i := -r; i <= r; i++ {
				sum += at(i)
			}
			for i := range n {
				dst[(base+i*step)*3+ch] = sum * norm
				sum += at(i+r+1) - at(i-r)
			}
		}
	}
}
