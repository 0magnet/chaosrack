package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// A cell of the Grid whose flow or map has constants of its own, by hand or by
// the sweep, runs a path of its own. All cells share one camera, so each such
// figure is fitted to the box the shared one fills: framed when its constants
// change and come to rest, and held from then on.

// GridPathBox is the box a flow's or a map's figure fills: its middle and its
// size, the half of its diagonal. The zero value is of no figure.
type GridPathBox struct {
	Mid  [3]float64
	Size float64
	// Far is how far the figure goes from Mid, and Low and High are the box's
	// corners, for a cell framed for it alone (GridPathModelFit).
	Far       float64
	Low, High [3]float64
	// Way is the path of a flow that settles on a point, from its start until it
	// is there: its trail would be that point, and the cell look empty. The box is
	// then the way's.
	Way [][3]float64
}

// gridPathOrbit is how many iterates of a map are looked at for its box.
const gridPathOrbit = 4000

// GridPathBoxOf is the box of model's figure at its constants now.
func GridPathBoxOf(model string) GridPathBox {
	box, _ := gridPathBoxRun(model)
	return box
}

// gridPathBoxRun is GridPathBoxOf with the run that it was measured on.
func gridPathBoxRun(model string) (GridPathBox, [][3]float64) {
	if m, ok := dynamics.MapFor(model); ok {
		run := gridMapRun(model, m)
		if len(run) < 2 {
			return GridPathBox{}, run
		}
		f := NewOpeningFrame(run) // without its strays
		box := gridPathBoxBetween(f.Low, f.High)
		box.Far = box.Size
		return box, run
	}
	o := dynamics.DefaultTrajectoryFor(model)
	o.Free = true // held on a loop, it keeps the size of the flow
	if sys, ok := dynamics.FlowFor4(model); ok && sys.Settle > 0 {
		o.Transient, o.Duration = sys.Settle, sys.Settle/2
	}
	run := dynamics.Trajectory(model, o)
	if len(run) < 2 {
		return GridPathBox{}, run
	}
	box, end := gridPathBoxAround(run), gridPathBoxAround(run[len(run)*3/4:])
	// Coming to its point ever more slowly, as at the edge of settling at all.
	settling := end.Size < gridPathSettling*gridPathBoxAround(run[:len(run)/4+1]).Size
	if end.Size > gridPathSettled*box.Size && box.Size > 0 && !settling {
		return box, run
	}
	// Near its end it hardly moves: does it come from farther off?
	o.Transient, o.Duration, o.MaxPoints = 0, o.Transient+o.Duration, gridPathWayMost
	way := dynamics.Trajectory(model, o)
	if len(way) < 2 {
		return box, run
	}
	whole := gridPathBoxAround(way)
	if end.Size > gridPathSettled*whole.Size && !(settling && end.Size < gridPathSettling/8*whole.Size) {
		return box, run
	}
	for i := len(way) - 1; i > 0; i-- {
		if gridPathApart(way[i], end.Mid) > gridPathSettled/4*whole.Size {
			way = way[:min(i+2, len(way))]
			break
		}
	}
	whole = gridPathBoxAround(way)
	whole.Way = way
	return whole, run
}

const (
	// gridPathSettled is the share of a flow's way that its end stays within when
	// it has settled, and gridPathWayMost how many points of the way are kept.
	gridPathSettled = 0.02
	// gridPathSettling is how much smaller the end of a run is than its start
	// when it is on its way there.
	gridPathSettling = 0.8
	gridPathWayMost  = 12000
)

// Strayed reports whether p is well outside the box: a map whose orbits wander
// off for ever, as Hopalong's, is begun again there in a cell framed for it
// alone, or the cell would empty from the middle.
func (b *GridPathBox) Strayed(p [3]float64) bool {
	return b.Far > 0 && gridPathApart(p, b.Mid) > gridPathStray*b.Far
}

// gridPathStray is how many times as far as the box goes that is.
const gridPathStray = 1.5

// gridPathApart is how far a is from b.
func gridPathApart(a, b [3]float64) float64 {
	x, y, z := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return math.Sqrt(x*x + y*y + z*z)
}

