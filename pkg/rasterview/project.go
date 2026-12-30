package rasterview

import (
	"image"
	"image/color"
	"math"
)

// eyeNear is how near the eye a figure is still drawn, in the model's units: the
// near plane of the page's projection (attractor's stage_js.go).
const eyeNear = 1

// projector places model points in a frame: a View's pose, perspective,
// pan and scale, for a frame of a size and a model of a reach.
type projector struct {
	v                      View
	cx, cy, r, aspect      float64
	sinX, cosX, sinY, cosY float64
	sinZ, cosZ             float64
}

// projector frames a model reaching maxLen from the origin in a pw by ph
// frame: it fills Scale of the half-frame.
func (v View) projector(pw, ph int, maxLen float64) projector {
	scale := v.Scale
	if scale == 0 {
		scale = 0.85
	}
	p := projector{v: v, cx: float64(pw) / 2, cy: float64(ph) / 2, aspect: v.PixelAspect}
	// r is in the height's pixels; a pixel's width is aspect of that.
	if p.aspect <= 0 {
		p.aspect = 1
	}
	p.r = math.Min(p.cx*p.aspect, p.cy) * scale / maxLen
	if v.Lens > 0 {
		p.v.Dist = p.cy / (p.r * v.Lens)
	}
	if p.v.Dist > 0 {
		p.v.Cut.eye = p.v.Dist - min(eyeNear, p.v.Dist/5)
	}
	p.sinX, p.cosX = math.Sin(v.AngleX), math.Cos(v.AngleX)
	p.sinY, p.cosY = math.Sin(v.AngleY), math.Cos(v.AngleY)
	p.sinZ, p.cosZ = math.Sin(v.AngleZ), math.Cos(v.AngleZ)
	return p
}

// at is where a model point lands in the frame, and its depth toward the
// viewer.
func (p projector) at(x0, y0, z0 float64) (sx, sy, z float64) {
	// Rz, then Ry, then Rx — Rx·Ry·Rz applied to a column vector.
	x1, y1 := x0*p.cosZ-y0*p.sinZ, x0*p.sinZ+y0*p.cosZ
	x2, z2 := x1*p.cosY+z0*p.sinY, -x1*p.sinY+z0*p.cosY
	y3, z3 := y1*p.cosX-z2*p.sinX, y1*p.sinX+z2*p.cosX

	persp := 1.0
	if p.v.Dist > 0 {
		persp = p.v.Dist / (p.v.Dist - min(z3, p.v.Cut.eye))
	}
	return p.cx + (x2*persp+p.v.PanX)*p.r/p.aspect, p.cy - (y3*persp+p.v.PanY)*p.r, z3
}

// PointPlace is where model point p lands in a pw by ph frame of a model
// reaching maxLen, in pixels, and how far it comes toward the viewer.
func (v View) PointPlace(p [3]float64, pw, ph int, maxLen float64) (x, y, near float64) {
	return v.projector(pw, ph, maxLen).at(p[0], p[1], p[2])
}

// PointAt undoes PointPlace.
func (v View) PointAt(x, y, near float64, pw, ph int, maxLen float64) [3]float64 {
	p := v.projector(pw, ph, maxLen)
	persp := 1.0
	if p.v.Dist > 0 {
		persp = p.v.Dist / (p.v.Dist - near)
	}
	x3 := ((x-p.cx)*p.aspect/p.r - v.PanX) / persp
	y3 := ((p.cy-y)/p.r - v.PanY) / persp
	y2, z2 := y3*p.cosX+near*p.sinX, near*p.cosX-y3*p.sinX
	x1, z0 := x3*p.cosY-z2*p.sinY, x3*p.sinY+z2*p.cosY
	return [3]float64{x1*p.cosZ + y2*p.sinZ, y2*p.cosZ - x1*p.sinZ, z0}
}

