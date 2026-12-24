package doublecover

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

// Extent is half the side of the picture.
const Extent = 3.0

// Cover is a network with its loops, at a panel's knobs.
type Cover struct {
	Listener *harmony.Listener
	Network  int // which of Networks, from 0
	Loop     int // the one shown and heard, from 1, or 0 for all
	Gap      float64
	Solid    bool // each loop on a floor of its own

	made  coverMade
	net   *Network
	lanes [][]lane // for each loop and corner, the line on from there
	cycle beampath.Cycle
	heard float64
}

type coverMade struct {
	network, loop int
	gap           float64
	made          bool
}

// lane is a loop's way along one line, beside the line's middle.
type lane struct{ from, to Place }

// NewCover is a Cover that has heard nothing.
func NewCover() *Cover {
	return &Cover{Listener: harmony.NewListener(), Network: 5, Gap: 0.5}
}

// Hear takes the next samples of the signal, rate a second.
func (c *Cover) Hear(x []float32, rate int) { c.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (c *Cover) Press(held, struck []int) { c.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (c *Cover) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (c *Cover) Advance(dt float64) {
	c.lay()
	if dt <= 0 {
		return
	}
	c.Listener.Advance(min(dt, 0.25))
	c.heard = 0
	for _, l := range c.Listener.Level {
		c.heard = max(c.heard, l)
	}
}

const (
	// frameSide is how far the outer corners are from the middle.
	frameSide = Extent * 0.9
	// gapMost is how far from a line's middle a loop runs at Gap 1.
	gapMost = Extent * 0.05
)

// lay lays the loops beside the lines, if a knob has moved.
func (c *Cover) lay() {
	now := coverMade{min(max(c.Network, 0), len(Networks)-1), 0, min(max(c.Gap, 0), 1), true}
	now.loop = min(max(c.Loop, 0), len(Networks[now.network].Loops))
	if now == c.made {
		return
	}
	c.made, c.net = now, &Networks[now.network]
	c.lanes = c.net.lanesAt(now.gap * gapMost)
	walk := c.net.Circuit()
	if now.loop > 0 {
		walk = c.net.Loops[now.loop-1]
	}
	c.cycle = c.net.cycleOf(walk)
}

// at is where a corner is on the plane, in the picture's size.
func (n *Network) at(corner int) Place {
	p := n.Corners[corner]
	return Place{frameSide * p[0], frameSide * p[1]}
}

// lanesAt has the two loops of each line run on its two sides, gap from its
// middle. Each has the side it turns to at the line's ends, as far as the two
// agree, so that they keep out of each other's way.
func (n *Network) lanesAt(gap float64) [][]lane {
	type runner struct {
		loop, i int
		left    float64 // how much it turns to the left of the line, seen from its lesser corner
	}
	on := map[[2]int][]runner{}
	turn := func(a, b, c Place) float64 {
		ux, uy, vx, vy := b[0]-a[0], b[1]-a[1], c[0]-b[0], c[1]-b[1]
		return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
	}
	out := make([][]lane, len(n.Loops))
	for l, loop := range n.Loops {
		out[l] = make([]lane, len(loop))
		count := len(loop)
		for i := range loop {
			before, a, b, after := n.at(loop[(i+count-1)%count]), n.at(loop[i]), n.at(loop[(i+1)%count]), n.at(loop[(i+2)%count])
			left := turn(before, a, b) + turn(a, b, after)
			if loop[i] > loop[(i+1)%count] {
				left = -left
			}
			line := lineOf(loop, i)
			on[line] = append(on[line], runner{l, i, left})
		}
	}
	for line, two := range on {
		a, b := n.at(line[0]), n.at(line[1])
		long := math.Hypot(b[0]-a[0], b[1]-a[1])
		aside := Place{-(b[1] - a[1]) / long * gap, (b[0] - a[0]) / long * gap}
		for k, r := range two {
			side := 1.0
			if other := two[1-k]; r.left < other.left || r.left == other.left && k == 1 {
				side = -1
			}
			way := lane{Place{a[0] + side*aside[0], a[1] + side*aside[1]}, Place{b[0] + side*aside[0], b[1] + side*aside[1]}}
			if n.Loops[r.loop][r.i] != line[0] {
				way.from, way.to = way.to, way.from
			}
			out[r.loop][r.i] = way
		}
	}
	return out
}

func between(a, b Place, part float64) Place {
	return Place{a[0] + part*(b[0]-a[0]), a[1] + part*(b[1]-a[1])}
}

// The turns at the corners: how far from one a loop begins to turn, as a part
// of the line and at most, and how many pieces a turn is drawn in.
const (
	turnPart   = 0.22
	turnMost   = Extent * 0.13
	turnPieces = 8
)

// roundOf is loop l with its turns, the last place the first again.
func (c *Cover) roundOf(l int) (out []Place) {
	lanes := c.lanes[l]
	cut := func(w lane) float64 {
		return min(turnPart, turnMost/math.Hypot(w.to[0]-w.from[0], w.to[1]-w.from[1]))
	}
	for i, w := range lanes {
		next := lanes[(i+1)%len(lanes)]
		out = append(out, between(w.from, w.to, cut(w)))
		a, b := between(w.to, w.from, cut(w)), between(next.from, next.to, cut(next))
		corner := between(w.to, next.from, 0.5)
		for k := range turnPieces + 1 {
			part := float64(k) / turnPieces
			out = append(out, between(between(a, corner, part), between(corner, b, part), part))
		}
	}
	return append(out, out[0])
}

// place is where a place on the plane is in the picture, on a loop's floor.
func (c *Cover) place(p Place, floor int) beampath.Point {
	if !c.Solid {
		return beampath.Point{p[0], p[1], 0}
	}
	return beampath.Point{0.85 * p[0], c.height(floor), -0.85 * p[1]}
}

func (c *Cover) height(floor int) float64 {
	return Extent * 0.8 * (2*float64(floor)/float64(len(c.net.Loops)-1) - 1)
}

// The colors and the lights.
const (
	cornerHue   = 0.97
	cornerLight = 1.7
	restLight   = 1.1
	asideLight  = 0.3 // of the loops that are not the one shown
	underNote   = 0.3
	noteLight   = 1.0
)

// Beam puts the loops now in path.
func (c *Cover) Beam(path *beampath.Path) {
	c.lay()
	path.Reset()
	loops := len(c.net.Loops)
	lit := make([]float64, loops)
	for class, l := range c.Listener.Level {
		lit[class%loops] = max(lit[class%loops], l)
	}
	for l := range loops {
		light := restLight
		if c.made.loop > 0 && l != c.made.loop-1 {
			light = asideLight
		}
		light += (underNote-light)*c.heard + noteLight*lit[l]
		hue := 0.03 + 0.85*float64(l)/float64(loops)
		for i, p := range c.roundOf(l) {
			if i == 0 {
				path.Begin(c.place(p, l), hue, light)
				continue
			}
			path.To(c.place(p, l), hue, light)
		}
	}
	for i := range c.net.Corners {
		at := c.net.at(i)
		if c.Solid { // a thread through the floors
			path.Line(c.place(at, 0), c.place(at, loops-1), cornerHue, 0.35)
			continue
		}
		path.Rest(c.place(at, 0), Extent*0.014, cornerHue, cornerLight)
	}
}

// LoopCount is how many loops there are.
func (c *Cover) LoopCount() int {
	c.lay()
	return len(c.net.Loops)
}

const (
	// cycleHz is how often a second the sound goes round at SPD 0.
	cycleHz = 440
	// cyclePlaces is how many places a round is taken at.
	cyclePlaces = 1536
)

// cycleOf is a walk from corner to corner as a sound, at an even pace.
func (n *Network) cycleOf(walk []int) beampath.Cycle {
	far := func(i int) (a, b Place, long float64) {
		a, b = n.at(walk[i]), n.at(walk[(i+1)%len(walk)])
		return a, b, math.Hypot(b[0]-a[0], b[1]-a[1])
	}
	whole := 0.0
	for i := range walk {
		_, _, long := far(i)
		whole += long
	}
	out := beampath.Cycle{Hz: cycleHz}
	step, left := whole/cyclePlaces, 0.0
	for i := range walk {
		a, b, long := far(i)
		for ; left < long && len(out.Places) < cyclePlaces; left += step {
			p := between(a, b, left/long)
			out.Places = append(out.Places, beampath.Point{p[0], p[1]})
		}
		left -= long
	}
	return out.Fitted()
}

// Cycle is the loop shown as a sound, or all of them in one circuit, across on
// X and up on Y.
func (c *Cover) Cycle() beampath.Cycle {
	c.lay()
	return c.cycle
}