// gridPathBoxAround is the box run fills.
func gridPathBoxAround(run [][3]float64) GridPathBox {
	low, high := run[0], run[0]
	for _, p := range run {
		for a := range 3 {
			low[a], high[a] = min(low[a], p[a]), max(high[a], p[a])
		}
	}
	box := gridPathBoxBetween(low, high)
	for _, p := range run {
		box.Far = max(box.Far, gridPathApart(p, box.Mid))
	}
	return box
}

// gridPathBoxBetween is the box between two corners.
func gridPathBoxBetween(low, high [3]float64) GridPathBox {
	var b GridPathBox
	var sum float64
	for a := range 3 {
		b.Mid[a] = (low[a] + high[a]) / 2
		sum += (high[a] - low[a]) * (high[a] - low[a])
	}
	b.Low, b.High, b.Size = low, high, math.Sqrt(sum)/2
	if math.IsNaN(b.Size) || math.IsInf(b.Size, 0) {
		return GridPathBox{}
	}
	return b
}

// gridMapRun is a map's orbits run on until they fill their figure.
func gridMapRun(model string, m dynamics.MapSys) [][3]float64 {
	var orbits dynamics.Orbits
	orbits.Ensure(model, m)
	n := m.Count()
	run := make([][3]float64, 0, gridPathOrbit)
	for k := range max(gridPathOrbit, 2*n) {
		p := orbits.At(k % n)
		x, y, z := m.Step(p[0], p[1], p[2])
		if !dynamics.Bounded(x, y, z) {
			p = m.Start(k%n, n)
			x, y, z = p[0], p[1], p[2]
		}
		orbits.Set(k%n, [3]float64{x, y, z})
		run = append(run, [3]float64{x, y, z})
	}
	return run
}

// GridPathFit puts a cell's figure where the shared one is: a point p of it is
// drawn at (p-From)*Scale+To. The zero value leaves it where it is.
type GridPathFit struct {
	From, To [3]float64
	Scale    float64
}

// gridPathScaleMost is how much larger a figure is drawn for its cell at most:
// a map that has settled on a point is not blown up to fill it.
const gridPathScaleMost = 8

// GridPathFitted is the fit of a figure that fills own to a cell framed for
// one that fills shared.
func GridPathFitted(own, shared GridPathBox) GridPathFit {
	if !(own.Size > 0) || !(shared.Size > 0) {
		return GridPathFit{}
	}
	scale := shared.Size / own.Size
	if len(own.Way) == 0 { // the way to a point is a figure of its own
		scale = min(scale, gridPathScaleMost)
	}
	return GridPathFit{From: own.Mid, To: shared.Mid, Scale: scale}
}

// GridPathFraming is what a cell's path is framed by: the box it filled when the
// sheet it is on was made, which holds while its constants are turned.
type GridPathFraming struct {
	sheet string
	Box   GridPathBox
	// Fit puts it where the shared path is, or in a ball of its own.
	Fit GridPathFit
}

// Follow frames the path, which fills box now, if sheet is another than it was
// framed on. shared is the box of the cells' shared path, nil for a cell of a
// model of its own.
func (f *GridPathFraming) Follow(sheet string, box GridPathBox, shared *GridPathBox) {
	if f.sheet == sheet {
		return
	}
	f.sheet, f.Box = sheet, box
	if shared == nil {
		f.Fit = GridPathAlone(box)
	} else {
		f.Fit = GridPathFitted(box, *shared)
	}
}

// At is where point p of the figure is drawn.
func (f GridPathFit) At(p [3]float32) [3]float32 {
	if f.Scale == 0 {
		return p
	}
	for a := range 3 {
		p[a] = float32((float64(p[a])-f.From[a])*f.Scale + f.To[a])
	}
	return p
}

// Point is At in full precision.
func (f GridPathFit) Point(p [3]float64) [3]float64 {
	if f.Scale == 0 {
		return p
	}
	for a := range 3 {
		p[a] = (p[a]-f.From[a])*f.Scale + f.To[a]
	}
	return p
}