// Quad is a picture on a flat quad in model space.
type Quad struct {
	// BL, BR and TL are its bottom-left, bottom-right and top-left corners;
	// the picture's bottom row lies along BL–BR.
	BL, BR, TL [3]float64
	Pic        *image.RGBA
	// Shift scrolls the picture left by that fraction of its width, wrapping
	// round: what was at Shift is at the quad's left edge, as the page's
	// textured shader offsets a scrolling texture.
	Shift float64
	// Average makes each pixel of a picture drawn smaller than it is the
	// average of the texels under it, not the nearest one, so fine detail
	// that scrolls does not flicker as it crosses the pixel grid.
	Average bool
	// Smooth runs a picture's texels together, as a photograph's are, and has
	// none wrap round at its edges.
	Smooth bool
	// Holes is that the picture may be transparent, its colors premultiplied:
	// it is drawn over what is there.
	Holes bool
}

// QuadCorners are where q's bottom-left, bottom-right and top-left corners
// land in a pw by ph frame, as RenderQuad places them, for a GPU to draw q.
func (v View) QuadCorners(q Quad, pw, ph int, maxLen float64) (bl, br, tl [2]float64) {
	if maxLen <= 0 {
		maxLen = 1
	}
	p := v.projector(pw, ph, maxLen)
	bl[0], bl[1], _ = p.at(q.BL[0], q.BL[1], q.BL[2])
	br[0], br[1], _ = p.at(q.BR[0], q.BR[1], q.BR[2])
	tl[0], tl[1], _ = p.at(q.TL[0], q.TL[1], q.TL[2])
	return bl, br, tl
}

// RenderQuad draws q, posed and framed as Render poses and frames a model
// reaching maxLen from the origin: the quad's corners land where Render would
// put them as vertices. Each pixel takes the nearest of pic's, as the page samples a
// texture of yes-or-no cells, unless q is Smooth. A quad seen from behind is drawn
// mirrored, as WebGL draws it with no culling.
//
// The quad is mapped as the camera sees it: a parallelogram with no perspective.
func (v View) RenderQuad(dst *image.RGBA, q Quad, maxLen float64) {
	bl, br, tl, pic := q.BL, q.BR, q.TL, q.Pic
	if pic == nil {
		return
	}
	b := dst.Bounds()
	pw, ph := b.Dx(), b.Dy()
	tw, th := pic.Rect.Dx(), pic.Rect.Dy()
	if pw == 0 || ph == 0 || tw == 0 || th == 0 {
		return
	}
	if maxLen <= 0 {
		maxLen = 1
	}
	p := v.projector(pw, ph, maxLen)
	ox, oy, _ := p.at(bl[0], bl[1], bl[2])
	ux, uy, _ := p.at(br[0], br[1], br[2])
	vx, vy, _ := p.at(tl[0], tl[1], tl[2])
	ux, uy, vx, vy = ux-ox, uy-oy, vx-ox, vy-oy
	det := ux*vy - uy*vx
	if math.Abs(det) < 1e-9 {
		return // edge-on: a line of no width
	}
	seen := p.quadSeen(q)
	fx, fy, _ := p.at(br[0]+tl[0]-bl[0], br[1]+tl[1]-bl[1], br[2]+tl[2]-bl[2])
	x0, x1 := min(ox, ox+ux, ox+vx, fx), max(ox, ox+ux, ox+vx, fx)
	y0, y1 := min(oy, oy+uy, oy+vy, fy), max(oy, oy+uy, oy+vy, fy)
	// A pixel's footprint in texels: a parallelogram maps every pixel alike.
	fu := (math.Abs(vy) + math.Abs(vx)) / math.Abs(det) * float64(tw)
	fv := (math.Abs(uy) + math.Abs(ux)) / math.Abs(det) * float64(th)
	average := q.Average && (fu > 1 || fv > 1)
	smaller := fu > 1 || fv > 1
	put := func(x, y int, c color.RGBA) {
		if q.Holes && c.A < 255 {
			c = over(c, dst.RGBAAt(b.Min.X+x, b.Min.Y+y))
		}
		dst.SetRGBA(b.Min.X+x, b.Min.Y+y, c)
	}
	for y := max(int(math.Floor(y0)), 0); y < min(int(math.Ceil(y1)), ph); y++ {
		for x := max(int(math.Floor(x0)), 0); x < min(int(math.Ceil(x1)), pw); x++ {
			// The pixel's center as s along bl–br and t along bl–tl.
			s, t := seen.at(float64(x)+0.5, float64(y)+0.5)
			if s < 0 || s >= 1 || t < 0 || t >= 1 {
				continue
			}
			u := s + q.Shift
			u -= math.Floor(u)
			if q.Smooth {
				if smaller {
					put(x, y, areaAverage(pic, u*float64(tw), (1-t)*float64(th), fu, fv, false))
				} else {
					put(x, y, texelsBetween(pic, u*float64(tw), (1-t)*float64(th)))
				}
				continue
			}
			if average {
				put(x, y, areaAverage(pic, u*float64(tw), (1-t)*float64(th), fu, fv, true))
				continue
			}
			c := pic.RGBAAt(pic.Rect.Min.X+min(int(u*float64(tw)), tw-1), pic.Rect.Min.Y+th-1-int(t*float64(th)))
			put(x, y, c)
		}
	}
}

