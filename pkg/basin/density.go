package basin

import (
	"math"
	"math/bits"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// The systems of the Buddhabrot: how often each place is come by on the ways of
// all the c that leave the Mandelbrot set, or of all that stay. The c are spread
// evenly, and near come from a walk among those that come by (Metropolis's).

// DensityKind is what a system of the Buddhabrot adds up.
type DensityKind int

const (
	// DensityLeaves is the ways of what leaves.
	DensityLeaves DensityKind = iota + 1
	// DensityStays is the ways of what stays.
	DensityStays
	// DensityColors is DensityLeaves in red, those that leave in a tenth of the
	// steps in green too, and in a hundredth in blue.
	DensityColors
	// DensityShip is the Burning Ship's DensityLeaves.
	DensityShip
)

// DensityLimits are how many steps a way may have, by the LIMIT knob, a View's A.
var DensityLimits = [...]int{20, 50, 100, 200, 500, 1000, 2000, 5000, 10000}

const (
	// densitySide is how many cells the map has across and up.
	densitySide = 640
	// densityWalks are how many walks there are, each of a chance of its own, and
	// densityTurn how many steps of z one takes at a time.
	densityWalks = 16
	densityTurn  = 1 << 15
	// densityTurns is how many turns there are in all, and densityMore times as
	// many where the c are walked among.
	densityTurns = 16000
	densityMore  = 3
	// densityNear is the zoom from which on the c are walked among, and
	// densityBeside how many cells wide the widest step is.
	densityNear   = 3
	densityBeside = 80
	// densityFrame is the most a frame is at work on it.
	densityFrame = 4 * time.Millisecond
	// densityRows is how many rows are painted at a time, and densityBlock the most
	// cells across that are painted as one while there is little to go by.
	densityRows  = 32
	densityBlock = 8
	// densityFew is how many places come by a painted cell is to have.
	densityFew = 12
)

// densities is a system of the Buddhabrot. It stands upright: the imaginary part
// goes across, and the real one down.
func densities(name string, kind DensityKind, mid, half float64, rule escapeRule) System {
	s := escapes(name, 0, 0, 0, 0, half, 10, 0, nil)
	s.Escapes, s.Density, s.Slice, s.MidY = false, kind, Constant{}, -mid
	s.Law = func(_, _, _ float64) Law { return upright{rule} }
	s.Start = func(x, y, _ float64) State { return State{0, 0, x, y} }
	return s
}

// upright is a rule for z and c that stand on their side.
type upright struct{ rule escapeRule }

func (u upright) Tick(v *State) {
	z, _ := u.rule(complex(-v[1], v[0]), complex(-v[3], v[2]))
	v[0], v[1] = imag(z), -real(z)
}

func (u upright) Trace(v *State, visit func(State)) {
	u.Tick(v)
	visit(*v)
}

// densitySystems are in the order of the Buddhabrot's TYPE knob.
func densitySystems() []System {
	mandelbrot := func(z, c complex128) (complex128, complex128) { return z*z + c, c }
	return []System{
		densities("buddhabrot", DensityLeaves, -0.5, 1.35, mandelbrot),
		densities("antibuddhabrot", DensityStays, -0.5, 1.35, mandelbrot),
		densities("nebulabrot", DensityColors, -0.5, 1.35, mandelbrot),
		densities("shipbrot", DensityShip, -0.45, 1.8, func(z, c complex128) (complex128, complex128) {
			return square(complex(math.Abs(real(z)), math.Abs(imag(z)))) + c, c
		}),
	}
}

// DensityFirst is the number of the Buddhabrot's first in Systems.
var DensityFirst = systemFirst(func(s *System) bool { return s.Density != 0 })

// density is the sum behind a Chart.
type density struct {
	kind  DensityKind
	limit int
	low   [2]float64 // the map's corner at the lower left
	per   float64    // cells to 1
	mixed int        // how many sums there are, 3 in colors
	near  bool       // it walks

	sums  []uint32 // a map after another
	hits  atomic.Int64
	walks [densityWalks]densityWalk
	turns int // taken
	whole int // and how many there are to be

	// The painting: the row it is at, of how many turns, and what is brightest.
	row, block int
	painting   int
	brightest  [3]float32
	ready      bool    // these are known, for this painting
	tones      []uint8 // in colors, three a cell
}

// densityWalk is a walk among the c, from one to one near it.
type densityWalk struct {
	chance  uint64
	evenly  [2]uint64 // where it is in the even spread
	at, new densityWay
	picked  int
	times   uint32 // how often it has stayed at at
	flat    int    // the steps of z it has gone too far already
}

// densityWay is the way of a c.
type densityWay struct {
	re, im float64
	cells  []int32 // where on the map it comes by
	maps   int     // how many of the sums it is in
	// The last cells, as many as round, are a round gone so many times more.
	round, rounds int
}

func newDensity(v View) *density {
	s := SystemOf(v)
	d := &density{kind: s.Density, limit: DensityLimits[min(max(int(v.A), 0), len(DensityLimits)-1)], mixed: 1, block: densityBlock}
	if d.kind == DensityColors {
		d.mixed, d.tones = 3, make([]uint8, 3*densitySide*densitySide)
	}
	// A power's last digit is not the same on every machine.
	x, y := v.Place(-1, -1)
	d.low = [2]float64{float64(float32(x)), float64(float32(y))}
	d.per = float64(float32(densitySide / 2 / (s.Half * math.Pow(2, -v.Zoom))))
	d.whole = densityTurns
	if d.near = v.Zoom >= densityNear; d.near {
		d.whole *= densityMore
	}
	d.sums = make([]uint32, d.mixed*densitySide*densitySide)
	for i := range d.walks {
		w := &d.walks[i]
		w.chance = uint64(i+1) * 0x9e3779b97f4a7c15 //nolint:gosec // at most densityWalks
		for k := range w.evenly {
			w.evenly[k] = uint64(i) * densityEven[k] //nolint:gosec // the same
		}
	}
	return d
}

// densityEven are the steps of a spread that is more even than chance, the first
// two powers of 1 over the plastic number (M. Roberts's R2), of 2 to the 64.
var densityEven = [2]uint64{0xc13fa9a902a6328f, 0x91e10da5c79e7b1d}

// pick has w.new be the next c of the spread and says what it counts for. Of
// those of z² + c three in four are from around the set, so that there are 8 there
// for one elsewhere, and only from above, as below is the same.
func (d *density) pick(w *densityWalk) (much uint32) {
	var at [2]float64
	for k := range at {
		w.evenly[k] += densityWalks * densityEven[k]
		at[k] = float64(w.evenly[k]>>11) / (1 << 53)
	}
	if d.kind == DensityShip {
		w.new.re, w.new.im = 4*at[0]-2, 4*at[1]-2
		return 1
	}
	const wide, high = 2.75, 24.0 / 7 / 2.75
	w.picked++
	if w.picked%4 != 0 {
		w.new.re, w.new.im = float64(wide*at[0])-2, float64(high*at[1])
		return 1
	}
	w.new.re, w.new.im = 4*at[0]-2, 2*at[1]
	if w.new.re < wide-2 && w.new.im < high {
		return 1
	}
	return 8
}

// next is the next number of a walk's chance (Steele, Lea and Flood's SplitMix64).
func (w *densityWalk) next() uint64 {
	w.chance += 0x9e3779b97f4a7c15
	x := w.chance
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}

// within is a number by chance from -1 to 1.
func (w *densityWalk) within() float64 { return float64(int64(w.next())>>10) / (1 << 53) } //nolint:gosec // the sign is wanted

// cell is where on the map a place is, or -1 off it.
func (d *density) cell(across, up float64) int32 {
	// Both are over -1 for the cells from 0 on, and a cast goes to 0 from either side.
	x, y := int(float64((across-d.low[0])*d.per)+1)-1, int(float64((up-d.low[1])*d.per)+1)-1
	if uint(x) >= densitySide || uint(y) >= densitySide { //nolint:gosec // below 0 is above it too
		return -1
	}
	return int32((densitySide-1-y)*densitySide + x) //nolint:gosec // on the map
}

// follow has way be c's, with no cells if it is not one that counts, and says
// about how many steps of work that was. The products are rounded one by one, so
// that every machine has the same ones.
func (d *density) follow(way *densityWay) (work int) {
	cr, ci := way.re, way.im
	way.cells, way.maps, way.rounds, way.round = way.cells[:0], d.mixed, 0, 0
	if d.kind == DensityStays {
		return d.stay(way)
	}
	step := d.leaves(cr, ci)
	if step > d.limit {
		return d.limit / 2
	}
	r, i := 0.0, 0.0
	for range step {
		r, i = d.next(r, i, cr, ci)
		d.pass(way, r, i)
	}
	if d.mixed == 3 {
		switch {
		case step > max(d.limit/10, 2):
			way.maps = 1
		case step > max(d.limit/100, 2):
			way.maps = 2
		}
	}
	return 2 * step
}

// next is one step of the rule.
func (d *density) next(r, i, cr, ci float64) (float64, float64) {
	both := float64(2 * float64(r*i))
	if d.kind == DensityShip {
		both = math.Abs(both)
	}
	return float64(r*r) - float64(i*i) + cr, both + ci
}

// pass has way come by a place, and by its mirror image, which is that of c's.
func (d *density) pass(way *densityWay, r, i float64) {
	if at := d.cell(i, -r); at >= 0 {
		way.cells = append(way.cells, at)
	}
	if d.kind != DensityShip {
		if at := d.cell(-i, -r); at >= 0 {
			way.cells = append(way.cells, at)
		}
	}
}

// leaves is the step of a c at which it is over 2 away, or one over the limit.
func (d *density) leaves(cr, ci float64) int {
	if d.kind != DensityShip {
		// In the heart and in the disc beside it all stay.
		q := float64((cr-0.25)*(cr-0.25)) + float64(ci*ci)
		if float64(q*(q+(cr-0.25))) <= float64(0.25*float64(ci*ci)) || float64((cr+1)*(cr+1))+float64(ci*ci) <= 0.0625 {
			return d.limit + 1
		}
	}
	r, i, seenR, seenI := cr, ci, 0.0, 0.0
	for step := 1; step <= d.limit; step++ {
		rr, ii := float64(r*r), float64(i*i)
		if rr+ii > 4 {
			return step
		}
		i = float64(2 * float64(r*i))
		if d.kind == DensityShip {
			i = math.Abs(i)
		}
		r, i = rr-ii+cr, i+ci
		if step&7 != 0 {
			continue
		}
		if math.Abs(r-seenR)+math.Abs(i-seenI) < 1e-11 {
			break // it is where it was, and stays
		}
		if step&(step-1) == 0 {
			seenR, seenI = r, i
		}
	}
	return d.limit + 1
}

// stay is follow for what is to stay. Once it goes round, the round is gone once
// and counted as often as it would be.
func (d *density) stay(way *densityWay) (work int) {
	r, i, seenR, seenI, seen := 0.0, 0.0, 0.0, 0.0, 0
	near := 0.002 / d.per
	for step := 1; step <= d.limit; step++ {
		r, i = d.next(r, i, way.re, way.im)
		if float64(r*r)+float64(i*i) > 4 {
			way.cells = way.cells[:0]
			return step
		}
		d.pass(way, r, i)
		if math.Abs(r-seenR)+math.Abs(i-seenI) < near {
			from, long := len(way.cells), step-seen
			for range long {
				r, i = d.next(r, i, way.re, way.im)
				d.pass(way, r, i)
			}
			way.rounds, way.round = max(d.limit-step, 0)/long, len(way.cells)-from
			return 2 * (step + long)
		}
		if step&(step-1) == 0 {
			seenR, seenI, seen = r, i, step
		}
	}
	return 2 * d.limit
}

// turn has walk w take its next turn. It is the same on every machine, whatever
// the others do.
func (d *density) turn(w *densityWalk, alone bool) {
	steps := w.flat
	for steps < densityTurn {
		if !d.near {
			much := d.pick(w)
			steps += d.follow(&w.new) + 8
			d.count(&w.new, much, alone)
			continue
		}
		if what := w.next(); len(w.at.cells) == 0 || what%5 == 0 {
			w.new.re, w.new.im = 2*w.within(), 2*w.within()
		} else {
			// Beside the last one, by any size alike.
			beside := densityBeside / d.per / float64(uint64(1)<<(what>>8%22))
			w.new.re, w.new.im = w.at.re+float64(beside*w.within()), w.at.im+float64(beside*w.within())
		}
		steps += d.follow(&w.new) + 8
		if len(w.new.cells) == 0 {
			w.times++
			continue
		}
		d.count(&w.at, w.times, alone)
		w.at, w.new, w.times = w.new, w.at, 1
	}
	w.flat = steps - densityTurn
}

// count adds a way to the sums, so many times.
func (d *density) count(way *densityWay, each uint32, alone bool) {
	if len(way.cells) == 0 {
		return
	}
	d.hits.Add(int64(len(way.cells)))
	round := len(way.cells) - way.round
	for m := range way.maps {
		sums := d.sums[m*densitySide*densitySide:][:densitySide*densitySide]
		for i, at := range way.cells {
			much := each
			if i >= round {
				much *= uint32(way.rounds) //nolint:gosec // the limit at the most
			}
			if alone {
				sums[at] += much
			} else {
				atomic.AddUint32(&sums[at], much)
			}
		}
	}
}

// work adds to the sums for about as long as given, and at least something.
func (d *density) work(begin time.Time, long time.Duration) {
	workers := min(runtime.GOMAXPROCS(0), densityWalks)
	for d.turns < d.whole {
		first := d.turns % densityWalks
		n := min(workers, densityWalks-first)
		if n == 1 {
			d.turn(&d.walks[first], true)
		} else {
			var all sync.WaitGroup
			for i := range n {
				all.Go(func() { d.turn(&d.walks[first+i], false) })
			}
			all.Wait()
		}
		d.turns += n
		if time.Since(begin) > long {
			return
		}
	}
}

// sumWork is Work for a map of a sum: it adds to it, or paints some rows if there
// is a good part more to see.
func (c *Chart) sumWork(long time.Duration) {
	begin, d := time.Now(), c.sum
	if long < time.Second {
		long = min(long, densityFrame)
	}
	switch {
	case !c.Begun() || long > time.Second:
		for !c.done && (!c.Begun() || time.Since(begin) < long) {
			d.work(begin, long)
			for last := false; !last; {
				last = c.sumPaint()
			}
		}
	case d.ready || d.turns >= d.whole || d.turns > d.painting+d.painting/4:
		c.sumPaint()
	default:
		d.work(begin, long)
	}
}

// sumPaint paints the next rows, or sees what is brightest before the first ones,
// and reports whether they were the last. A cell is the root of its part of that.
func (c *Chart) sumPaint() (last bool) {
	d := c.sum
	const cells = densitySide * densitySide
	if !d.ready {
		d.painting = d.turns
		for m := range d.mixed {
			d.brightest[m] = densityBright(d.sums[m*cells:][:cells])
		}
		for d.block = 1; d.block < densityBlock && d.hits.Load()*int64(d.block*d.block) < densityFew*cells; {
			d.block *= 2
		}
		d.ready = true
		return false
	}
	n, to := d.block, d.row+densityRows
	if d.mixed > 1 {
		to = d.row + densityRows/2
	}
	for row := d.row; row < to; row += n {
		for col := 0; col < densitySide; col += n {
			most := float32(0)
			for m := range d.mixed {
				sum := uint64(0)
				for y := range n {
					for _, v := range d.sums[m*cells+(row+y)*densitySide+col:][:n] {
						sum += uint64(v)
					}
				}
				tone := float32(math.Sqrt(float64(min(float32(sum)/float32(n*n)/d.brightest[m], 1))))
				most = max(most, tone)
				if d.tones != nil {
					for y := range n {
						for x := range n {
							d.tones[3*((row+y)*densitySide+col+x)+m] = uint8(255 * tone)
						}
					}
				}
			}
			for y := range n {
				for x := range n {
					c.Ticks[(row+y)*densitySide+col+x] = most
				}
			}
		}
	}
	c.fresh = [2]int{min(c.fresh[0], d.row), max(c.fresh[1], to)}
	d.row = to
	if d.row < densitySide {
		return false
	}
	d.row, d.ready = 0, false
	c.Slow = 1
	c.Change++
	c.done = d.painting == d.whole
	return true
}

// densityBright is the sum that one cell in a few hundred is over.
func densityBright(sums []uint32) float32 {
	var count [8 * 33]int
	all := 0
	for i := 0; i < len(sums); i += 5 {
		if v := sums[i]; v > 0 {
			long := bits.Len32(v)
			count[8*long+int(uint64(v)<<3>>(long-1)&7)]++
			all++
		}
	}
	over := all / densityOver
	for i := len(count) - 1; i > 0; i-- {
		if over -= count[i]; over < 0 {
			return float32(math.Ldexp(1+float64(i%8)/8, i/8-1))
		}
	}
	return 1
}

// densityOver is one in how many cells is as bright as can be.
const densityOver = 400
