// Package chairtiling places the copies of the Chair44, seven cubes with tiny
// pyramids on their faces that fill space and never periodically.
//
// Everything is from I. Tsiokos, A strongly aperiodic monotile in three
// dimensions, arXiv:2609.19214v1: the pyramids from Figure 3 and the placing of
// the pieces from Table 1.
package chairtiling

// Cell is a place on the grid of unit cubes, or a step along it.
type Cell = [3]int

// Frame is a turn of the cube: the axis each coordinate comes from, and its
// sign (Tsiokos, section 3.1).
type Frame struct{ Axis, Sign [3]int }

// frameStraight turns nothing.
var frameStraight = Frame{[3]int{0, 1, 2}, [3]int{1, 1, 1}}

// Turned is c turned by f.
func (f Frame) Turned(c Cell) (out Cell) {
	for i := range out {
		out[i] = f.Sign[i] * c[f.Axis[i]]
	}
	return out
}

// after is the turn g and then f.
func (f Frame) after(g Frame) (out Frame) {
	for i, a := range f.Axis {
		out.Axis[i], out.Sign[i] = g.Axis[a], f.Sign[i]*g.Sign[a]
	}
	return out
}

// Chair is one copy: a cube of side 2 to the Level+1 without one eighth, turned
// by Frame and then moved by At. At level 0 it is the solid itself, and above
// it is that many times a chair of eight.
type Chair struct {
	Frame Frame
	At    Cell
	Level int
}

// Children is how many chairs make one twice the size.
const Children = 8

// children are the eight chairs in one twice the size (Tsiokos, Table 1). The
// last is the central one, which touches all the others.
var children = [Children]Chair{
	{Frame: frameStraight},
	{Frame: Frame{[3]int{1, 0, 2}, [3]int{1, 1, -1}}, At: Cell{0, 0, 4}},
	{Frame: Frame{[3]int{0, 2, 1}, [3]int{1, -1, 1}}, At: Cell{0, 4, 0}},
	{Frame: Frame{[3]int{2, 0, 1}, [3]int{1, -1, -1}}, At: Cell{0, 4, 4}},
	{Frame: Frame{[3]int{2, 1, 0}, [3]int{-1, 1, 1}}, At: Cell{4, 0, 0}},
	{Frame: Frame{[3]int{1, 2, 0}, [3]int{-1, 1, -1}}, At: Cell{4, 0, 4}},
	{Frame: Frame{[3]int{0, 1, 2}, [3]int{-1, -1, 1}}, At: Cell{4, 4, 0}},
	{Frame: frameStraight, At: Cell{1, 1, 1}},
}

// Child is the i-th of the eight chairs that make up c, which is above level 0.
func (c Chair) Child(i int) Chair {
	step := c.Frame.Turned(children[i].At)
	out := Chair{Frame: c.Frame.after(children[i].Frame), At: c.At, Level: c.Level - 1}
	for k := range step {
		out.At[k] += step[k] << out.Level
	}
	return out
}

// Middle is twice the middle of the cube that c is cut from.
func (c Chair) Middle() Cell {
	m := c.Frame.Turned(Cell{1, 1, 1})
	for k := range m {
		m[k] = 2 * (c.At[k] + m[k]<<c.Level)
	}
	return m
}

// Holds reports whether the unit cube with its low corner at cell is in c.
func (c Chair) Holds(cell Cell) bool {
	// In the chair's own frame, doubled, from the middle of the cube.
	middle, size, notch := c.Middle(), 2<<c.Level, 0
	for i := range middle {
		d := 2*cell[i] + 1 - middle[i]
		if d <= -size || d >= size {
			return false
		}
		if d*c.Frame.Sign[i] > 0 {
			notch++
		}
	}
	return notch < 3
}

// Patch are the solids of a chair of that level, in the order of Table 1 at
// each level, and the chairs above each, from its own level up.
func Patch(level int) (solids []Chair) {
	top := Chair{Frame: frameStraight, Level: level}
	return patchInto(nil, top)
}

