//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// gridPath is the path one cell of the Grid runs at constants of its own: a
// flow's trail or a map's cloud, and where its figure is put (gridpaths.go).
type gridPath struct {
	mode string
	rest GridPathRest
	box  GridPathBox
	// frame is what box was when the sheet was framed.
	frame GridPathFraming

	// A flow's run and the trail behind it.
	state   [4]float64
	hold    dynamics.HoldRun
	pace    TrailPace
	catch   TrailCatch
	pointMS float64 // what a point of the trail costs to run

	// A map's orbits, and the one stepped next.
	orbits dynamics.Orbits
	seeds  int
	orbit  int

	// ring is the trail, or the iterates kept, and started whether it has any.
	ring    gridRing
	started bool
	// way is set while the ring holds the way to the point a flow rests on.
	way bool
	// alone is set for a cell's own model, which its box holds.
	alone bool
}

const (
	// gridPathBudgetMS is what a frame spends on running the cells' own paths
	// on. With many cells each trail then runs on slower, and is drawn whole.
	gridPathBudgetMS = 2
	// gridPathPointsMost is how many points the cells keep between them: a
	// longer TRAIL is cut to its share of them.
	gridPathPointsMost = 2_000_000
)

// gridPaths are the cells' own paths.
type gridPaths struct {
	cells [GridMax + 1 + VideoChannels]gridPath // the last are of the models inside (inside_js.go, videochannels_js.go)
	// now is the path being drawn, nil for the shared one, and count how many
	// of them this frame has.
	now   *gridPath
	count int

	shared     GridPathBox
	sharedRest GridPathRest
	sharedMode string

	// framed counts the times the view was framed anew, for the cells to be.
	framed int

	at      []float32 // scratch: the constants
	jsBytes js.Value  // scratch: what is sent to the GPU, jsRoom floats of it
	jsRoom  int
}

var paths gridPaths

// invalidate starts every cell's path again.
func (g *gridPaths) invalidate() {
	for i := range g.cells {
		g.cells[i].restart()
	}
}

// forget has cell i's path, or with i below 0 every cell's, be made anew: where it
// is put in its cell too.
func (g *gridPaths) forget(i int) {
	g.sharedRest.Reset() // the cells are placed by the shared path's box
	for k := range g.cells {
		if i < 0 || i == k {
			g.cells[k].mode = ""
		}
	}
}

// restart has a path begin again where its model starts.
func (c *gridPath) restart() {
	c.started, c.way, c.catch, c.hold = false, false, TrailCatch{}, dynamics.HoldRun{}
	if len(c.box.Way) > 0 {
		c.rest.Reset() // the box again, with the way to put in the ring
	}
	c.orbits.Invalidate()
}

// frame begins a frame of mode that count cells draw paths of their own in.
// Called with the shared constants in force. apart are those of other models.
func (g *gridPaths) frame(mode string, count, apart int) {
	g.count = count + apart
	if framing.owed {
		g.framed++
	}
	if count == 0 {
		return
	}
	if g.sharedMode != mode {
		g.sharedMode = mode
		g.sharedRest.Reset()
	}
	g.at = GridConstants(mode, g.at)
	if _, due := g.sharedRest.Due(g.at); due {
		g.shared = GridPathBoxOf(mode)
	}
}

// begin has cell i's own path drawn until the function it returns is called.
// Called with the cell's constants in force, and before the modulation moves
// them: a figure is framed as its knobs have it. alone is a path of the cell's
// own model, which is no larger or smaller than the others' for a reason.
func (g *gridPaths) begin(mode string, i int, alone bool) (end func()) {
	c := &g.cells[i]
	if c.mode != mode {
		c.restart()
		c.rest.Reset()
		c.mode, c.frame = mode, GridPathFraming{}
	}
	g.at = GridConstants(mode, g.at)
	changed, due := c.rest.Due(g.at)
	if changed && !paramGlide && grid.driftRate == 0 && dynamics.IsMap(mode) {
		c.orbits.Invalidate() // an orbit is of the constants that made it
	}
	if due {
		c.box = GridPathBoxOf(mode)
		if c.way = len(c.box.Way) > 0; c.way {
			c.ring.reset(max(len(c.box.Way), 2))
			for _, p := range c.box.Way {
				c.ring.put([3]float32{float32(p[0]), float32(p[1]), float32(p[2])})
			}
			c.started = false
		}
	}
	sheet, shared := grid.sheetAs(run.selectedMode)+strconv.Itoa(g.framed), &g.shared
	if c.alone = alone; alone {
		shared = nil
	}
	c.frame.Follow(sheet, c.box, shared)
	g.now = c

	was := gpu
	seq := scan.seq
	return func() {
		g.now = nil
		gpu.traceArray = was.traceArray
		gpu.verts, gpu.lights, gpu.lightsNext, gpu.stride = was.verts, was.lights, was.lightsNext, was.stride
		gpu.lastTrace, gpu.lastDrawn, gpu.uploadSeq, gpu.staticDirty = was.lastTrace, was.lastDrawn, was.uploadSeq, was.staticDirty
		scan.seq = seq
		gpu.bindTraceArray()
	}
}

// draw draws the path begun, and is false when there is none and the model's
// own generator is to run.
func (g *gridPaths) draw(mode string) bool {
	c := g.now
	if c == nil {
		return false
	}
	n := max(min(sim.steps, gridPathPointsMost/max(g.count, 1)), 2)
	if m, ok := dynamics.MapFor(mode); ok {
		c.cloudRun(mode, m, n)
		c.ring.few = GridCloudFew(&c.ring.distinct, c.ring.newest)
		c.ring.draw(glctx.Types.Points, false, c.frame.Fit)
		return true
	}
	if !c.way && !c.trailRun(mode, n) {
		return false
	}
	c.ring.draw(gpu.drawMode, !gpu.drawMode.Equal(glctx.Types.Points), c.frame.Fit)
	return true
}

