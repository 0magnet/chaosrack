package takens

// Spline draws a Catmull-Rom curve through points into vertices, each x, y, z
// and how far along the curve it is, 0 to 1. There are smooth vertices from a
// point to the next, Verts in all, and gain is what a coordinate of 1 becomes.
func Spline(vertices []float32, points [][3]float32, smooth int, gain float32) {
	n := len(points)
	last := Verts(n, smooth) - 1
	if n == 0 || len(vertices) < 4*(last+1) {
		return
	}
	invN := float32(1) / float32(last)
	for i := range points {
		// The curve has a point before the first and after the last, each the
		// same as the one beside it.
		q0, q1, q2, q3 := &points[max(i-1, 0)], &points[i], &points[min(i+1, n-1)], &points[min(i+2, n-1)]
		steps := smooth
		if i == n-1 {
			steps = 1
		}
		first := i * smooth
		part := vertices[4*first : 4*(first+steps)]
		for c := range 3 {
			p0, p1, p2, p3 := q0[c], q1[c], q2[c], q3[c]
			base, once := 2*p1, -p0+p2
			twice, thrice := 2*p0-5*p1+4*p2-p3, -p0+3*p1-3*p2+p3
			for s, at := 0, c; at < len(part); s, at = s+1, at+4 {
				f := float32(s) / float32(smooth)
				part[at] = 0.5 * (base + once*f + twice*f*f + thrice*f*f*f) * gain
			}
		}
		for s := range steps {
			part[4*s+3] = float32(first+s) * invN
		}
	}
}
