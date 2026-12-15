package shader

import (
	"math"
	"strconv"
)

// KnobCount is how many knobs a shader's controls share, in the order it
// lists them. A point takes two.
const KnobCount = 8

// KnobSlot is what one knob turns: a control, and for a point which axis.
type KnobSlot struct {
	Control int
	Axis    int
}

// KnobSlots are the knobs' controls in order, and the names of the
// controls left without one, which keep their defaults.
func KnobSlots(cs []Control) ([]KnobSlot, []string) {
	var slots []KnobSlot
	var left []string
	for i, c := range cs {
		need := 1
		if c.Kind == ControlPoint {
			need = 2
		}
		if len(slots)+need > KnobCount {
			left = append(left, c.Name)
			continue
		}
		for a := range need {
			slots = append(slots, KnobSlot{Control: i, Axis: a})
		}
	}
	return slots, left
}

// Value is a control's uniform value: F for float, vec2 and vec4, I for
// int and B for bool.
type Value struct {
	F [4]float32
	I int
	B bool
}

// DefaultValue is the value c has before a knob turns it.
func (c Control) DefaultValue() Value {
	return c.KnobValue([2]float64{c.KnobDefault(0), c.KnobDefault(1)})
}

// KnobDefault is where c's knob for axis sits, 0 to 1, at its default.
func (c Control) KnobDefault(axis int) float64 {
	switch c.Kind {
	case ControlBool:
		return c.Default
	case ControlEvent:
		return 0
	case ControlChoice:
		for i, v := range c.Values {
			if float64(v) == c.Default && len(c.Values) > 1 {
				return float64(i) / float64(len(c.Values)-1)
			}
		}
		return 0
	case ControlColor:
		h, _, _ := hsvOf(c.Color)
		return h
	case ControlPoint:
		return unlerp(c.PointMin[axis], c.PointMax[axis], c.Point[axis])
	}
	return unlerp(c.Min, c.Max, c.Default)
}

// KnobValue is c's value with its knobs at k, each 0 to 1: a point's two,
// and the first for every other kind.
func (c Control) KnobValue(k [2]float64) Value {
	v := k[0]
	switch c.Kind {
	case ControlBool, ControlEvent:
		on := v >= 0.5
		f := c.Min
		if on {
			f = c.Max
		}
		return Value{B: on, F: [4]float32{float32(f)}}
	case ControlChoice:
		if len(c.Values) == 0 {
			return Value{}
		}
		i := int(math.Round(v * float64(len(c.Values)-1)))
		i = min(max(i, 0), len(c.Values)-1)
		f := float64(c.Values[i])
		if i < len(c.Levels) {
			f = c.Levels[i]
		}
		return Value{I: c.Values[i], F: [4]float32{float32(f)}}
	case ControlColor:
		_, s, val := hsvOf(c.Color)
		r, g, b := rgbOf(v, s, val)
		return Value{F: [4]float32{float32(r), float32(g), float32(b), float32(c.Color[3])}}
	case ControlPoint:
		return Value{F: [4]float32{
			float32(lerp(c.PointMin[0], c.PointMax[0], k[0])),
			float32(lerp(c.PointMin[1], c.PointMax[1], k[1])),
		}}
	}
	return Value{F: [4]float32{float32(lerp(c.Min, c.Max, v))}}
}

// KnobText is what c's knob for axis reads at k.
func (c Control) KnobText(axis int, k float64) string {
	v := c.KnobValue([2]float64{k, k})
	switch c.Kind {
	case ControlBool, ControlEvent:
		if v.B {
			return "on"
		}
		return "off"
	case ControlChoice:
		for i, x := range c.Values {
			if x == v.I && i < len(c.Choices) {
				return c.Choices[i]
			}
		}
		return strconv.Itoa(v.I)
	case ControlColor:
		return "hue " + strconv.Itoa(int(math.Round(k*360)))
	case ControlPoint:
		return strconv.FormatFloat(float64(v.F[axis]), 'g', 3, 32)
	}
	return strconv.FormatFloat(float64(v.F[0]), 'g', 3, 32)
}

// KnobLabel is the label c's knob for axis carries.
func (c Control) KnobLabel(axis int) string {
	if c.Kind == ControlPoint {
		return c.Label + " " + [...]string{"x", "y"}[axis]
	}
	return c.Label
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func unlerp(a, b, v float64) float64 {
	if b == a {
		return 0
	}
	return min(max((v-a)/(b-a), 0), 1)
}

// hsvOf is c's hue, saturation and value, each 0 to 1.
func hsvOf(c [4]float64) (h, s, v float64) {
	r, g, b := c[0], c[1], c[2]
	hi, lo := max(r, g, b), min(r, g, b)
	v = hi
	if hi <= 0 {
		return 0, 0, 0
	}
	s = (hi - lo) / hi
	d := hi - lo
	if d == 0 {
		return 0, s, v
	}
	switch hi {
	case r:
		h = (g - b) / d
	case g:
		h = 2 + (b-r)/d
	default:
		h = 4 + (r-g)/d
	}
	h /= 6
	if h < 0 {
		h++
	}
	return h, s, v
}

// rgbOf is the color of hue h, saturation s and value v.
func rgbOf(h, s, v float64) (r, g, b float64) {
	h = (h - math.Floor(h)) * 6
	i := math.Floor(h)
	f := h - i
	p, q, t := v*(1-s), v*(1-s*f), v*(1-s*(1-f))
	switch int(i) % 6 {
	case 0:
		return v, t, p
	case 1:
		return q, v, p
	case 2:
		return p, v, t
	case 3:
		return p, q, v
	case 4:
		return t, p, v
	}
	return v, p, q
}

// KnobAt is where c's knob for axis sits for the value v, the inverse of
// KnobValue. A color's knob is its hue, which one channel does not give,
// so for a color it is the knob's default.
func (c Control) KnobAt(axis int, v float64) float64 {
	switch c.Kind {
	case ControlBool, ControlEvent:
		if v > (c.Min+c.Max)/2 {
			return 1
		}
		return 0
	case ControlChoice:
		if len(c.Values) < 2 {
			return 0
		}
		best, gap := 0, math.Inf(1)
		for i, x := range c.Values {
			f := float64(x)
			if i < len(c.Levels) {
				f = c.Levels[i]
			}
			if d := math.Abs(f - v); d < gap {
				best, gap = i, d
			}
		}
		return float64(best) / float64(len(c.Values)-1)
	case ControlColor:
		return c.KnobDefault(0)
	case ControlPoint:
		return unlerp(c.PointMin[axis], c.PointMax[axis], v)
	}
	return unlerp(c.Min, c.Max, v)
}
