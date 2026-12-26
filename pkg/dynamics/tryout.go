package dynamics

import "math"

// Tryout is what a short run of a flow or a map, at its constants now, says of
// the figure it would draw.
type Tryout struct {
	// Kept is that the run stays on its figure and does not leave for infinity.
	Kept bool
	// Moving is that it does not come to rest on a point.
	Moving bool
	// Mid is the middle of the box it fills, and Reach half that box's diagonal.
	Mid   [3]float64
	Reach float64
	// Filled is how many places of a grid laid over the box it visits: tens for
	// a loop gone round again and again, hundreds for a chaotic figure.
	Filled int
}

const (
	tryoutTransient = 20    // time units a flow runs in, unless its Settle is longer
	tryoutDuration  = 80    // and then runs on
	tryoutSteps     = 16000 // steps a flow is given at most
	tryoutPoints    = 4000
	tryoutGrid      = 32
	// tryoutRest is the share of the way a flow has come that it stays within when
	// it has come to rest. Still on its way there, each quarter of its run is
	// smaller than the one before, and the last less than tryoutSettling of the first.
	tryoutRest     = 0.01
	tryoutSettling = 0.7
	// tryoutEscapes is the share of a map's iterates that may leave its figure.
	tryoutEscapes = 0.01
)

// TryoutOf runs mode at its constants now. It is of a flow running free,
// whatever its HOLD says. A mode without equations gives the zero Tryout.
func TryoutOf(mode string) Tryout {
	if m, ok := MapFor(mode); ok {
		return tryoutMap(mode, m)
	}
	o := TrajectoryOptions{Transient: tryoutTransient, Duration: tryoutDuration, MaxPoints: tryoutPoints, Free: true}
	dt, _, _ := FlowFor(mode)
	if s, ok := FlowFor4(mode); ok {
		dt = s.Dt()
		if s.Settle > 0 {
			o.Transient, o.Duration = s.Settle, s.Settle/2
		}
	}
	if dt <= 0 {
		return Tryout{}
	}
	if steps := (o.Transient + o.Duration) / dt; steps > tryoutSteps {
		o.Transient, o.Duration = o.Transient*tryoutSteps/steps, o.Duration*tryoutSteps/steps
	}
	run := Trajectory(mode, o)
	if len(run) < tryoutPoints/4 {
		return Tryout{}
	}
	t := tryoutBox(run)
	t.Kept = true
	quarter := len(run) / 4
	mid, first := boxOf(run[:quarter])
	last, settling := first, true
	for i := 1; i < 4; i++ {
		var reach float64
		mid, reach = boxOf(run[i*quarter : (i+1)*quarter])
		last, settling = reach, settling && reach < last
	}
	ic := InitCondFor(mode)
	way := max(first, math.Hypot(math.Hypot(float64(ic[0])-mid[0], float64(ic[1])-mid[1]), float64(ic[2])-mid[2]))
	t.Moving = last > tryoutRest*way && !(settling && last < tryoutSettling*first)
	return t
}

// tryoutMap is TryoutOf of a map.
func tryoutMap(mode string, m MapSys) Tryout {
	var orbits Orbits
	orbits.Ensure(mode, m)
	n, left := orbits.N(), 0
	run := make([][3]float64, 0, tryoutPoints)
	for k := range tryoutPoints {
		p := orbits.At(k % n)
		x, y, z := m.Step(p[0], p[1], p[2])
		if !Bounded(x, y, z) {
			left++
			p = m.Start(k%n, n)
			x, y, z = p[0], p[1], p[2]
		}
		p = [3]float64{x, y, z}
		orbits.Set(k%n, p)
		run = append(run, p)
	}
	t := tryoutBox(run)
	t.Kept = float64(left) <= tryoutEscapes*tryoutPoints
	t.Moving = t.Reach > 1e-6 && t.Filled > 1
	return t
}

// tryoutBox is the box run fills and how much of it.
func tryoutBox(run [][3]float64) Tryout {
	var t Tryout
	t.Mid, t.Reach = boxOf(run)
	if !(t.Reach > 0) {
		return t
	}
	places := map[[3]int8]struct{}{}
	for _, p := range run {
		var at [3]int8
		for a := range 3 {
			at[a] = int8((p[a] - t.Mid[a]) / t.Reach * (tryoutGrid / 2))
		}
		places[at] = struct{}{}
	}
	t.Filled = len(places)
	return t
}

// boxOf is the middle of the box run fills and half its diagonal.
func boxOf(run [][3]float64) (mid [3]float64, reach float64) {
	low, high := run[0], run[0]
	for _, p := range run {
		for a := range 3 {
			low[a], high[a] = min(low[a], p[a]), max(high[a], p[a])
		}
	}
	var sum float64
	for a := range 3 {
		mid[a] = (low[a] + high[a]) / 2
		sum += (high[a] - low[a]) * (high[a] - low[a])
	}
	return mid, math.Sqrt(sum) / 2
}

// TryoutPoints is the Tryout of a figure that is drawn and not run.
func TryoutPoints(pts [][3]float64) Tryout {
	if len(pts) == 0 {
		return Tryout{}
	}
	for _, p := range pts {
		if !Bounded(p[0], p[1], p[2]) {
			return Tryout{}
		}
	}
	t := tryoutBox(pts)
	t.Kept, t.Moving = true, t.Reach > 1e-6
	return t
}