// texelsBetween is pic at column u and row v from the top, run together from the
// four texels round it, as a texture sampled linearly and clamped is.
func texelsBetween(pic *image.RGBA, u, v float64) color.RGBA {
	tw, th := pic.Rect.Dx(), pic.Rect.Dy()
	u, v = min(max(u-0.5, 0), float64(tw-1)), min(max(v-0.5, 0), float64(th-1))
	col, row := int(u), int(v)
	fu, fv := int((u-float64(col))*256), int((v-float64(row))*256)
	a := row*pic.Stride + 4*col
	right, down := 0, 0
	if col+1 < tw {
		right = 4
	}
	if row+1 < th {
		down = pic.Stride
	}
	p := pic.Pix[a : a+down+right+4]
	mix := func(c int) uint8 {
		top := int(p[c])*(256-fu) + int(p[right+c])*fu
		low := int(p[down+c])*(256-fu) + int(p[down+right+c])*fu
		return uint8((top*(256-fv) + low*fv) >> 16) //nolint:gosec // between four bytes
	}
	return color.RGBA{R: mix(0), G: mix(1), B: mix(2), A: mix(3)}
}

// areaAverage is the average of pic over the box fu by fv texels centered on
// column u and row v from the top, each texel weighted by how much of it the
// box covers. Columns wrap round if wrap says, as Shift scrolls them, and stop
// at the edges as the rows do if not.
func areaAverage(pic *image.RGBA, u, v, fu, fv float64, wrap bool) color.RGBA {
	tw, th := pic.Rect.Dx(), pic.Rect.Dy()
	fu, fv = max(fu, 1), max(fv, 1)
	u0, u1 := u-fu/2, u+fu/2
	if !wrap {
		u0, u1 = max(u0, 0), min(u1, float64(tw))
	}
	v0, v1 := max(v-fv/2, 0), min(v+fv/2, float64(th))
	var r, g, bl, a, sum float64
	for row := int(math.Floor(v0)); float64(row) < v1; row++ {
		wv := math.Min(v1, float64(row+1)) - math.Max(v0, float64(row))
		if wv <= 0 {
			continue
		}
		for col := int(math.Floor(u0)); float64(col) < u1; col++ {
			w := wv * (math.Min(u1, float64(col+1)) - math.Max(u0, float64(col)))
			if w <= 0 {
				continue
			}
			cx := ((col % tw) + tw) % tw
			c := pic.RGBAAt(pic.Rect.Min.X+cx, pic.Rect.Min.Y+min(row, th-1))
			r, g, bl, a = r+w*float64(c.R), g+w*float64(c.G), bl+w*float64(c.B), a+w*float64(c.A)
			sum += w
		}
	}
	if sum == 0 {
		return color.RGBA{}
	}
	return color.RGBA{R: uint8(r/sum + 0.5), G: uint8(g/sum + 0.5), B: uint8(bl/sum + 0.5), A: uint8(a/sum + 0.5)}
}

