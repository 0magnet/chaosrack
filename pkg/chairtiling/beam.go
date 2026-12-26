package chairtiling

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

// The chairs as one beam draws them, on an XY scope: it runs along the edges of
// one solid after another and is blanked on the way to an edge it has not drawn.

const (
	// LevelsMax is how many times the chairs are doubled at most: 512 solids.
	LevelsMax = 3
	// Extent is half the side of the picture.
	Extent = 3.0
)

// Blocks are the chairs in a chair of Levels, at a panel's knobs.
type Blocks struct {
	Listener *harmony.Listener
	Levels   int
	Lit      int     // the level whose outlines are bright, and which Spread pulls apart
	Spread   float64 // 0 to 1
	Shift    int     // the tiling laid over itself, moved so many cubes along x
	Marks    bool    // the pyramids, on one solid or eight

	beampath.Fitting[float64]

	made    blocksMade
	solids  []Chair
	repeats []bool // whether each lies on its like in the shifted tiling
	lights  []float64
	heard   float64
}

type blocksMade struct{ levels, shift int }

// NewBlocks are Blocks that have heard nothing.
func NewBlocks() *Blocks {
	return &Blocks{Listener: harmony.NewListener(), Levels: 2, Lit: 1, Spread: 0.3, made: blocksMade{levels: -1}}
}