func patchInto(out []Chair, c Chair) []Chair {
	if c.Level == 0 {
		return append(out, c)
	}
	for i := range Children {
		out = patchInto(out, c.Child(i))
	}
	return out
}

// outerLevels is how many times the tiling round a patch is doubled.
const outerLevels = 8

// Tiling is the tiling round a patch, as far as a shift of ShiftMax goes.
type Tiling struct{ top Chair }

// ShiftMax is how far a Tiling can be shifted.
const ShiftMax = 16

// TilingAround is a tiling that Patch(level) is part of. Each chair is by turns
// the central one of the next and the one at its corner: were it always the
// central one, the part of space across from the missing cube would stay empty
// (Tsiokos, section 6).
func TilingAround(level int) Tiling {
	top := Chair{Frame: frameStraight, Level: level}
	for i := range outerLevels {
		for k := range top.At {
			if i%2 == 0 {
				top.At[k] -= 1 << top.Level
			}
		}
		top.Level++
	}
	return Tiling{top}
}

// SolidAt is the solid that has cell, if the tiling goes that far.
func (t Tiling) SolidAt(cell Cell) (Chair, bool) {
	c := t.top
	if !c.Holds(cell) {
		return Chair{}, false
	}
	for c.Level > 0 {
		for i := range Children {
			if next := c.Child(i); next.Holds(cell) {
				c = next
				break
			}
		}
	}
	return c, true
}

// Repeats reports whether solid lies on one just like it when the tiling is
// laid over itself, moved by shift.
func (t Tiling) Repeats(solid Chair, shift Cell) bool {
	// The cube at the corner across from the missing one is always there.
	low, far := solid.At, solid.Frame.Turned(Cell{1, 1, 1})
	for k := range low {
		if far[k] < 0 {
			low[k]--
		}
		low[k] -= shift[k]
		solid.At[k] -= shift[k]
	}
	other, ok := t.SolidAt(low)
	return ok && other == solid
}

// Pyramid is one of the 192 on the solid: the middle of its base in eighths of
// a cube, the way out of the solid, and its height, a dent's being negative.
// The true height is Height/10000 of a cube and the base 1/50 wide.
type Pyramid struct {
	Base   Cell
	Out    Cell
	Height int
}

// panel is one of the 24 faces: the way out, its low corner, and its pyramids'
// heights from the top row down (Tsiokos, Figure 3).
type panel struct {
	out, low Cell
	heights  [8]int
}

// panelSpots are where on a face the pyramids are, from its middle along the
// two other axes in their order, in eighths (Tsiokos, section 2.3).
var panelSpots = [8][2]int{{-1, 2}, {1, 2}, {-2, 1}, {2, 1}, {-2, -1}, {2, -1}, {-1, -2}, {1, -2}}

