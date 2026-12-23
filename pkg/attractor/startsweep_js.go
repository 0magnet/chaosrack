//go:build js && wasm && !canvasonly

package attractor

// The Grid's start sweep: one trajectory of the current flow per cell, each
// started a distance ε from the model's own, so the grid shows sensitive
// dependence on initial conditions — the defining property of chaos — live.
// With the Grid's Overlay on, the cells are drawn one over another, and a
// grid of two is what the Twin switch was: the model and a copy started ε
// away, coming apart.
//
// A flow integrates, so a sweep of one of its PARAMETERS is not offered
// (GridSweepParams): one integrator would be smeared across the cells. The
// start is the sweep a flow can have, because each cell here integrates its
// own state. All of them use the SAME generic stepper (dynamics.FlowFor4), so
// their separation reflects the dynamics, never an integrator mismatch.
//
// The λ measurement lives in pkg/analysis and lyaplive_js.go, on a probe pair
// of its own, and its readout is the model bank's λ cell. tick is only where
// it is advanced: generateForMode reaches tick every frame for every mode
// that has a trajectory at all, BEFORE any of the switch-conditional
// branches, so it is the one per-frame hook a measurement can hang off — and
// the modes it does not reach (the spectrogram surfaces, the recurrence plot,
// the audio scopes) are exactly the modes with no exponent to measure.

import "github.com/0magnet/chaosrack/pkg/dynamics"

// startSweep is the start sweep's trajectories, one per cell.
type startSweep struct {
	seeded string             // mode the trajectories were seeded for
	eps    []float64          // the ε each was seeded with, by cell
	states [][4]float64       // each cell's trajectory
	buf    []float32          // vertex scratch for every cell but the first (vertBuf holds it)
	hold   []dynamics.HoldRun // each cell's place on the loop of a held flow
	catch  []TrailCatch       // each cell caught by HOLD, or let go
	wins   [][][3]float32     // and its trail meanwhile, nil when it is not
	// flow is the flow as this frame steps it and before as the last did.
	flow, before dynamics.FlowSys4
}

var starts startSweep

func (s *startSweep) invalidate() { s.seeded = "" }

// startSweepable reports whether mode can have a start sweep: whether it is
// a flow the generic stepper integrates. The bifurcation explorer and the
// Poincaré section are excluded by name, as generateForMode excludes them.
func startSweepable(mode string) bool { return StartSweepable(mode) }

// startSweepOn reports whether this frame draws mode's cells as a start
// sweep.
func startSweepOn(mode string) bool {
	return viewSplit() && (grid.sweepTarget() == "#start" || grid.sweepTarget2() == "#start") && startSweepable(mode)
}

// startEps is the ε cell i of n starts at: its place on the axis the start
// is swept along, between FROM and TO.
func startEps(i, n int) float64 {
	across, down := sweepCellT(i, n)
	t := across
	if grid.sweepTarget() != "#start" {
		t = down
	}
	return StartEps(t)
}

// seed starts every cell's trajectory together from the model's initial
// condition, moved ε along x: started together, so what the cells show
// apart is the dynamics and not when each began.
func (s *startSweep) seed(mode string, sys dynamics.FlowSys4, n int) {
	ic := dynamics.InitCondFor(mode)
	s.eps = s.eps[:0]
	for c := range n {
		s.eps = append(s.eps, startEps(c, n))
	}
	s.states = s.states[:0]
	for _, e := range s.eps {
		s.states = append(s.states, [4]float64{float64(ic[0]) + e, float64(ic[1]), float64(ic[2]), sys.W()})
	}
	s.catch, s.wins = make([]TrailCatch, n), make([][][3]float32, n)
	s.seeded = mode
}

