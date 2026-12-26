package rasterview

import (
	"image"
	"image/color"
	"math"
	"sort"
)

// RenderMesh draws triangles with a picture on them, as the page's skins
// are drawn (skin_js.go): verts are x, y, z, u, v each, v 0 the picture's
// bottom row, and idx three a triangle. The nearest triangle wins each
// pixel. The picture is mapped across a triangle as it lands on the
// screen, which is exact for an orthographic view and close for a distant
// camera.
func (v View) RenderMesh(dst *image.RGBA, verts []float32, idx []uint16, pic *image.RGBA, maxLen float64) {
	b := dst.Bounds()
	pw, ph := b.Dx(), b.Dy()
	if pic == nil || pw == 0 || ph == 0 || pic.Rect.Empty() {
		return
	}
	if maxLen <= 0 {
		maxLen = 1
	}
	p := v.projector(pw, ph, maxLen)
	n := len(verts) / 5
	sx, sy, sz := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range n {
		sx[i], sy[i], sz[i] = p.at(float64(verts[5*i]), float64(verts[5*i+1]), float64(verts[5*i+2]))
	}
	depth := make([]float64, pw*ph)
	for i := range depth {
		depth[i] = math.Inf(-1)
	}
	tw, th := pic.Rect.Dx(), pic.Rect.Dy()
	for t := 0; t+2 < len(idx); t += 3 {
		a, c, e := int(idx[t]), int(idx[t+1]), int(idx[t+2])
		if a >= n || c >= n || e >= n {
			continue
		}
		det := (sx[c]-sx[a])*(sy[e]-sy[a]) - (sx[e]-sx[a])*(sy[c]-sy[a])
		if math.Abs(det) < 1e-9 {
			continue
		}
		x0 := max(int(math.Floor(min(sx[a], sx[c], sx[e]))), 0)
		x1 := min(int(math.Ceil(max(sx[a], sx[c], sx[e]))), pw)
		y0 := max(int(math.Floor(min(sy[a], sy[c], sy[e]))), 0)
		y1 := min(int(math.Ceil(max(sy[a], sy[c], sy[e]))), ph)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px, py := float64(x)+0.5, float64(y)+0.5
				// Barycentric weights of c and e; a takes the rest.
				wc := ((px-sx[a])*(sy[e]-sy[a]) - (sx[e]-sx[a])*(py-sy[a])) / det
				we := ((sx[c]-sx[a])*(py-sy[a]) - (px-sx[a])*(sy[c]-sy[a])) / det
				wa := 1 - wc - we
				if wa < 0 || wc < 0 || we < 0 {
					continue
				}
				z := wa*sz[a] + wc*sz[c] + we*sz[e]
				if z <= depth[y*pw+x] {
					continue
				}
				u := wa*float64(verts[5*a+3]) + wc*float64(verts[5*c+3]) + we*float64(verts[5*e+3])
				vv := wa*float64(verts[5*a+4]) + wc*float64(verts[5*c+4]) + we*float64(verts[5*e+4])
				if u < 0 || u > 1 {
					u -= math.Floor(u) // the picture begins again, as in the page's shader
				}
				col := min(max(int(u*float64(tw)), 0), tw-1)
				row := min(max(int((1-vv)*float64(th)), 0), th-1)
				c := pic.RGBAAt(pic.Rect.Min.X+col, pic.Rect.Min.Y+row)
				if v.Holes && c.A < HoleAlpha {
					continue
				}
				depth[y*pw+x] = z
				if c.A < 255 {
					c = over(c, dst.RGBAAt(b.Min.X+x, b.Min.Y+y))
				}
				dst.SetRGBA(b.Min.X+x, b.Min.Y+y, c)
			}
		}
	}
}

// over is c drawn over what is there, both with their alpha in them.
func over(c, was color.RGBA) color.RGBA {
	if c.A == 255 {
		return c
	}
	part := func(a, b uint8) uint8 { return uint8(min(int(a)+(int(b)*int(255-c.A)+127)/255, 255)) } //nolint:gosec // 255 at most
	return color.RGBA{part(c.R, was.R), part(c.G, was.G), part(c.B, was.B), part(c.A, was.A)}
}

// MeshTriangles is the mesh verts and idx, as RenderMesh takes them, where
// it lands in a pw by ph frame: x and y in pixels from the top left, then u
// and v, three points a triangle, the farthest triangle first, for a GPU
// to paint over one another with no depth buffer.
func (v View) MeshTriangles(verts []float32, idx []uint16, pw, ph int, maxLen float64) []float32 {
	if pw <= 0 || ph <= 0 {
		return nil
	}
	if maxLen <= 0 {
		maxLen = 1
	}
	p := v.projector(pw, ph, maxLen)
	n := len(verts) / 5
	sx, sy, sz := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range n {
		sx[i], sy[i], sz[i] = p.at(float64(verts[5*i]), float64(verts[5*i+1]), float64(verts[5*i+2]))
	}
	type tri struct {
		at    int
		depth float64
	}
	tris := make([]tri, 0, len(idx)/3)
	for t := 0; t+2 < len(idx); t += 3 {
		a, c, e := int(idx[t]), int(idx[t+1]), int(idx[t+2])
		if a >= n || c >= n || e >= n {
			continue
		}
		tris = append(tris, tri{t, sz[a] + sz[c] + sz[e]})
	}
	// A larger z is nearer the viewer (RenderMesh).
	sort.SliceStable(tris, func(i, j int) bool { return tris[i].depth < tris[j].depth })
	out := make([]float32, 0, len(tris)*12)
	for _, tr := range tris {
		for _, k := range idx[tr.at : tr.at+3] {
			out = append(out, float32(sx[k]), float32(sy[k]), verts[5*int(k)+3], verts[5*int(k)+4])
		}
	}
	return out
}

// HoleAlpha is how opaque a picture's pixel is, of 255, at the least to hide what
// is behind it.
const HoleAlpha = 13

// over is c, whose colors are premultiplied, over under.
func over(c, under color.RGBA) color.RGBA {
	left := 255 - uint32(c.A)
	mix := func(a, b uint8) uint8 { return uint8(uint32(a) + (uint32(b)*left+127)/255) } //nolint:gosec // no more than 255, as a is no more than c.A
	return color.RGBA{mix(c.R, under.R), mix(c.G, under.G), mix(c.B, under.B), mix(c.A, under.A)}
}
