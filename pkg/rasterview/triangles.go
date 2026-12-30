package rasterview

import (
	"image"
	"image/color"
	"math"
)

// TrianglesRaster draws pic on tris, as MeshTriangles and QuadTriangles have them, into dst
// at scale k from at: for a small copy of what a GPU draws. shift scrolls the picture left
// by that share of its width.
func TrianglesRaster(dst *image.RGBA, tris []float32, pic *image.RGBA, k float64, at image.Point, shift float64) {
	if pic == nil || pic.Rect.Empty() {
		return
	}
	wide, high := pic.Rect.Dx(), pic.Rect.Dy()
	tw, th := float64(wide), float64(high)
	for ; len(tris) >= 12; tris = tris[12:] {
		x := func(i int) float64 { return float64(tris[4*i])*k + float64(at.X) }
		y := func(i int) float64 { return float64(tris[4*i+1])*k + float64(at.Y) }
		ax, ay := x(0), y(0)
		bx, by, cx, cy := x(1)-ax, y(1)-ay, x(2)-ax, y(2)-ay
		det := bx*cy - cx*by
		if math.Abs(det) < 1e-9 {
			continue
		}
		// The picture's place moves this much for a pixel across and one down.
		along := func(of int) (from, dx, dy float64) {
			from = float64(tris[of])
			b, c := float64(tris[4+of])-from, float64(tris[8+of])-from
			return from, (b*cy - c*by) / det, (c*bx - b*cx) / det
		}
		u, ux, uy := along(2)
		v, vx, vy := along(3)
		// Up to two texels each way: enough that fine lines neither vanish nor flicker.
		most := max(math.Hypot(ux*tw, vx*th), math.Hypot(uy*tw, vy*th))
		n := min(max(int(math.Ceil(most)), 1), 2)
		var off [2]float64
		for i := range n {
			off[i] = (float64(i)+0.5)/float64(n) - 0.5
		}
		box := image.Rect(int(math.Floor(ax+min(0, bx, cx))), int(math.Floor(ay+min(0, by, cy))),
			int(math.Ceil(ax+max(0, bx, cx))), int(math.Ceil(ay+max(0, by, cy)))).Intersect(dst.Rect)
		for py := box.Min.Y; py < box.Max.Y; py++ {
			for px := box.Min.X; px < box.Max.X; px++ {
				dx, dy := float64(px)+0.5-ax, float64(py)+0.5-ay
				wb, wc := (dx*cy-cx*dy)/det, (bx*dy-dx*by)/det
				if wb < 0 || wc < 0 || wb+wc > 1 {
					continue
				}
				var sum [4]int
				for i := range n * n {
					pu := (u + ux*(dx+off[i%n]) + uy*(dy+off[i/n]) + shift) * tw
					pv := (1 - v - vx*(dx+off[i%n]) - vy*(dy+off[i/n])) * th
					col, row := int(pu), min(max(int(pv), 0), high-1)
					if pu < 0 || col >= wide {
						col = min(int(pu-math.Floor(pu/tw)*tw), wide-1)
					}
					c := pic.Pix[row*pic.Stride+4*col:][:4:4]
					sum[0], sum[1], sum[2], sum[3] = sum[0]+int(c[0]), sum[1]+int(c[1]), sum[2]+int(c[2]), sum[3]+int(c[3])
				}
				mean := func(s int) uint8 { return uint8(s / (n * n)) } //nolint:gosec // a mean of bytes is one
				dst.SetRGBA(px, py, over(color.RGBA{mean(sum[0]), mean(sum[1]), mean(sum[2]), mean(sum[3])}, dst.RGBAAt(px, py)))
			}
		}
	}
}