// gridPathMapPoints is how many points a frame a cell's own map runs on: the
// picture is the same however fast its points are replaced, and each is sent.
const gridPathMapPoints = 1500

// cloudRun runs a map's orbits on, as generateMap does, for as long as the
// cells' share of a frame is.
func (c *gridPath) cloudRun(mode string, m dynamics.MapSys, n int) {
	orbits := m.Count()
	c.orbits.Ensure(mode, m)
	if !c.started || len(c.ring.pts) != n || c.seeds != c.orbits.Seeds() {
		c.ring.reset(n)
		c.started, c.seeds, c.orbit = true, c.orbits.Seeds(), 0
	}
	if run.paused && c.ring.filled > 0 {
		return
	}
	start, budget := perfNowMS(), gridPathBudgetMS/float64(max(paths.count, 1))
	most := n
	if c.alone && c.ring.filled == n {
		most = min(n, gridPathMapPoints)
	}
	for added := range most {
		if added%mapBudgetCheck == 0 && added > 0 && c.ring.filled == n && perfNowMS()-start > budget {
			break
		}
		o := c.orbit
		c.orbit = (c.orbit + 1) % orbits
		p := c.orbits.At(o)
		x, y, z := m.Step(p[0], p[1], p[2])
		if !dynamics.Bounded(x, y, z) || c.alone && c.box.Strayed([3]float64{x, y, z}) {
			p = m.Start(o, orbits)
			x, y, z = p[0], p[1], p[2]
		}
		c.orbits.Set(o, [3]float64{x, y, z})
		c.ring.put([3]float32{float32(x), float32(y), float32(z)})
	}
}

// trailRun runs a flow's trail of n points on, and is false for one the
// generic stepper does not run.
func (c *gridPath) trailRun(mode string, n int) bool {
	sys, ok := dynamics.FlowSteered4(mode, &c.hold)
	if !ok {
		return false
	}
	if run.paused && c.started && c.ring.filled > 0 {
		return true
	}
	budget := frameBudgetCompiled
	if sys.Interpreted {
		budget = frameBudgetInterpreted
	}
	sub := effSubSteps(sim.speedSteps, n, budget)
	dt := sys.Dt() * float64(sim.speedScale)
	fresh := !c.started
	if fresh {
		ic := dynamics.InitCondFor(mode)
		c.state = [4]float64{float64(ic[0]), float64(ic[1]), float64(ic[2]), sys.W0}
		c.pace.Reset()
		// Past its way in, as the model is when it is first seen.
		flowRunOn(mode, sys, &c.state, &c.hold, sub, dt, min(n, 20000), stepNow, func(int, *[4]float64) {})
		c.started = true
	}
	points := n
	loop, held := dynamics.HoldAsked(mode), false
	if loop > 0 {
		state, _ := dynamics.HoldStateAt(mode, c.state)
		held = state == dynamics.HoldHeld
	}
	if fresh || len(c.ring.pts) != n {
		c.ring.reset(n)
	} else if k, catching := c.catch.Points(n, scan.frames, loop, held); catching {
		points = k
	} else {
		points = c.pace.Points(n, scan.frames)
		if c.pointMS > 0 {
			points = min(points, max(int(gridPathBudgetMS/float64(max(paths.count, 1))/c.pointMS), 1))
		}
	}
	skip := points - n // points a trail this long would not keep
	start := perfNowMS()
	flowRunOn(mode, sys, &c.state, &c.hold, sub, dt, points, stepNow, func(k int, st *[4]float64) {
		if k >= skip {
			c.ring.put([3]float32{float32(st[0]) * sys.Scale, float32(st[1]) * sys.Scale, float32(st[2]) * sys.Scale})
		}
	})
	if points > 0 {
		cost := (perfNowMS() - start) / float64(points)
		if c.pointMS > 0 {
			cost = c.pointMS + (cost-c.pointMS)*0.1
		}
		c.pointMS = cost
	}
	return true
}

// stepNow is one step by the integrator in force.
func stepNow(sys dynamics.FlowSys4, st *[4]float64, dt float64) { *st = sys.StepAt(*st, 0, dt) }

// flowRunOn runs trajectory st of mode on by n points of sub steps of dt each,
// as sys on its run hold, and hands each to put. step takes a free flow one
// step on. One that diverges begins again.
func flowRunOn(mode string, sys dynamics.FlowSys4, st *[4]float64, hold *dynamics.HoldRun, sub int, dt float64, n int,
	step func(sys dynamics.FlowSys4, st *[4]float64, dt float64), put func(k int, st *[4]float64)) {
	if sys.Steer != nil {
		sys = sys.WithRun(hold)
	}
	for k := range n {
		// On its loop, it is read off it as many steps on as there are.
		if sys.Steer != nil && sys.Steer.Ride(hold, st, dt*float64(sub)) {
			put(k, st)
			continue
		}
		for range sub {
			if sys.Steer != nil {
				*st = sys.StepAt(*st, 0, dt)
			} else {
				step(sys, st, dt)
			}
			if flowDiverged(*st) {
				ic := dynamics.InitCondFor(mode)
				*st = [4]float64{float64(ic[0]), float64(ic[1]), float64(ic[2]), sys.W()}
			}
		}
		put(k, st)
	}
}
