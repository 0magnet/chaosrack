package dynamics

import (
	"math"
	"math/bits"
)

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
	// Traced is the same of a grid four times as fine, where a closed loop stays
	// at a few hundred however long it runs, and a chaotic figure goes on filling.
	Traced int
	// Lap is how long a flow's closed loop is, in Reaches: about 4 for a ring, more
	// for one that goes round several times. It is 0 for what does not close.
	Lap float64
	// Shape is the coarse picture of the figure in its own box.
	Shape TryoutShape
}

// tryoutShapeSide is how many places a TryoutShape has to a side.
const tryoutShapeSide = 32

// TryoutShape is a coarse picture of a figure: the places it visits, and with near
// those next to them.
type TryoutShape struct {
	at, near [tryoutShapeSide * tryoutShapeSide * tryoutShapeSide / 64]uint64
}

// add marks the place at x, y, z, each 0 up to tryoutShapeSide.
func (s *TryoutShape) add(x, y, z int) {
	place := (x*tryoutShapeSide+y)*tryoutShapeSide + z
	if s.at[place/64]>>(place%64)&1 != 0 {
		return
	}
	s.at[place/64] |= 1 << (place % 64)
	for i := max(x-1, 0); i <= min(x+1, tryoutShapeSide-1); i++ {
		for j := max(y-1, 0); j <= min(y+1, tryoutShapeSide-1); j++ {
			for k := max(z-1, 0); k <= min(z+1, tryoutShapeSide-1); k++ {
				by := (i*tryoutShapeSide+j)*tryoutShapeSide + k
				s.near[by/64] |= 1 << (by % 64)
			}
		}
	}
}

// Apart is the share of the places of s and other that the other figure does not
// come near: 0 for the same figure, whatever its size, and 1 for nothing in common.
func (s *TryoutShape) Apart(other *TryoutShape) float64 {
	away, all := 0, 0
	for i := range s.at {
		away += bits.OnesCount64(s.at[i]&^other.near[i]) + bits.OnesCount64(other.at[i]&^s.near[i])
		all += bits.OnesCount64(s.at[i]) + bits.OnesCount64(other.at[i])
	}
	if all == 0 {
		return 0
	}
	return float64(away) / float64(all)
}

const (
	tryoutTransient = 40    // time units a flow runs in, unless its Settle is longer
	tryoutDuration  = 70    // and then runs on
	tryoutSteps     = 16000 // steps a flow is given at most
	tryoutPoints    = 4000
	// tryoutMapTransient is how many iterates a map that settles runs in.
	tryoutMapTransient = 12000
	tryoutGrid         = 32
	// tryoutRest is the share of the way a flow has come that it stays within when
	// it has come to rest. Still on its way there, each quarter of its run is
	// smaller than the one before, and the last less than tryoutSettling of the first.
	tryoutRest     = 0.01
	tryoutSettling = 0.7
	// tryoutClosed is how near itself, in Reaches, a loop comes back.
	tryoutClosed = 0.025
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
	run := Trajectory(mode, o.pacedFor(mode))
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
	t.Lap = lapOf(run, t.Reach) / t.Reach
	return t
}

// lapOf is the length of the closed loop that the last part of run goes round
// more than once, or 0. The loop is to be where it was at the middle of the run: a
// winding that moves on a little with each turn is no loop.
func lapOf(run [][3]float64, reach float64) float64 {
	apart := func(p, q [3]float64) float64 {
		return math.Hypot(math.Hypot(p[0]-q[0], p[1]-q[1]), p[2]-q[2])
	}
	const probes = 12
	end := len(run) - 1
	way, left := 0.0, false
	for lap := 1; lap < len(run)/3; lap++ {
		way += apart(run[end-lap+1], run[end-lap])
		left = left || apart(run[end], run[end-lap]) > 4*tryoutClosed*reach
		closed := left // before that it has not gone anywhere yet
		for i := 0; i < probes && closed; i++ {
			at := end - i*lap/probes
			closed = apart(run[at], run[at-lap]) <= tryoutClosed*reach+apart(run[at], run[at-1])
		}
		for i := 0; i < probes && closed; i++ {
			p, nearest := run[end-i*lap/probes], math.Inf(1)
			for j := range lap + 1 {
				nearest = min(nearest, apart(p, run[len(run)/2+j]))
			}
			closed = nearest <= 1.5*tryoutClosed*reach
		}
		if closed {
			return way
		}
	}
	return 0
}

// tryoutMap is TryoutOf of a map.
func tryoutMap(mode string, m MapSys) Tryout {
	var orbits Orbits
	orbits.Ensure(mode, m)
	n, left, transient := orbits.N(), 0, 0
	if m.Seed == nil && !m.Wanders {
		transient = tryoutMapTransient // it may be long on its way to a few points
	}
	run := make([][3]float64, 0, tryoutPoints)
	for k := range transient + tryoutPoints {
		p := orbits.At(k % n)
		x, y, z := m.Step(p[0], p[1], p[2])
		if !Bounded(x, y, z) {
			left++
			p = m.Start(k%n, n)
			x, y, z = p[0], p[1], p[2]
		}
		p = [3]float64{x, y, z}
		orbits.Set(k%n, p)
		if k >= transient {
			run = append(run, p)
		}
	}
	t := tryoutBox(run)
	t.Kept = float64(left) <= tryoutEscapes*float64(transient+tryoutPoints)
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
	places, fine := map[[3]int8]struct{}{}, make(map[[3]int8]struct{}, len(run))
	for _, p := range run {
		var at, by [3]int8
		var in [3]int
		for a := range 3 {
			v := (p[a] - t.Mid[a]) / t.Reach
			at[a] = int8(v * (tryoutGrid / 2))
			by[a] = int8(math.Floor(v * (2*tryoutGrid - 1)))
			in[a] = min(int((v+1)/2*tryoutShapeSide), tryoutShapeSide-1)
		}
		places[at], fine[by] = struct{}{}, struct{}{}
		t.Shape.add(max(in[0], 0), max(in[1], 0), max(in[2], 0))
	}
	t.Filled, t.Traced = len(places), len(fine)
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
