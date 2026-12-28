package scene

import (
	"fmt"
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/transition"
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
		e.warp = transition.FrameWarp(e.warp, e.last, w, h, fx.Zoom, fx.Turn)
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
	transition.RowsInParallel(bh, func(ga, gb int) {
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
	transition.RowsInParallel(h, func(ya, yb int) {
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
