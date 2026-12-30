package linedraw

import (
	"image"
	"math"
	"slices"
)

// The matrices are column-major, as GL takes them: element (row r,
// column c) is at 4*c+r.

// Identity is the identity matrix.
func Identity() [16]float32 {
	return [16]float32{0: 1, 5: 1, 10: 1, 15: 1}
}

// Mul is a·b.
func Mul(a, b [16]float32) [16]float32 {
	var out [16]float32
	for c := range 4 {
		for r := range 4 {
			var s float32
			for k := range 4 {
				s += a[4*k+r] * b[4*c+k]
			}
			out[4*c+r] = s
		}
	}
	return out
}

// Rotation is Rx(ax)·Ry(ay)·Rz(az), the pose the page builds from its X, Y
// and Z angles (rebuildModelMatrix) and rasterview projects with.
func Rotation(ax, ay, az float64) [16]float32 {
	return Mul(Mul(rotX(ax), rotY(ay)), rotZ(az))
}

func rotX(a float64) [16]float32 {
	s, c := math.Sincos(a)
	m := Identity()
	m[5], m[6], m[9], m[10] = float32(c), float32(s), float32(-s), float32(c)
	return m
}

func rotY(a float64) [16]float32 {
	s, c := math.Sincos(a)
	m := Identity()
	m[0], m[2], m[8], m[10] = float32(c), float32(-s), float32(s), float32(c)
	return m
}

func rotZ(a float64) [16]float32 {
	s, c := math.Sincos(a)
	m := Identity()
	m[0], m[1], m[4], m[5] = float32(c), float32(s), float32(-s), float32(c)
	return m
}

// Translation moves by x, y, z.
func Translation(x, y, z float32) [16]float32 {
	m := Identity()
	m[12], m[13], m[14] = x, y, z
	return m
}

// Apply is m·(x, y, z, 1), divided by w.
func Apply(m [16]float32, x, y, z float32) (float32, float32, float32) {
	w := m[3]*x + m[7]*y + m[11]*z + m[15]
	if w == 0 {
		w = 1
	}
	return (m[0]*x + m[4]*y + m[8]*z + m[12]) / w,
		(m[1]*x + m[5]*y + m[9]*z + m[13]) / w,
		(m[2]*x + m[6]*y + m[10]*z + m[14]) / w
}

// Frame is where rasterview puts a posed point in a frame of pixels: the
// picture's middle at the center, Scale pixels a model unit across the
// height (a pixel Aspect times as wide as tall), a camera Dist off (0 for
// none), and a pan in model units.
type Frame struct {
	W, H       int
	Scale      float64
	Aspect     float64
	Dist       float64
	PanX, PanY float64
	// Down puts the frame's row 0 at clip y -1, for a target whose row 0
	// is shown at the top, as Gio's textures are.
	Down bool
}

// Projection is the P for f: a posed point (x, y, z) lands where
// rasterview's projector puts it, x' = cx + (x·d + PanX)·Scale/Aspect and
// y' = cy − (y·d + PanY)·Scale with d = Dist/(Dist − z), as clip
// coordinates over the frame. Depth is left at 0: lines are drawn in order.
func Projection(f Frame) [16]float32 {
	aspect := f.Aspect
	if aspect <= 0 {
		aspect = 1
	}
	kx := 2 * f.Scale / (aspect * float64(max(f.W, 1)))
	ky := 2 * f.Scale / float64(max(f.H, 1))
	if f.Down {
		ky = -ky
	}
	// w = 1 − z/Dist; clip x = kx·(x + PanX·w), clip y = ky·(y + PanY·w).
	var m [16]float32
	m[0] = float32(kx)
	m[12] = float32(kx * f.PanX)
	m[5] = float32(ky)
	m[13] = float32(ky * f.PanY)
	m[15] = 1
	if f.Dist > 0 {
		m[8] = float32(-kx * f.PanX / f.Dist)
		m[9] = float32(-ky * f.PanY / f.Dist)
		m[11] = float32(-1 / f.Dist)
	}
	return m
}

// ProjectionWidened is p, the projection for a frame of size with its row 0 at clip y
// -1, for a frame of wide that has that one's top left at at.
func ProjectionWidened(p [16]float32, size, wide, at image.Point) [16]float32 {
	sx, sy := float32(size.X)/float32(max(wide.X, 1)), float32(size.Y)/float32(max(wide.Y, 1))
	tx := float32(2*at.X+size.X)/float32(max(wide.X, 1)) - 1
	ty := float32(2*at.Y+size.Y)/float32(max(wide.Y, 1)) - 1
	for col := range slices.Chunk(p[:], 4) {
		col[0], col[1] = sx*col[0]+tx*col[3], sy*col[1]+ty*col[3]
	}
	return p
}
