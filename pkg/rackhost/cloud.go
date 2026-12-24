package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The swarm and the density view as the page draws them (swarm_js.go,
// density_js.go): Display's POINTS S on a 3-D flow, TRAIL's count of
// particles carried through it at once, and POINTS D on a map, how often the
// orbit lands in each part of the plane. The engines are the page's own,
// dynamics.Swarm and dynamics.Density; what differs is the drawing, which
// here is points through rasterview, whose back-of-figure dimming is the
// depth cue.

// cloudState is the swarm and the density counts the scene keeps between
// frames, and the switches as the last frame saw them, so a switch-on starts
// each afresh as the page's does.
type cloudState struct {
	swarm   dynamics.Swarm
	swarmOn bool
	// holdTexts are the HOLD displays for the swarm's first particle.
	holdTexts [2]string
	dens      dynamics.Density
	densKey   string // the map, and what its constants stood at (constantsAt)
	densOn    bool
	orbits    dynamics.Orbits
	levels    []byte
	iterate   iterateRing
	// params is the rack's constants, which both are run at.
	params *dynamics.ParamSet
	// within is the box a cell's own model is held in.
	within attractor.GridPathBox
}

// cloudYieldSteps is how many evaluations go by between two chances for
// another rack, or this one's speaker, to have the constants.
const cloudYieldSteps = 1024

// flowYielding is f, giving way now and then.
func (c *cloudState) flowYielding(f dynamics.Deriv) dynamics.Deriv {
	n := 0
	return func(x, y, z float64) (float64, float64, float64) {
		n++
		if n%cloudYieldSteps == 0 {
			c.params.Yield()
		}
		return f(x, y, z)
	}
}

// heldYielding is flowYielding for the step of a held flow.
func (c *cloudState) heldYielding(step dynamics.HeldStep) dynamics.HeldStep {
	n := 0
	return func(r *dynamics.HoldRun, x, y, z, dt float64, steps int) (float64, float64, float64) {
		if n += steps; n >= trailYieldSteps {
			n = 0
			c.params.Yield()
		}
		return step(r, x, y, z, dt, steps)
	}
}

// swarmStepsPerFrame is the page's: four steps of the model's dt a frame at
// SPEED 1, so a ball spreads over the attractor in seconds.
const swarmStepsPerFrame = 4

// densityItersPerFrame is the page's: ten iterates a frame per TRAIL point.
const densityItersPerFrame = 10

// swarmFigure advances the swarm on key and returns it as points, or false
// for a model the swarm cannot carry. Called with s.mu held.
func (c *cloudState) swarmFigure(key string, on, paused bool, run int, speed, frameDt float64) (pts [][3]float64, ok bool) {
	if !on {
		c.swarmOn = false
		return nil, false
	}
	c.params.Use(func() { pts, ok = c.swarmRun(key, paused, run, speed, frameDt) })
	return pts, ok
}

// swarmRun is swarmFigure, on, with the rack's constants in force.
func (c *cloudState) swarmRun(key string, paused bool, run int, speed, frameDt float64) ([][3]float64, bool) {
	dt, f, ok := dynamics.FlowFor(key)
	if !ok || dt <= 0 {
		return nil, false
	}
	f = c.flowYielding(f)
	if !c.swarmOn {
		c.swarmOn = true
		c.swarm.Reseed()
	}
	ic := dynamics.InitCondFor(key)
	c.swarm.Ensure(key, max(run, 2), dt, f, [3]float64{float64(ic[0]), float64(ic[1]), float64(ic[2])})
	if !paused {
		sub, scale := speedSteps(speed)
		// The page takes its steps a frame at sixty frames a second; a frame
		// here stands for frameDt seconds, so its share of them.
		want := int(math.Round(swarmStepsPerFrame * float64(sub) * frameDt * 60))
		steps := max(min(want, trailBudget/len(c.swarm.P)), 1)
		if held, on := dynamics.FlowHeld(key); on {
			c.swarm.StepHeld(c.heldYielding(held), dt*scale, c.swarm.HeldSteps(steps))
		} else {
			c.swarm.Step(f, dt*scale, steps, dynamics.UsingEuler())
		}
	}
	p := c.swarm.P[0]
	c.holdTexts[0], c.holdTexts[1] = dynamics.HoldTexts(key, [4]float64{p[0], p[1], p[2]})
	return c.swarm.P, true
}

// mapFigure is a map's picture as it runs, and what frames it: the density
// view with POINTS D on, and its cloud of iterates otherwise. ok is false for
// a model that is not a map. still is the map's own figure.
func (c *cloudState) mapFigure(still attractor.Figure, key, consts string, on, paused bool, n int, g rasterview.Gradient) (fig attractor.Figure, fit [][3]float64, ok bool) {
	if fig, fit, ok = c.densityFigure(key, consts, on, paused, n, g); ok {
		return fig, fit, true
	}
	if still.Kind != attractor.FigurePoints {
		return fig, nil, false
	}
	fit = still.Points
	still.Points, ok = c.iterateFigure(key, consts, paused, n)
	return still, fit, ok
}

// iterateRing is a map's cloud as the page keeps it (mapgen_js.go): its last
// points iterates, each frame's new ones in place of the oldest.
type iterateRing struct {
	key    string // the map, and what its constants stood at (constantsAt)
	orbits dynamics.Orbits
	pts    [][3]float64
	at     int // the slot written next
	orbit  int // the orbit stepped next
}

// iteratesPerFrame is the most iterates a full cloud takes in a frame. The
// page gives them 6 ms.
const iteratesPerFrame = 20_000

// iterateFigure runs the map key on and returns its cloud, n points, or false
// for a model that is not a map. Called with s.mu held.
func (c *cloudState) iterateFigure(key, consts string, paused bool, n int) (pts [][3]float64, ok bool) {
	c.params.Use(func() { ok = c.iterateRun(key, consts, paused, min(max(n, 2), trailBudget)) })
	return c.iterate.pts, ok
}

// iterateRun is iterateFigure with the rack's constants in force.
func (c *cloudState) iterateRun(key, consts string, paused bool, n int) bool {
	m, ok := dynamics.MapFor(key)
	if !ok {
		return false
	}
	ring := &c.iterate
	at := key + "|" + consts
	fresh := ring.key != at || len(ring.pts) != n
	if fresh {
		*ring = iterateRing{key: at, pts: make([][3]float64, n)}
	} else if paused {
		return true
	}
	ring.orbits.Ensure(key, m)
	run := n
	if !fresh {
		run = min(n, iteratesPerFrame)
	}
	orbits := m.Count()
	for i := range run {
		if i%cloudYieldSteps == cloudYieldSteps-1 {
			c.params.Yield()
		}
		p := ring.orbits.At(ring.orbit)
		x, y, z := m.Step(p[0], p[1], p[2])
		if !dynamics.Bounded(x, y, z) || c.within.Strayed([3]float64{x, y, z}) {
			p = m.Start(ring.orbit, orbits)
			x, y, z = p[0], p[1], p[2]
		}
		ring.pts[ring.at] = [3]float64{x, y, z}
		ring.orbits.Set(ring.orbit, ring.pts[ring.at])
		ring.orbit = (ring.orbit + 1) % orbits
		ring.at = (ring.at + 1) % n
	}
	return true
}

// densityFigure counts this frame's iterates of the map key and returns the
// occupied cells as points colored by their level through g, with the box's
// corners to frame it by, or false for a model that is not a map. It starts
// again when the constants are not at what they were. Called with s.mu held.
func (c *cloudState) densityFigure(key, consts string, on, paused bool, run int, g rasterview.Gradient) (attractor.Figure, [][3]float64, bool) {
	if !on {
		c.densOn = false
		return attractor.Figure{}, nil, false
	}
	ok := false
	c.params.Use(func() { ok = c.densityRun(key, consts, paused, run) })
	if !ok {
		return attractor.Figure{}, nil, false
	}
	fig, fit := c.densityPoints(g)
	return fig, fit, true
}

// densityRun counts this frame's iterates, with the rack's constants in
// force, or reports false for a model that is not a map.
func (c *cloudState) densityRun(key, consts string, paused bool, run int) bool {
	m, ok := dynamics.MapFor(key)
	if !ok {
		return false
	}
	step := m.Step
	m.Step = dynamics.MapStep(c.flowYielding(dynamics.Deriv(step)))
	if at := key + "|" + consts; !c.densOn || c.densKey != at {
		c.densOn, c.densKey = true, at
		lo, hi := dynamics.DensityBox(m, 100000)
		c.dens.Reset(lo, hi)
		c.orbits.Invalidate()
	}
	if !paused {
		c.orbits.Ensure(key, m)
		orbits := m.Count()
		per := max(max(run, 2)*densityItersPerFrame/orbits, 1)
		for o := range orbits {
			p := c.orbits.At(o)
			for range per {
				x, y, z := m.Step(p[0], p[1], p[2])
				if !dynamics.Bounded(x, y, z) {
					p = m.Start(o, orbits)
					continue
				}
				p = [3]float64{x, y, z}
				c.dens.Add(x, y)
			}
			c.orbits.Set(o, p)
		}
	}
	return true
}

// densityPoints is what has been counted, colored through g, and the corners
// of its box.
func (c *cloudState) densityPoints(g rasterview.Gradient) (attractor.Figure, [][3]float64) {
	d := &c.dens
	if len(c.levels) != d.W*d.H {
		c.levels = make([]byte, d.W*d.H)
	}
	d.LevelBytes(c.levels)
	// A level's color: the gradient along its own length, as the page's
	// density image takes the trace's colors, dimmed by the level.
	g.Source = 3
	var lut [256][3]float32
	for lv := 1; lv < 256; lv++ {
		t := float32(lv) / 255
		col := g.ColorAt(0, 0, 0, [3]float32{}, [3]float32{1, 1, 1}, t)
		lut[lv] = [3]float32{col[0] * t, col[1] * t, col[2] * t}
	}
	cw := (d.Hi[0] - d.Lo[0]) / float64(d.W)
	ch := (d.Hi[1] - d.Lo[1]) / float64(d.H)
	fig := attractor.Figure{Kind: attractor.FigurePoints}
	for k, lv := range c.levels {
		if lv == 0 {
			continue
		}
		i, j := k%d.W, k/d.W
		fig.Points = append(fig.Points, [3]float64{d.Lo[0] + (float64(i)+0.5)*cw, d.Lo[1] + (float64(j)+0.5)*ch, 0})
		fig.Colors = append(fig.Colors, lut[lv])
	}
	fit := [][3]float64{{d.Lo[0], d.Lo[1], 0}, {d.Hi[0], d.Lo[1], 0}, {d.Lo[0], d.Hi[1], 0}, {d.Hi[0], d.Hi[1], 0}}
	return fig, fit
}