// panels are in the order of the paper's numbers.
var panels = [24]panel{
	{Cell{-1}, Cell{0, 0, 0}, [8]int{2, 4, 6, 8, 5, 7, 1, 3}},
	{Cell{-1}, Cell{0, 0, 1}, [8]int{-1, -3, -5, -7, -6, -8, -2, -4}},
	{Cell{-1}, Cell{0, 1, 0}, [8]int{8, 7, 4, 3, 2, 1, 6, 5}},
	{Cell{-1}, Cell{0, 1, 1}, [8]int{10, 12, -11, -12, -9, -10, 9, 11}},
	{Cell{1}, Cell{1, 1, 1}, [8]int{-2, -4, -6, -8, -5, -7, -1, -3}},
	{Cell{1}, Cell{2, 0, 0}, [8]int{-11, -9, 10, 9, 12, 11, -12, -10}},
	{Cell{1}, Cell{2, 0, 1}, [8]int{-5, -6, -1, -2, -3, -4, -7, -8}},
	{Cell{1}, Cell{2, 1, 0}, [8]int{4, 2, 8, 6, 7, 5, 3, 1}},
	{Cell{0, -1}, Cell{0, 0, 0}, [8]int{-2, -4, -6, -8, -5, -7, -1, -3}},
	{Cell{0, -1}, Cell{0, 0, 1}, [8]int{1, 3, 5, 7, 6, 8, 2, 4}},
	{Cell{0, 1}, Cell{0, 2, 0}, [8]int{11, 9, -10, -9, -12, -11, 12, 10}},
	{Cell{0, 1}, Cell{0, 2, 1}, [8]int{5, 6, 1, 2, 3, 4, 7, 8}},
	{Cell{0, -1}, Cell{1, 0, 0}, [8]int{-8, -7, -4, -3, -2, -1, -6, -5}},
	{Cell{0, -1}, Cell{1, 0, 1}, [8]int{-10, -12, 11, 12, 9, 10, -9, -11}},
	{Cell{0, 1}, Cell{1, 1, 1}, [8]int{2, 4, 6, 8, 5, 7, 1, 3}},
	{Cell{0, 1}, Cell{1, 2, 0}, [8]int{-4, -2, -8, -6, -7, -5, -3, -1}},
	{Cell{0, 0, -1}, Cell{0, 0, 0}, [8]int{11, 9, -10, -9, -12, -11, 12, 10}},
	{Cell{0, 0, 1}, Cell{0, 0, 2}, [8]int{-11, -9, 10, 9, 12, 11, -12, -10}},
	{Cell{0, 0, -1}, Cell{0, 1, 0}, [8]int{-1, -3, -5, -7, -6, -8, -2, -4}},
	{Cell{0, 0, 1}, Cell{0, 1, 2}, [8]int{-5, -6, -1, -2, -3, -4, -7, -8}},
	{Cell{0, 0, -1}, Cell{1, 0, 0}, [8]int{8, 7, 4, 3, 2, 1, 6, 5}},
	{Cell{0, 0, 1}, Cell{1, 0, 2}, [8]int{4, 2, 8, 6, 7, 5, 3, 1}},
	{Cell{0, 0, -1}, Cell{1, 1, 0}, [8]int{10, 12, -11, -12, -9, -10, 9, 11}},
	{Cell{0, 0, 1}, Cell{1, 1, 1}, [8]int{-11, -9, 10, 9, 12, 11, -12, -10}},
}

// pyramidsPerFace is how many pyramids each of the 24 faces has.
const pyramidsPerFace = len(panelSpots)

// Pyramids are the pyramids of a solid, a face's eight after another's.
func (c Chair) Pyramids() []Pyramid {
	out := make([]Pyramid, 0, len(panels)*pyramidsPerFace)
	for _, p := range panels {
		for i, h := range p.heights {
			var at Cell
			spot := 0
			for k := range at {
				at[k] = 8 * p.low[k]
				if p.out[k] == 0 {
					at[k] += 4 + panelSpots[i][spot]
					spot++
				}
			}
			at = c.Frame.Turned(at)
			for k := range at {
				at[k] += 8 * c.At[k]
			}
			out = append(out, Pyramid{at, c.Frame.Turned(p.out), h})
		}
	}
	return out
}

// Fits reports whether two solids that do not overlap may stand so: every
// pyramid on a face they share meets a dent as deep as it is high.
func Fits(a, b Chair) (touch, fit bool) {
	type spot struct{ base, out Cell }
	there := map[spot]int{}
	for _, p := range a.Pyramids() {
		there[spot{p.Base, p.Out}] = p.Height
	}
	fit = true
	for _, p := range b.Pyramids() {
		if h, met := there[spot{p.Base, Cell{-p.Out[0], -p.Out[1], -p.Out[2]}}]; met {
			touch = true
			fit = fit && h == -p.Height
		}
	}
	return touch, fit
}
