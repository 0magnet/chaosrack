package shader

import "math"

// ssfRateDefault is PARAMS where a smooth control leaves it out
// (https://app.synesthesia.live/docs/ssf/json.html, Control Options).
const ssfRateDefault = 0.01

// ControlMotion carries the controls whose Motion is not MotionNone from
// frame to frame. Its zero value is ready; a new program starts it over.
type ControlMotion struct {
	prog *Program
	cur  [][4]float64 // where each control's value is
	aim  []float64    // a smooth bang's target, 0 or 1
	on   []bool       // whether the knob was on last frame
	seen bool         // the first frame has set cur
}

// Step moves vals, the controls' values with the knobs where they are, by
// how each control's Motion follows its knob, dt seconds on.
func (m *ControlMotion) Step(p *Program, vals []Value, dt float64) {
	if p != m.prog || len(m.cur) != len(p.Controls) {
		m.prog, m.seen = p, false
		m.cur = make([][4]float64, len(p.Controls))
		m.aim = make([]float64, len(p.Controls))
		m.on = make([]bool, len(p.Controls))
	}
	frames := max(dt*60, 0)
	for i, c := range p.Controls {
		if i >= len(vals) || c.Motion == MotionNone {
			continue
		}
		v := &vals[i]
		knob := [4]float64{float64(v.F[0]), float64(v.F[1]), float64(v.F[2]), float64(v.F[3])}
		cur := &m.cur[i]
		rate := c.Rate
		if rate <= 0 || rate > 1 {
			rate = ssfRateDefault
		}
		// The share of the way a value eases each frame, at any frame rate.
		ease := 1 - math.Pow(1-rate, frames)
		rising := v.B && !m.on[i]
		m.on[i] = v.B
		switch c.Motion {
		case MotionSmooth:
			if !m.seen {
				*cur = knob
			}
			for k := range cur {
				cur[k] += (knob[k] - cur[k]) * ease
			}
		case MotionSpeed:
			for k := range cur {
				cur[k] += knob[k] * dt
			}
		case MotionBang:
			cur[0] = c.Min
			if rising && m.seen {
				cur[0] = c.Max
			}
		case MotionBangSmooth:
			if !m.seen {
				cur[0] = c.Min
			}
			if rising && m.seen {
				m.aim[i] = 1
			}
			env := (cur[0] - c.Min) / nonzero(c.Max-c.Min)
			env += (m.aim[i] - env) * ease
			if m.aim[i] == 1 && env > 0.99 {
				m.aim[i] = 0
			}
			cur[0] = c.Min + env*(c.Max-c.Min)
		case MotionCounter, MotionCounterSmooth:
			if rising && m.seen {
				m.aim[i]++
			}
			if c.Motion == MotionCounter {
				cur[0] = m.aim[i]
			} else {
				cur[0] += (m.aim[i] - cur[0]) * ease
			}
		}
		for k := range v.F {
			v.F[k] = float32(cur[k])
		}
	}
	m.seen = true
}

func nonzero(x float64) float64 {
	if x == 0 {
		return 1
	}
	return x
}