// Hear takes the next samples of the signal, rate a second.
func (b *Blocks) Hear(x []float32, rate int) { b.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (b *Blocks) Press(held, struck []int) { b.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (b *Blocks) Reach() float64 { return Extent }

func (b *Blocks) size() (levels, lit int) {
	levels = min(max(b.Levels, 0), LevelsMax)
	return levels, min(max(b.Lit, 0), levels)
}

// Advance moves the notes' light on dt seconds.
func (b *Blocks) Advance(dt float64) {
	levels, _ := b.size()
	if now := (blocksMade{levels, min(max(b.Shift, 0), ShiftMax)}); now != b.made {
		b.made = now
		b.solids = Patch(levels)
		b.repeats = make([]bool, len(b.solids))
		b.lights = make([]float64, len(b.solids))
		if now.shift > 0 {
			around := TilingAround(levels)
			for i, s := range b.solids {
				b.repeats[i] = around.Repeats(s, Cell{now.shift})
			}
		}
	}
	if dt <= 0 {
		return
	}
	dt = min(dt, 0.25)
	b.Listener.Advance(dt)
	b.heard = 0
	for i := range b.lights {
		b.lights[i] *= math.Exp(-dt / 0.12)
	}
	for k, level := range b.Listener.Keys {
		if level > 0 {
			i := k % len(b.lights)
			b.lights[i] = max(b.lights[i], level)
		}
	}
	for _, l := range b.lights {
		b.heard = max(b.heard, l)
	}
}

// Counts are how many solids there are, and how many of them lie on their like
// in the shifted tiling.
func (b *Blocks) Counts() (solids, repeating int) {
	b.Advance(0)
	for _, r := range b.repeats {
		if r {
			repeating++
		}
	}
	return len(b.solids), repeating
}

// Shifted reports whether the tiling is laid over itself.
func (b *Blocks) Shifted() bool { return b.Shift > 0 }

// chairCorners are a chair's corners in its own frame, and chairEdges the pairs
// of them it has an edge between, the twelve of the cube and the nine of the
// missing eighth.
var (
	chairCorners = [14]Cell{
		{0, 0, 0}, {2, 0, 0}, {0, 2, 0}, {0, 0, 2}, {2, 2, 0}, {2, 0, 2}, {0, 2, 2},
		{2, 2, 1}, {2, 1, 2}, {1, 2, 2}, {2, 1, 1}, {1, 2, 1}, {1, 1, 2}, {1, 1, 1},
	}
	chairEdges = [21][2]int{
		{0, 1}, {0, 2}, {0, 3}, {1, 4}, {1, 5}, {2, 4}, {2, 6}, {3, 5}, {3, 6}, {4, 7}, {5, 8}, {6, 9},
		{7, 10}, {7, 11}, {8, 10}, {8, 12}, {9, 11}, {9, 12}, {10, 13}, {11, 13}, {12, 13},
	}
)

// chairStrokes are the edges in the order the beam draws them, each the way it
// goes: on from where it is while there is an edge left there.
var chairStrokes = func() (out [][2]int) {
	drawn, at := [len(chairEdges)]bool{}, 0
	for len(out) < len(chairEdges) {
		next := -1
		for i, e := range chairEdges {
			if !drawn[i] && (e[0] == at || e[1] == at) {
				next = i
				break
			}
			if !drawn[i] && next < 0 {
				next = i
			}
		}
		e := chairEdges[next]
		if e[1] == at {
			e[0], e[1] = e[1], e[0]
		}
		drawn[next], at = true, e[1]
		out = append(out, e)
	}
	return out
}()

// chairHair is how much smaller than its place each solid is drawn, so that the
// edges of two that touch are two lines.
const chairHair = 0.035

// blocksFit puts the tiling in the picture.
type blocksFit struct{ scale, middle float64 }

// place is where in the picture a point is, given in cubes and moved by off.
func (f blocksFit) place(p [3]float64, off beampath.Point) (out beampath.Point) {
	for k := range out {
		out[k] = f.scale * (p[k] + off[k] - f.middle)
	}
	return out
}

// outline draws c's edges, a little inside its place.
func (f blocksFit) outline(path *beampath.Path, c Chair, off beampath.Point, hair, hue, light float64) {
	side, middle := float64(int(1)<<c.Level), c.Middle()
	at := func(corner int) beampath.Point {
		// From the middle of the solid's bulk, for the notch to shrink as well.
		p := chairCorners[corner]
		var own, turned [3]float64
		for k := range own {
			own[k] = float64(p[k]) - 1
			// Toward the inside: away from the face that this corner is on.
			if p[k] == 0 {
				own[k] += hair / side
			} else {
				own[k] -= hair / side
			}
		}
		for k, a := range c.Frame.Axis {
			turned[k] = float64(middle[k])/2 + side*float64(c.Frame.Sign[k])*own[a]
		}
		return f.place(turned, off)
	}
	for _, e := range chairStrokes {
		path.Begin(at(e[0]), hue, light)
		path.To(at(e[1]), hue, light)
	}
}

// pyramidWide and pyramidHigh are how much larger than they are the pyramids
// are drawn, as in Tsiokos's Figure 4.
const (
	pyramidWide = 5.0
	pyramidHigh = 80.0
)

// marks draws c's pyramids, the dents inward.
func (f blocksFit) marks(path *beampath.Path, c Chair, off beampath.Point, light float64) {
	for _, p := range c.Pyramids() {
		var base, tip [3]float64
		var sides []int
		for k := range base {
			base[k] = float64(p.Base[k])/8 - chairHair*float64(p.Out[k])
			tip[k] = base[k] + float64(p.Out[k]*p.Height)*pyramidHigh/10000
			if p.Out[k] == 0 {
				sides = append(sides, k)
			}
		}
		corner := func(i int) beampath.Point {
			at := base
			at[sides[0]] += pyramidWide / 100 * float64(1-2*(i>>1&1))
			at[sides[1]] += pyramidWide / 100 * float64(1-2*((i+1)>>1&1))
			return f.place(at, off)
		}
		hue := markHues[0]
		if p.Height < 0 {
			hue = markHues[1]
		}
		path.Begin(corner(0), hue, light)
		for i := 1; i <= 4; i++ {
			path.To(corner(i%4), hue, light)
		}
		top := f.place(tip, off)
		path.To(top, hue, light*1.3)
		path.To(corner(2), hue, light)
		path.Begin(corner(1), hue, light)
		path.To(top, hue, light*1.3)
		path.To(corner(3), hue, light)
	}
}

// markHues are a bump's and a dent's.
var markHues = [2]float64{0.95, 0.4}

// hueOf is the color of the way c's missing eighth looks, one of eight.
func hueOf(c Chair) float64 {
	way := 0
	for k, s := range c.Frame.Sign {
		if s > 0 {
			way |= 1 << k
		}
	}
	return 0.04 + 0.92*float64(way)/7
}

// Beam puts the chairs now in path.
func (b *Blocks) Beam(path *beampath.Path) {
	b.Advance(0)
	path.Reset()
	levels, lit := b.size()
	spread := min(max(b.Spread, 0), 1)
	side := float64(int(1) << levels)
	fit := blocksFit{middle: side}
	// The pieces pulled apart are as far out as their middles are, more.
	reach := side
	if lit < levels {
		reach += spread * (side - float64(int(1)<<lit))
	}
	fit.scale = Extent * 0.62 / side / b.Held(nil, func() float64 { return reach / side })
	index := 0
	var draw func(c Chair, off beampath.Point)
	draw = func(c Chair, off beampath.Point) {
		if c.Level == lit {
			m := c.Middle()
			for k := range off {
				off[k] = spread * (float64(m[k])/2 - side)
			}
		}
		if c.Level == 0 {
			b.solid(path, fit, c, off, index, levels, lit)
			index++
			return
		}
		from := index
		for i := range Children {
			draw(c.Child(i), off)
		}
		if c.Level != lit {
			return
		}
		held := 0.0
		for _, l := range b.lights[from:index] {
			held = max(held, l)
		}
		fit.outline(path, c, off, -chairHair, hueOf(c), 1.25*(1-0.6*b.heard)+1.1*held)
	}
	draw(Chair{Frame: frameStraight, Level: levels}, beampath.Point{})
}

// solid draws the index-th solid.
func (b *Blocks) solid(path *beampath.Path, fit blocksFit, c Chair, off beampath.Point, index, levels, lit int) {
	light := 1.15
	if lit > 0 {
		light = 0.42
	}
	hue := hueOf(c)
	if b.made.shift > 0 {
		light = 0.3
		if b.repeats[index] {
			light = 1.5
		}
	}
	light = light*(1-0.55*b.heard) + 1.9*b.lights[index]
	fit.outline(path, c, off, chairHair, hue, light)
	if b.Marks && levels <= 1 {
		fit.marks(path, c, off, 0.8*(1-0.55*b.heard)+b.lights[index])
	}
}
