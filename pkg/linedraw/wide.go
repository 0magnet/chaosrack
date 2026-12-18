package linedraw

import "math"

// SegmentsWide turns segments, pairs of x, y, r, g, b vertices as
// rasterview records them, into two triangles each, width pixels across and
// half a width past each end, as wide as rasterview's square brush.
func SegmentsWide(segs []float32, width float32) []float32 {
	const n = 5
	half := width / 2
	tri := make([]float32, 0, len(segs)*3)
	for i := 0; i+2*n <= len(segs); i += 2 * n {
		a, b := segs[i:i+n], segs[i+n:i+2*n]
		dx, dy := b[0]-a[0], b[1]-a[1]
		d := float32(math.Sqrt(float64(dx*dx + dy*dy)))
		if d == 0 {
			dx, dy, d = 1, 0, 1
		}
		// Along and across the line, half the brush each way.
		ux, uy := dx/d*half, dy/d*half
		nx, ny := -uy, ux
		tri = append(tri,
			a[0]-ux+nx, a[1]-uy+ny, a[2], a[3], a[4],
			a[0]-ux-nx, a[1]-uy-ny, a[2], a[3], a[4],
			b[0]+ux+nx, b[1]+uy+ny, b[2], b[3], b[4],
			b[0]+ux+nx, b[1]+uy+ny, b[2], b[3], b[4],
			a[0]-ux-nx, a[1]-uy-ny, a[2], a[3], a[4],
			b[0]+ux-nx, b[1]+uy-ny, b[2], b[3], b[4])
	}
	return tri
}
