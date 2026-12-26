package basin

import "math"

// The rest beside a point. What winds in on one may take longer than anybody
// waits, so it is found from where a tick moves nothing (Newton's method).

type matrix [4][4]float64

// restSteps is how many steps of Newton's method are taken, and restNudge how
// far aside of a place, in the system's sizes, a tick is tried for its slope.
const (
	restSteps = 12
	restNudge = 1e-6
)

// rest is the place beside v that a tick leaves alone, if there is one that
// everything near it winds in on.
func (e *Ends) rest(v State) (at State, found bool) {
	from := v
	for range restSteps {
		slope, moved := e.slope(v)
		for i := range slope {
			slope[i][i]--
		}
		step, ok := slope.solve(moved)
		if !ok {
			return v, false
		}
		for i := range v {
			v[i] -= step[i]
		}
		if !(e.apart(&v, &from) < 1) {
			return v, false
		}
	}
	slope, moved := e.slope(v)
	if e.apart(&moved, &State{}) > 1e-18 {
		return v, false
	}
	// The slope to the power of 16384 says what is left after that many ticks.
	for range 14 {
		slope = slope.times(slope)
	}
	return v, slope.most() < 0.1
}

// most is the largest of m, whatever its sign.
func (m matrix) most() float64 {
	out := 0.0
	for i := range m {
		for k := range m {
			out = max(out, math.Abs(m[i][k]))
		}
	}
	return out
}

// slope is how a tick from beside v ends beside the one from v, by how far
// aside it began, and moved how far the one from v goes.
func (e *Ends) slope(v State) (slope matrix, moved State) {
	to := v
	e.law.Tick(&to)
	for i := range v {
		moved[i] = to[i] - v[i]
		if e.unit[i] == 0 {
			continue
		}
		aside, nudge := v, restNudge*e.system.Size[i]
		aside[i] += nudge
		e.law.Tick(&aside)
		for k := range v {
			slope[k][i] = (aside[k] - to[k]) / nudge
		}
	}
	return slope, moved
}

func (m matrix) times(n matrix) (out matrix) {
	for i := range out {
		for k := range out {
			for j := range out {
				out[i][k] += m[i][j] * n[j][k]
			}
		}
	}
	return out
}

// solve is the x for which m times x is b, if there is just one.
func (m matrix) solve(b State) (x State, ok bool) {
	for i := range m {
		most := i
		for k := i; k < len(m); k++ {
			if math.Abs(m[k][i]) > math.Abs(m[most][i]) {
				most = k
			}
		}
		m[i], m[most], b[i], b[most] = m[most], m[i], b[most], b[i]
		if !(math.Abs(m[i][i]) > 1e-12) {
			return x, false
		}
		for k := i + 1; k < len(m); k++ {
			part := m[k][i] / m[i][i]
			for j := i; j < len(m); j++ {
				m[k][j] -= part * m[i][j]
			}
			b[k] -= part * b[i]
		}
	}
	for i := len(m) - 1; i >= 0; i-- {
		x[i] = b[i]
		for j := i + 1; j < len(m); j++ {
			x[i] -= m[i][j] * x[j]
		}
		x[i] /= m[i][i]
	}
	return x, true
}
