package dynamics

import (
	"math"
	"sort"
)

// Trajectories of the registered flows, for anything outside the browser that
// wants the curve itself rather than a picture of it — the STL export, and
// the chaos guard's sibling tests.
//
// The vector fields, the timesteps and the initial conditions all come from
// the same registry the renderer integrates, so a path exported here is the
// path the app draws, not a second implementation of the same equations.

// Keys is every system with a registered vector field, sorted. 4-D systems
// are included: what they trace is the (x,y,z) projection, which is what the
// renderer draws.
//
// Sorted rather than in the catalog's order, which is what it used to be. The
// catalog is the MODE SELECTOR — labels, groups, descriptions, the order a
// knob turns through — and a package about vector fields has no business
// knowing about it. Sorting is stable for the same reason and costs nothing;
// a caller that wants them in panel order has the catalog and can say so.
func Keys() []string {
	out := make([]string, 0, len(flowSystems)+len(flowSystems4()))
	for k := range flowSystems {
		out = append(out, k)
	}
	for k := range flowSystems4() {
		if _, dup := flowSystems[k]; !dup {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// HasFlow reports whether a mode has a registered vector field. Parametric
// curves and geometry do not.
func HasFlow(mode string) bool {
	if _, ok := flowSystems[mode]; ok {
		return true
	}
	_, ok := flowSystems4()[mode]
	return ok
}

// TrajectoryOptions controls how much of a flow is traced.
type TrajectoryOptions struct {
	// Transient is how long to integrate before recording, in the system's
	// own time units. A trajectory recorded from its initial condition starts
	// with a run-in from wherever that point was to the attractor, which is
	// not part of the attractor and looks like a stray whisker on a model.
	Transient float64

	// Duration is how long to record for, in the same units.
	Duration float64

	// MaxPoints caps the returned path, thinning by taking every Nth step.
	// A tube swept along a million points is a mesh no viewer will open — and
	// the app's own STL loader indexes with 16-bit indices, so a model wants
	// to stay under 65535 vertices: 4000 rings of 8 is 32000 of them.
	MaxPoints int

	// Free traces the flow running free whatever its HOLD says: what a picture
	// of a held one is framed by, so that the view stays where it is.
	Free bool

	// Pause, when set, is called now and then between two steps, for a
	// caller that shares the constants with another (ParamSet.Yield).
	Pause func()
}

// trajectoryPauseSteps is how many steps go by between two calls of Pause.
const trajectoryPauseSteps = 256

// pausing is step, with Pause called between its runs of steps.
func (o TrajectoryOptions) pausing(step func()) func() {
	if o.Pause == nil {
		return step
	}
	n := 0
	return func() {
		n++
		if n%trajectoryPauseSteps == 0 {
			o.Pause()
		}
		step()
	}
}

// DefaultTrajectory is a reasonable trace of any registered flow: past the
// run-in, long enough to close the figure, thinned to something a mesh can
// carry.
func DefaultTrajectory() TrajectoryOptions {
	return TrajectoryOptions{Transient: 20, Duration: 220, MaxPoints: 4000}
}

// DefaultTrajectoryFor is DefaultTrajectory at the pace of flow mode.
func DefaultTrajectoryFor(mode string) TrajectoryOptions {
	return DefaultTrajectory().pacedFor(mode)
}

// trajectoryStride is the most steps from one point of a paced run to the next.
const trajectoryStride = 6

// pacedFor gives a run of one of NamedFlows, slow or fast, as many turns as its
// points can show.
func (o TrajectoryOptions) pacedFor(mode string) TrajectoryOptions {
	f := NamedFlowFor(mode)
	if f == nil || o.Duration <= 0 {
		return o
	}
	full := float64(o.MaxPoints) * f.StepNow()
	pace := min(max(o.Duration, full), trajectoryStride*full) / o.Duration
	o.Transient, o.Duration = o.Transient*pace, o.Duration*pace
	return o
}

// trajectoryDefaulted is the default trace, paused as o is.
func trajectoryDefaulted(mode string, o TrajectoryOptions) TrajectoryOptions {
	d := DefaultTrajectoryFor(mode)
	d.Pause = o.Pause
	d.Free = o.Free
	return d
}

// Trajectory integrates a registered flow from its own initial condition and
// returns the path. It returns nil for a mode with no vector field.
func Trajectory(mode string, o TrajectoryOptions) [][3]float64 {
	// A held flow is traced from its loop on, as it is held whatever the
	// integrator (FlowSteered4).
	run := HoldRun{}
	if s4, ok := flowSteered4(mode, &run, true); ok && s4.Steer != nil && !o.Free {
		return trajectory4(s4, mode, o)
	}
	if Registered4(mode) {
		if s4, ok := FlowFor4(mode); ok {
			return trajectory4(s4, mode, o)
		}
	}
	sys, ok := flowSystems[mode]
	if !ok {
		return nil
	}
	dt := sys.dt()
	if dt <= 0 {
		return nil
	}
	if o.Duration <= 0 {
		o = trajectoryDefaulted(mode, o)
	}
	if o.MaxPoints < 2 {
		o.MaxPoints = 2
	}

	ic := InitCondFor(mode)
	x, y, z := float64(ic[0]), float64(ic[1]), float64(ic[2])

	// Stepped by the integrator in force, as the page steps it
	// (integrator.go). Under Euler a classic takes its own float32 field, as
	// its render loop does, and some systems do not survive at all:
	// Rabinovich–Fabrikant is stiff with a small basin and escapes during
	// the transient, and this returns nothing.
	step := func() { x, y, z = RK4(sys.f, dt, x, y, z) }
	if UsingEuler() {
		step = func() {
			dx, dy, dz := sys.f(x, y, z)
			x, y, z = x+dt*dx, y+dt*dy, z+dt*dz
		}
		if dtp, f32, ok := Classic(mode); ok {
			x32, y32, z32 := ic[0], ic[1], ic[2]
			step = func() {
				h := *dtp
				dx, dy, dz := f32(x32, y32, z32)
				x32, y32, z32 = x32+h*dx, y32+h*dy, z32+h*dz
				x, y, z = float64(x32), float64(y32), float64(z32)
			}
		}
	}
	step = o.pausing(step)
	for t := 0.0; t < o.Transient; t += dt {
		step()
		if diverged(x, y, z) {
			return nil
		}
	}

	total := max(int(o.Duration/dt), 2)
	// Round the stride UP, or MaxPoints is not a maximum: flooring lets a
	// trace of 11000 steps capped at 4000 take every 2nd step and return
	// 5500, which is how one attractor came out half again as heavy as the
	// viewer's index pipeline allows.
	every := 1
	if total > o.MaxPoints {
		every = (total + o.MaxPoints - 1) / o.MaxPoints
	}
	out := make([][3]float64, 0, total/every+1)
	for i := range total {
		step()
		if diverged(x, y, z) {
			break
		}
		if i%every == 0 {
			out = append(out, [3]float64{x, y, z})
		}
	}
	return out
}

// diverged reports a trajectory that has left the attractor for good — some
// systems are only conditionally stable, and an exported model of a run to
// infinity is a straight line to nowhere.
func diverged(x, y, z float64) bool {
	const far = 1e6
	if math.IsNaN(x) || math.IsNaN(y) || math.IsNaN(z) {
		return true
	}
	if math.IsInf(x, 0) || math.IsInf(y, 0) || math.IsInf(z, 0) {
		return true
	}
	return math.Abs(x) > far || math.Abs(y) > far || math.Abs(z) > far
}

// trajectory4 traces a 4-D system and returns the (x,y,z) projection — which
// is what the renderer draws and what the fourth coordinate is hidden from.
//
// The hidden state has to be seeded on the attractor rather than at zero: the
// hyper-Rössler DIVERGES from w=0 at the canonical parameters, and the render
// loop only looks healthy there because its divergence guard keeps reseeding.
func trajectory4(s FlowSys4, mode string, o TrajectoryOptions) [][3]float64 {
	dt := s.Dt()
	if dt <= 0 {
		return nil
	}
	if o.Duration <= 0 {
		o = trajectoryDefaulted(mode, o)
	}
	if o.MaxPoints < 2 {
		o.MaxPoints = 2
	}
	ic := InitCondFor(mode)
	st := [4]float64{float64(ic[0]), float64(ic[1]), float64(ic[2]), s.W0}
	now := 0.0
	step := o.pausing(func() {
		st = s.StepAt(st, now, dt)
		now += dt
	})
	for t := 0.0; t < o.Transient; t += dt {
		step()
		if diverged(st[0], st[1], st[2]) {
			return nil
		}
	}
	total := max(int(o.Duration/dt), 2)
	every := 1
	if total > o.MaxPoints {
		every = (total + o.MaxPoints - 1) / o.MaxPoints
	}
	out := make([][3]float64, 0, total/every+1)
	sc := float64(s.Scale)
	for i := range total {
		step()
		if diverged(st[0], st[1], st[2]) {
			break
		}
		if i%every == 0 {
			out = append(out, [3]float64{st[0] * sc, st[1] * sc, st[2] * sc})
		}
	}
	return out
}

// RK4 advances a 3-D field by one step of classical Runge-Kutta.
func RK4(f Deriv, dt, x, y, z float64) (float64, float64, float64) {
	k1x, k1y, k1z := f(x, y, z)
	k2x, k2y, k2z := f(x+dt/2*k1x, y+dt/2*k1y, z+dt/2*k1z)
	k3x, k3y, k3z := f(x+dt/2*k2x, y+dt/2*k2y, z+dt/2*k2z)
	k4x, k4y, k4z := f(x+dt*k3x, y+dt*k3y, z+dt*k3z)
	return x + dt/6*(k1x+2*k2x+2*k3x+k4x),
		y + dt/6*(k1y+2*k2y+2*k3y+k4y),
		z + dt/6*(k1z+2*k2z+2*k3z+k4z)
}

// RK4x4 is the same step for a 4-D field.
func RK4x4(f Deriv4, dt float64, s [4]float64) [4]float64 {
	add := func(s [4]float64, k [4]float64, h float64) [4]float64 {
		return [4]float64{s[0] + h*k[0], s[1] + h*k[1], s[2] + h*k[2], s[3] + h*k[3]}
	}
	eval := func(s [4]float64) [4]float64 {
		a, b, c, d := f(s[0], s[1], s[2], s[3])
		return [4]float64{a, b, c, d}
	}
	k1 := eval(s)
	k2 := eval(add(s, k1, dt/2))
	k3 := eval(add(s, k2, dt/2))
	k4 := eval(add(s, k3, dt))
	var out [4]float64
	for i := range 4 {
		out[i] = s[i] + dt/6*(k1[i]+2*k2[i]+2*k3[i]+k4[i])
	}
	return out
}
