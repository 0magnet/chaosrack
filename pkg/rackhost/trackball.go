package rackhost

import "math"

// The page's trackball (pkg/attractor render.go beginDrag and dragMove): a
// drag near the middle of the scene tilts the model about the screen's axes,
// one begun near the rim rolls it about the screen's normal, and either is
// folded back into the X, Y and Z angles the View knobs show.

// trackballPerUnit is the page's turn for a pointer moved one CSS pixel.
const trackballPerUnit = 0.01

// trackballRim is how far out, as a share of the scene's half size, a drag
// begins to roll rather than tilt.
const trackballRim = 0.65

// trackball is a drag on the scene: where it was last and how it turns.
type trackball struct {
	roll      bool
	lastX     float64
	lastY     float64
	lastTheta float64
}

// trackballBegin starts a drag at x, y of a w by h scene whose units are
// shape times as tall as wide.
func trackballBegin(w, h, shape, x, y float64) trackball {
	cx, cy := w/2, h/2*shape
	dx, dy := x-cx, y*shape-cy
	r := min(w, h*shape) / 2
	return trackball{roll: r > 0 && math.Hypot(dx, dy) > trackballRim*r, lastX: x, lastY: y * shape, lastTheta: math.Atan2(dy, dx)}
}

// move turns angle, the X, Y and Z pose, by the drag's step to x, y.
func (t *trackball) move(w, h, shape, x, y float64, angle [3]float64) [3]float64 {
	pose := rotX(angle[0]).mul(rotY(angle[1])).mul(rotZ(angle[2]))
	ax, ay, az := t.step(w, h, shape, x, y).mul(pose).eulerXYZ()
	return [3]float64{wrapTurn(ax), wrapTurn(ay), wrapTurn(az)}
}

// step is the drag's turn from where it was to x, y, about the screen's
// axes.
func (t *trackball) step(w, h, shape, x, y float64) mat3 {
	y *= shape
	var inc mat3
	if t.roll {
		th := math.Atan2(y-h/2*shape, x-w/2)
		d := math.Remainder(th-t.lastTheta, 2*math.Pi)
		t.lastTheta = th
		inc = rotZ(-d)
	} else {
		inc = rotX((y - t.lastY) * trackballPerUnit).mul(rotY((x - t.lastX) * trackballPerUnit))
	}
	t.lastX, t.lastY = x, y
	return inc
}

// mat3 is a rotation, rows of columns, applied to column vectors.
type mat3 [3][3]float64

func (m mat3) mul(b mat3) mat3 {
	var out mat3
	for i := range 3 {
		for j := range 3 {
			for k := range 3 {
				out[i][j] += m[i][k] * b[k][j]
			}
		}
	}
	return out
}

func rotX(a float64) mat3 {
	s, c := math.Sincos(a)
	return mat3{{1, 0, 0}, {0, c, -s}, {0, s, c}}
}

func rotY(a float64) mat3 {
	s, c := math.Sincos(a)
	return mat3{{c, 0, s}, {0, 1, 0}, {-s, 0, c}}
}

func rotZ(a float64) mat3 {
	s, c := math.Sincos(a)
	return mat3{{c, -s, 0}, {s, c, 0}, {0, 0, 1}}
}

// eulerXYZ is the X, Y and Z angles of m built as RotX·RotY·RotZ, as the
// page's decomposeXYZ takes them, the roll folded into X at the poles.
func (m mat3) eulerXYZ() (x, y, z float64) {
	sy := max(-1, min(1, m[0][2]))
	y = math.Asin(sy)
	if math.Abs(m[2][2]) > 1e-4 || math.Abs(m[1][2]) > 1e-4 {
		return math.Atan2(-m[1][2], m[2][2]), y, math.Atan2(-m[0][1], m[0][0])
	}
	if sy < 0 {
		return math.Atan2(-m[1][0], m[1][1]), y, 0
	}
	return math.Atan2(m[1][0], m[1][1]), y, 0
}

// wrapTurn folds an angle into [0, 2π).
func wrapTurn(a float64) float64 {
	a = math.Mod(a, 2*math.Pi)
	if a < 0 {
		a += 2 * math.Pi
	}
	return a
}

// PoseSet turns the model to x, y and z degrees, as the page's rot= link
// does (attractor applyRot), from the next scene on.
func (r *Rack) PoseSet(deg [3]float64) {
	a := [3]float64{deg[0] * math.Pi / 180, deg[1] * math.Pi / 180, deg[2] * math.Pi / 180}
	r.mu.Lock()
	r.poseTo = &a
	r.mu.Unlock()
}
