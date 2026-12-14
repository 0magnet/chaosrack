package shader

// Pointer is the mouse as a shader reads it. The front end feeds it only
// while the shader is the model: behind another model a drag turns that
// model, as it always has (docs/shaders.md).
type Pointer struct {
	x, y, clickX, clickY float64
	w, h                 float64
	down, clicked        bool
}

// Press is a press at x, y, in pixels of a w by h frame from its bottom
// left corner.
func (p *Pointer) Press(x, y, w, h float64) {
	p.x, p.y, p.clickX, p.clickY, p.w, p.h = x, y, x, y, w, h
	p.down, p.clicked = true, true
}

// Move is the pointer at x, y while it is pressed.
func (p *Pointer) Move(x, y, w, h float64) {
	if p.down {
		p.x, p.y, p.w, p.h = x, y, w, h
	}
}

// Release lets the press go.
func (p *Pointer) Release() { p.down = false }

// Pressed reports whether the pointer is down.
func (p *Pointer) Pressed() bool { return p.down }

// Mouse is Shadertoy's iMouse for the next frame: xy where the pointer
// was last while pressed, zw where it was pressed, z negative once it is
// let go and w only positive on the frame of the press
// (https://www.shadertoy.com/howto, iMouse).
func (p *Pointer) Mouse() [4]float64 {
	m := [4]float64{p.x, p.y, p.clickX, p.clickY}
	if !p.down {
		m[2] = -m[2]
	}
	if !p.clicked {
		m[3] = -m[3]
	}
	p.clicked = false
	return m
}

// PointKnobs are the knobs, 0 to 7, of the first point control in cs, and
// where the pointer puts them: its place across the frame, so a point's
// range spans the frame. ok is false with no point on a knob or no press.
func (p *Pointer) PointKnobs(cs []Control) (knobX, knobY int, x, y float64, ok bool) {
	if !p.down || p.w <= 0 || p.h <= 0 {
		return 0, 0, 0, 0, false
	}
	slots, _ := KnobSlots(cs)
	for i := 0; i+1 < len(slots); i++ {
		if cs[slots[i].Control].Kind == ControlPoint && slots[i].Axis == 0 {
			fx := min(max(p.x/p.w, 0), 1)
			fy := min(max(p.y/p.h, 0), 1)
			return i, i + 1, fx, fy, true
		}
	}
	return 0, 0, 0, 0, false
}