// Depth is how far model point p comes toward the viewer once posed: of
// several flat things drawn without a depth test, the least deep goes first.
func (v View) Depth(p [3]float64) float64 {
	_, _, z := v.projector(1, 1, 1).at(p[0], p[1], p[2])
	return z
}

// Rows are the directions, in the model, that lie across the picture, up it and
// toward the viewer.
func (v View) Rows() (rows [3][3]float64) {
	v = View{AngleX: v.AngleX, AngleY: v.AngleY, AngleZ: v.AngleZ, Scale: 1}
	for axis := range 3 {
		var p [3]float64
		p[axis] = 1
		x, y, near := v.projector(2, 2, 1).at(p[0], p[1], p[2])
		rows[0][axis], rows[1][axis], rows[2][axis] = x-1, 1-y, near
	}
	return rows
}

// quadSeen finds where on a quad a pixel of the frame is.
type quadSeen struct {
	p       projector
	o, u, v [3]float64 // its bottom-left corner and its edges from there, posed
}

func (p projector) quadSeen(q Quad) quadSeen {
	rows := p.v.Rows()
	posed := func(a, b [3]float64) (out [3]float64) {
		for i, row := range rows {
			for k := range 3 {
				out[i] += row[k] * (a[k] - b[k])
			}
		}
		return out
	}
	return quadSeen{p: p, o: posed(q.BL, [3]float64{}), u: posed(q.BR, q.BL), v: posed(q.TL, q.BL)}
}

// at is pixel sx, sy as the share along the bottom edge and up the left one.
func (q *quadSeen) at(sx, sy float64) (s, t float64) {
	p := &q.p
	x := (sx-p.cx)*p.aspect/p.r - p.v.PanX
	y := (p.cy-sy)/p.r - p.v.PanY
	near := 0.0
	if p.v.Dist > 0 {
		near = 1 / p.v.Dist
	}
	// A point at depth z is seen at x where it is x times 1-z/Dist across.
	a, b, e := q.u[0]+x*q.u[2]*near, q.v[0]+x*q.v[2]*near, x*(1-q.o[2]*near)-q.o[0]
	c, d, f := q.u[1]+y*q.u[2]*near, q.v[1]+y*q.v[2]*near, y*(1-q.o[2]*near)-q.o[1]
	det := a*d - b*c
	return (e*d - b*f) / det, (a*f - e*c) / det
}

// QuadTriangles is q where it lands in a pw by ph frame, in triangles so small that
// a picture run straight over each looks as the camera has it: x and y in pixels,
// then u and v, as MeshTriangles has them. It is nil for a view with no perspective
// or one that q faces, whose QuadCorners are all of it.
func (v View) QuadTriangles(q Quad, pw, ph int, maxLen float64) []float32 {
	p := v.projector(pw, ph, max(maxLen, 1e-9))
	seen := p.quadSeen(q)
	if reach := math.Hypot(q.BR[0]-q.BL[0], q.BR[1]-q.BL[1]) * 1e-6; p.v.Dist <= 0 || math.Abs(seen.u[2]) < reach && math.Abs(seen.v[2]) < reach {
		return nil
	}
	const across = 12
	out := make([]float32, 0, across*across*6*4)
	corner := func(i, j int) {
		s, t := float64(i)/across, float64(j)/across
		var at [3]float64
		for k := range at {
			at[k] = q.BL[k] + s*(q.BR[k]-q.BL[k]) + t*(q.TL[k]-q.BL[k])
		}
		x, y, _ := p.at(at[0], at[1], at[2])
		out = append(out, float32(x), float32(y), float32(s), float32(t))
	}
	for j := range across {
		for i := range across {
			for _, c := range [6][2]int{{0, 0}, {1, 0}, {0, 1}, {0, 1}, {1, 0}, {1, 1}} {
				corner(i+c[0], j+c[1])
			}
		}
	}
	return out
}