// tick draws the trajectory of the cell being drawn (viewPass). Returns
// false when the normal generator should run instead: no start sweep, or not
// a flow.
func (s *startSweep) tick(mode string) bool {
	// The λ probe advances once a frame, however many cells are drawn.
	if viewPass <= 0 {
		lyapLive.tick(mode)
	}
	if !startSweepOn(mode) {
		return false
	}
	n := grid.n()
	i := max(viewPass, 0)
	if len(s.hold) < n {
		s.hold = make([]dynamics.HoldRun, n)
	}
	if i >= len(s.hold) {
		return false
	}
	sys, _ := dynamics.FlowSteered4(mode, &s.hold[i])
	if i == 0 && (s.seeded != mode || !s.epsCurrent(n)) {
		s.seed(mode, sys, n)
	}
	if i >= len(s.states) {
		return false
	}
	if i == 0 {
		s.before, s.flow = s.flow, sys
	}
	budget := frameBudgetCompiled
	if sys.Interpreted {
		budget = frameBudgetInterpreted
	}
	// The cells' trajectories share the frame budget, as Twin's two did;
	// the λ probe has a budget of its own.
	sub := effSubSteps(sim.speedSteps, sim.steps, budget/max(n, 2))
	dt := sys.Dt() * float64(sim.speedScale)
	scale := sys.Scale
	invN := float32(1) / float32(sim.steps-1)

	out := sim.vertBuf[:sim.steps*4]
	if i > 0 {
		if len(s.buf) < sim.steps*4 {
			s.buf = make([]float32, cap(sim.vertBuf))
		}
		out = s.buf[:sim.steps*4]
	}
	if !s.caught(mode, i, sub, dt, out) {
		s.run(mode, sys, i, sub, dt, sim.steps, func(k int, st *[4]float64) {
			j := k * 4
			out[j] = float32(st[0]) * scale
			out[j+1] = float32(st[1]) * scale
			out[j+2] = float32(st[2]) * scale
			out[j+3] = float32(k) * invN
		})
	}
	if i == 0 {
		st := &s.states[0]
		// The app-wide integrator state follows the first cell, so the
		// permalink, Model Out SCAN and the end of the sweep continue
		// seamlessly.
		sim.x, sim.y, sim.z = float32(st[0]), float32(st[1]), float32(st[2])
		sim.x64, sim.y64, sim.z64 = st[0], st[1], st[2]
		sys.SetW(st[3])
	}
	gpu.uploadVerticesOnly(out, gpu.drawMode, sim.steps)
	return true
}

// run runs cell i's trajectory of mode on by n points of sub steps of dt each,
// as sys, and hands each to put.
func (s *startSweep) run(mode string, sys dynamics.FlowSys4, i, sub int, dt float64, n int, put func(k int, st *[4]float64)) {
	st := &s.states[i]
	if sys.Steer != nil {
		sys = sys.WithRun(&s.hold[i])
	}
	for k := range n {
		// On its loop, the cell is read off it as many steps on as there are.
		if sys.Steer != nil && sys.Steer.Ride(&s.hold[i], st, dt*float64(sub)) {
			put(k, st)
			continue
		}
		for range sub {
			if sys.Steer != nil {
				*st = sys.StepAt(*st, 0, dt)
			} else {
				flowStep(sys, st, dt)
			}
			if flowDiverged(*st) {
				ic := dynamics.InitCondFor(mode)
				*st = [4]float64{float64(ic[0]), float64(ic[1]), float64(ic[2]), sys.W()}
			}
		}
		put(k, st)
	}
}

// startCatchMost is how many points the cells may keep between them while they
// are caught, 12 bytes each. Longer trails are on their loops at once.
const startCatchMost = 4_000_000

// caught draws cell i in out while HOLD catches it or lets it go, its trail run
// on slowly as the single view's is (TrailCatch), and is false otherwise. The
// sweep keeps no trail of its own, so the first frame runs one as the flow was
// before HOLD was turned.
func (s *startSweep) caught(mode string, i, sub int, dt float64, out []float32) bool {
	if i >= len(s.catch) {
		return false
	}
	n := sim.steps
	loop, held := dynamics.HoldAsked(mode), false
	if loop > 0 {
		state, _ := dynamics.HoldStateAt(mode, s.states[i])
		held = state == dynamics.HoldHeld
	}
	run, on := s.catch[i].Points(n, scan.frames, loop, held)
	if !on || n*len(s.catch) > startCatchMost {
		s.wins[i] = nil
		return false
	}
	scale := s.flow.Scale
	point := func(st *[4]float64) [3]float32 {
		return [3]float32{float32(st[0]) * scale, float32(st[1]) * scale, float32(st[2]) * scale}
	}
	if len(s.wins[i]) != n {
		win := make([][3]float32, n)
		s.run(mode, s.before, i, sub, dt, n, func(k int, st *[4]float64) { win[k] = point(st) })
		s.wins[i] = win
	}
	win := s.wins[i]
	from, skip := TrailSlide(win, run)
	s.run(mode, s.flow, i, sub, dt, run, func(k int, st *[4]float64) {
		if k >= skip {
			win[from+k-skip] = point(st)
		}
	})
	invN := float32(1) / float32(n-1)
	for k, p := range win {
		j := k * 4
		out[j], out[j+1], out[j+2], out[j+3] = p[0], p[1], p[2], float32(k)*invN
	}
	return true
}

// epsCurrent reports whether the trajectories were seeded for n cells at
// the ε each would start at now: no FROM, TO or grid change since.
func (s *startSweep) epsCurrent(n int) bool {
	if len(s.eps) != n {
		return false
	}
	for c, e := range s.eps {
		if e != startEps(c, n) {
			return false
		}
	}
	return true
}