// GridPathRest says when a cell's figure is to be framed: at once when it is
// new, and again when its constants have changed and rested.
type GridPathRest struct {
	at     []float32
	rested int
	since  int
	owed   bool
}

const (
	// gridPathRestFrames is how long the constants stand still before a figure is
	// framed again, and gridPathMoveFrames how long they move without a rest: a
	// drifting sweep never rests.
	gridPathRestFrames = 10
	gridPathMoveFrames = 60
)

// Due takes in the constants at of this frame and reports whether they have
// changed since the last, and whether the figure is to be framed now.
func (r *GridPathRest) Due(at []float32) (changed, due bool) {
	if len(r.at) != len(at) {
		r.at, r.rested, r.since, r.owed = append(r.at[:0], at...), 0, 0, false
		return true, true
	}
	for i, v := range at {
		if r.at[i] != v {
			changed = true
		}
	}
	if changed {
		copy(r.at, at)
		r.rested, r.owed = 0, true
	}
	if !r.owed {
		return changed, false
	}
	r.rested++
	r.since++
	if r.rested > gridPathRestFrames || r.since > gridPathMoveFrames {
		r.rested, r.since, r.owed = 0, 0, false
		return changed, true
	}
	return changed, false
}

// Reset has the figure framed as a new one.
func (r *GridPathRest) Reset() { r.at = nil }

// GridConstants are model's constants now, into out.
func GridConstants(model string, out []float32) []float32 {
	out = out[:0]
	for _, p := range dynamics.Constants(model) {
		out = append(out, *p.Value)
	}
	return out
}

const (
	// gridCloudFewPlaces is how few places a map's points may be at to count
	// as a cycle, and gridCloudFewDrawn how many points are then drawn.
	gridCloudFewPlaces = 64
	gridCloudFewDrawn  = 1024
)

// GridCloudFew reports whether a map's newest points are at a few places, as a
// map on a short cycle's are. Twenty thousand points over the same few pixels
// look as a thousand do and cost a GPU several frames. newest is the point k
// points ago, and places is kept for the next call.
func GridCloudFew(places *map[[3]float32]struct{}, newest func(k int) ([3]float32, bool)) bool {
	if *places == nil {
		*places = make(map[[3]float32]struct{}, gridCloudFewPlaces+1)
	}
	clear(*places)
	for k := range gridCloudFewDrawn {
		p, ok := newest(k)
		if !ok {
			return false
		}
		(*places)[p] = struct{}{}
		if len(*places) > gridCloudFewPlaces {
			return false
		}
	}
	return true
}

// FlowFit is how far flow model is to be taken to reach, at its constants now,
// for a camera fitted to that and zoomed by zoom to show it as large as a render
// does. A render fits the settled figure round its own middle. It is 0 for a
// model with no settled figure.
func FlowFit(model string, zoom float64) float64 {
	o := dynamics.DefaultTrajectoryFor(model)
	o.Free = true
	if sys, ok := dynamics.FlowFor4(model); ok && sys.Settle > 0 {
		o.Transient, o.Duration = sys.Settle, sys.Settle/2
	}
	run := dynamics.Trajectory(model, o)
	reach := 0.0
	for _, p := range run {
		reach = max(reach, math.Abs(p[0]), math.Abs(p[1]), math.Abs(p[2]))
	}
	if reach == 0 {
		return 0
	}
	const (
		filled = 0.85   // of half the height, by a render's figure
		half   = 0.4142 // of half the height over the distance, tan 22.5°
	)
	stand := float64(zoomedDist(float32(3*reach), float32(zoom))) / (3 * reach)
	stand *= gridPathApartMost(run) / filled / half
	if fit := stand / (1 - zoom/100); fit < 100 {
		return fit / 3
	}
	return (stand + zoom) / 3
}

// gridPathApartMost is how far run gets from its box's middle.
func gridPathApartMost(run [][3]float64) float64 {
	mid, most := BoundsMid(run), 0.0
	for _, p := range run {
		most = max(most, gridPathApart(p, mid))
	}
	return most
}
