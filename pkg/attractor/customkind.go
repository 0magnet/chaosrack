package attractor

// What Custom's lines are when KIND is turned by hand. Each kind has a text it
// starts with, and keeps the one it had while the rack is open. A link goes past
// this (KindSet): it brings its own text.

// customText is what is typed for one kind, with all that goes with it.
type customText struct {
	lines      [4]string
	fourth     bool // the fourth line is read
	constants  map[string]float32
	dt, extent float32
	ranges     ShapeRange
}

// customStart is the text that kind k starts with.
func customStart(k CustomKind) customText {
	t := customText{dt: 0.005, extent: 1.5, ranges: shapeRangeDefault()}
	switch k {
	case CustomMap: // Clifford Pickover's
		t.lines = [4]string{"sin(a*y) + c*cos(a*x)", "sin(b*x) + d*cos(b*y)", "0", "0"}
		t.constants = map[string]float32{"a": -1.4, "b": 1.6, "c": 1, "d": 0.7}
	case CustomSurface: // Édouard Goursat's, a cube with a hole in each side
		t.lines = [4]string{"x^4 + y^4 + z^4 - a*(x^2 + y^2 + z^2) + b", "0", "0", "0"}
		t.constants = map[string]float32{"a": 1, "b": 0.4}
	case CustomShape: // a ring that goes up and down
		t.lines = [4]string{"(R + r*cos(v))*cos(u)", "(R + r*cos(v))*sin(u)", "r*sin(v) + h*cos(3*u)", "0"}
		t.constants = map[string]float32{"R": 1, "r": 0.35, "h": 0.25}
	default: // Lorenz's
		t.lines = [4]string{"sigma*(y - x)", "x*(rho - z) - y", "x*y - beta*z", "-w"}
		t.constants = map[string]float32{"sigma": 10, "rho": 28, "beta": 2.6667}
	}
	return t
}

// textNow is what is typed.
func (c *CustomSystem) textNow() customText {
	t := customText{lines: c.eq, fourth: c.useW, constants: map[string]float32{}, dt: c.dt, extent: c.extent, ranges: c.ranges}
	for name, v := range c.paramVal {
		t.constants[name] = *v
	}
	return t
}

// textSet types t.
func (c *CustomSystem) textSet(t customText) {
	c.eq, c.useW, c.dt, c.extent, c.ranges = t.lines, t.fourth, t.dt, t.extent, t.ranges
	c.paramVal = map[string]*float32{}
	for name, v := range t.constants {
		c.paramVal[name] = &v
	}
}

// KindTurn is KIND turned to k by hand, and reports whether another text is there
// now. A kind has the text again that it had last. One not used before starts with
// its own, unless what is there was typed: that stays, to be read as k. Compile
// reads it.
func (c *CustomSystem) KindTurn(k CustomKind) (other bool) {
	was := c.Kind()
	if k == was {
		return false
	}
	now := c.textNow()
	// A text brought along from another kind is not this one's until it is changed.
	if c.brought == nil || *c.brought != now.lines {
		c.texts[was] = &now
	}
	c.KindSet(k)
	c.brought = nil
	switch kept := c.texts[k]; {
	case kept != nil:
		c.textSet(*kept)
	case now.lines == customStart(was).lines:
		c.textSet(customStart(k))
	default:
		c.brought = &now.lines
		return false
	}
	return true
}

// KindsForget has no kind keep a text, as a link does that brings one.
func (c *CustomSystem) KindsForget() {
	c.texts, c.brought = [customKinds]*customText{}, nil
}
