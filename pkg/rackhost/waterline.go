package rackhost

import (
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// Where the model stands in the water, natively: its waterline, its reflection and the
// bubbles, for a picture made here. The page's water_js.go and water_foam_js.go say why.

// viewTan is half the page's camera's angle's tangent (45 degrees across the height),
// which says how far the eye is from a model that fills so much of the frame.
const viewTan = 0.41421356

// waterStand has the model, fig drawn as o says and reaching reach, stand in the water
// cut at cut. A waterline is traced only for a Grid of one cell.
func (r *Rack) waterStand(f fore, cut foreCut, fig attractor.Figure, o attractor.DrawOptions, reach float64, cells int) {
	if !f.water {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	wa := &r.water
	if wa.mirror = 0; !cut.on || reach <= 0 {
		return
	}
	eye := reach/(viewTan*max(o.View.Scale, 1e-6)) - cut.z
	wa.mirror = attractor.WaterMirrorScale(float32(eye), float32(reach-cut.z))
	if f.all() || cells > 1 {
		return // nothing crosses the surface
	}
	tank := wa.tank()
	wa.line.Begin(tank.Size())
	attractor.FigureCrossings(fig, o, cut.z, reach, wa.line.Mark)
	wa.line.Churn(tank, wa.froth, float32(r.number("water-foam")), wcells(2))
}

// mirrored adds to p, the pixel at x, y of a picture as large as near, what the surface
// mirrors of near there, bent by the water's slope the other way and twice as far.
func (wa *waterLens) mirrored(p []byte, near *image.RGBA, x, y int, offX, offY float32) {
	w, h := near.Rect.Dx(), near.Rect.Dy()
	u := 0.5 + ((float32(x)+0.5)/float32(w)-0.5)/wa.mirror - 2*offX
	v := 0.5 + ((float32(y)+0.5)/float32(h)-0.5)/wa.mirror - 2*offY
	if !(u >= 0 && u < 1 && v >= 0 && v < 1) {
		return
	}
	at := near.PixOffset(int(u*float32(w)), int(v*float32(h)))
	c := near.Pix[at : at+3]
	if isBack(c) {
		return
	}
	for k := range 3 {
		p[k] = byte(min(float32(p[k])+float32(c[k])*attractor.WaterReflectance, 255))
	}
}

// foamBends is how far the bubbles bend each pixel of a w by h picture, in its widths and
// heights, or nil with none. amount is the lens's.
func (wa *waterLens) foamBends(w, h int, amount float32) [][2]float32 {
	if wa.froth == nil || len(wa.froth.Bubbles) == 0 {
		return nil
	}
	bends := make([][2]float32, w*h)
	cell := float64(h) / attractor.WaterGrid
	a := linedraw.FoamCapillary * cell
	gain := [2]float64{2 * float64(amount) / float64(wa.field.CellAspect()), 2 * float64(amount)}
	for _, b := range wa.froth.Bubbles {
		radius := float64(b.R) * cell
		edge := radius + linedraw.FoamReach*a
		wa.bubblePixels(b.X, b.Y, edge, w, h, func(i int, dx, dy, r float64) {
			tilt := foamTilt(r, radius, a, edge) * float64(b.Risen()) / r
			for k, d := range [2]float64{dx, dy} {
				bend := min(max(d*tilt*gain[k], -linedraw.FoamBendMax), linedraw.FoamBendMax)
				bends[i][k] = min(max(bends[i][k]+float32(bend), -linedraw.FoamBendMax), linedraw.FoamBendMax)
			}
		})
	}
	return bends
}

// bubblePixels calls each for the pixels of a w by h picture within edge of a bubble at
// x, y in the tank's cells: the pixel, how far across and down it is and how far off.
func (wa *waterLens) bubblePixels(x, y float32, edge float64, w, h int, each func(i int, dx, dy, r float64)) {
	cx, cy := float64(x)/attractor.WaterGrid*float64(w), float64(y)/attractor.WaterGrid*float64(h)
	for py := max(int(cy-edge), 0); py <= min(int(cy+edge), h-1); py++ {
		for px := max(int(cx-edge), 0); px <= min(int(cx+edge), w-1); px++ {
			dx, dy := float64(px)+0.5-cx, float64(py)+0.5-cy
			if r := math.Hypot(dx, dy); r <= edge && r >= 0.001 {
				each(py*w+px, dx, dy, r)
			}
		}
	}
}

// foamTilt is linedraw.FoamTilt.
func foamTilt(r, rb, a, edge float64) float64 {
	if r < rb {
		q := r / rb
		return linedraw.FoamHollow * q / math.Sqrt(max(1-q*q, 0.05))
	}
	h := linedraw.FoamMeniscus * min(rb/a, 1) * math.Exp(-(r-rb)/a) * math.Sqrt(rb/r)
	return -h * rb * (1/a + 0.5/r) * (1 - smoothstep(0.8, 1, r/edge))
}

// smoothstep is GLSL's.
func smoothstep(lo, hi, x float64) float64 {
	t := min(max((x-lo)/(hi-lo), 0), 1)
	return t * t * (3 - 2*t)
}

// foamShine adds the bubbles' films to m, lit by the model round them: src, the picture
// under the water, and near, over it.
func (wa *waterLens) foamShine(m *rackpic.Image, src []byte, near *image.RGBA) {
	if wa.froth == nil {
		return
	}
	cell := float64(m.H) / attractor.WaterGrid
	for _, b := range wa.froth.Bubbles {
		edge := max(float64(b.R)*cell, 1)
		wa.bubblePixels(b.X, b.Y, edge, m.W, m.H, func(i int, _, _, r float64) {
			d := r / edge
			rim := smoothstep(0.75, 0.95, d) * (1 - smoothstep(0.95, 1, d))
			if rim <= 0 {
				return
			}
			light := foamLight(src, near, m.W, m.H, i%m.W, i/m.W)
			for k := range 3 {
				p := &m.Px[3*i+k]
				*p = byte(min(float64(*p)+light[k]*rim*float64(b.Risen())*linedraw.FoamShine, 255))
			}
		})
	}
}

// foamLight is the light on a film at x, y: what is 18 pixels round it.
func foamLight(src []byte, near *image.RGBA, w, h, x, y int) (light [3]float64) {
	for i := range 8 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 4)
		at := min(max(y+int(sin*18), 0), h-1)*w + min(max(x+int(cos*18), 0), w-1)
		for _, c := range [2][]byte{src[3*at : 3*at+3], nearPixel(near, at)} {
			if c != nil && !isBack(c) {
				for k := range 3 {
					light[k] += float64(c[k]) / 3
				}
			}
		}
	}
	return light
}

// nearPixel is pixel at of near, or nil without one.
func nearPixel(near *image.RGBA, at int) []byte {
	if near == nil {
		return nil
	}
	return near.Pix[4*at : 4*at+3]
}
