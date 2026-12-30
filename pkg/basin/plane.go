package basin

import (
	"math"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/fieldcode"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The Knob Map: each place is a setting of two constants of a flow or a map, and
// what the figure does there by its largest Lyapunov exponent. It is counted along
// a small difference carried beside the run by the equations' own derivatives.

// Plane is what a Knob Map is of. It is not changed once a View has it.
type Plane struct {
	// Code is the equations with a difference beside them, and Plain without.
	Code, Plain *fieldcode.Code
	// Start is where the figure starts, and Params its constants, but for the two.
	Start  State
	Params []float64
	Axes   [2]PlaneAxis
	// Step is the time of a step of the flow, 0 for a map, Rest how many go by
	// before the exponent is counted, and Count over how many it is.
	Step        float64
	Rest, Count int
	// Pose is how the figure beside the map is turned, about x, y and z in radians.
	Pose [3]float64

	system *System
}

// PlaneAxis is one side of a Plane: which of the Params, what it is called, and from
// where to where its knob goes.
type PlaneAxis struct {
	Param     int
	Name      string
	Low, High float64
}

// At is the constant at a place of the side, from -1 to 1.
func (a PlaneAxis) At(place float64) float64 { return a.Low + (a.High-a.Low)*(place+1)/2 }

// Place is where on the side a constant is.
func (a PlaneAxis) Place(at float64) float64 { return 2*(at-a.Low)/(a.High-a.Low) - 1 }

// View is the map of p, all of it.
func (p *Plane) View() View {
	if p.system == nil {
		p.system = &System{Name: "plane", Plane: p, Half: 1, Size: State{1, 1}, TickTime: 1}
	}
	return View{Of: p}
}

// The ends of a place of a Knob Map, beside EndGone, and EndNone where there is no
// such setting.
const (
	EndSettles = 253 // it comes to rest
	EndRound   = 251 // it goes round and round, exactly or nearly
	EndChaos   = 252
)

const (
	// planeBlock is how many steps are gone between two looks at the difference.
	planeBlock = 4
	// planeFar is how far from 0 a run has gone for good, squared.
	planeFar = 1e12
	// planeLeast is the least the difference shrinks to in a block.
	planeLeast = 1e-30
	// planeEdge is how much a difference must grow in all, as a logarithm, for it to
	// be chaos, and shrink for it to be a rest.
	planeEdge = 3.0
	// planeStill is how far a map at rest goes in a step, squared, for its size.
	planeStill = 1e-10
)

// Edge is the exponent beyond which a place is chaos, and below whose negative at rest.
func (p *Plane) Edge() float64 { return planeEdge / (float64(p.Count) * p.unit()) }

// unit is the time of a step.
func (p *Plane) unit() float64 {
	if p.Step == 0 {
		return 1
	}
	return p.Step
}

// blocks is how many blocks a run is.
func (p *Plane) blocks() int { return (p.Rest + p.Count + planeBlock - 1) / planeBlock }

// kind is what a place does by its exponent, and for a map by whether it is still.
func (p *Plane) kind(exponent float64, still bool) uint8 {
	switch edge := p.Edge(); {
	case exponent > edge:
		return EndChaos
	case p.Step == 0 && still, p.Step != 0 && exponent < -edge:
		return EndSettles
	}
	return EndRound
}

// planeWeight is the weight of a look at so much of the count, from 0 to 1. It
// comes up from nothing and goes back there, so that a round cut off in the middle
// weighs little: Das, Saiki, Sander and Yorke, arXiv:1601.06051.
func planeWeight(part float64) float64 {
	if part <= 0 || part >= 1 {
		return 0
	}
	return math.Exp(4 - 1/(part*(1-part)))
}

// planeRun is some places of a Plane on their way.
type planeRun struct {
	plane *Plane
	span  Span
	lanes *fieldcode.Lanes
	step  int
	sum   fieldcode.Lane
	gone  [fieldcode.Wide]bool
	none  [fieldcode.Wide]bool // there is no such setting
	all   float64              // the weights'
}

// planeApart is the difference to begin with, along no axis.
var planeApart = State{0.6, 0.5, 0.45, 0.4}

// run is the start of places x and y of the plane, each from -1 to 1.
func (p *Plane) run(x, y []float64) *planeRun {
	r := &planeRun{plane: p, lanes: fieldcode.NewLanes(p.Code, len(x))}
	for i, v := range p.Params {
		for k := range x {
			r.lanes.Params[i][k] = v
		}
	}
	for k := range x {
		r.none[k] = max(math.Abs(x[k]), math.Abs(y[k])) > 1
		r.lanes.Params[p.Axes[0].Param][k], r.lanes.Params[p.Axes[1].Param][k] = p.Axes[0].At(x[k]), p.Axes[1].At(y[k])
		for i := range r.lanes.State {
			r.lanes.State[i][k] = p.Start[i]
			if p.Code.Moves(i) {
				r.lanes.Apart[i][k] = planeApart[i]
			}
		}
	}
	return r
}

// planeLookAt is how far through the count the middle of the block up to step is.
func (p *Plane) planeLookAt(step int) float64 {
	return (float64(step-p.Rest) - planeBlock/2) / float64(p.Count)
}

// on goes one block on, and reports whether that was the last.
func (r *planeRun) on() (done bool) {
	p, l := r.plane, r.lanes
	if p.Step == 0 {
		l.Map(planeBlock)
	} else {
		l.Flow(planeBlock, p.Step)
	}
	r.step += planeBlock
	weight := planeWeight(p.planeLookAt(r.step))
	r.all += weight
	for k := range l.Count {
		v, d := 0.0, 0.0
		for i := range l.State {
			v += l.State[i][k] * l.State[i][k]
			d += l.Apart[i][k] * l.Apart[i][k]
		}
		if !(v < planeFar) || r.gone[k] {
			r.gone[k] = true
			for i := range l.State {
				l.State[i][k], l.Apart[i][k] = 0, 0
			}
			continue
		}
		long := math.Sqrt(d)
		if !(long > planeLeast) {
			long = planeLeast
			for i := range l.Apart {
				if p.Code.Moves(i) {
					l.Apart[i][k] = planeApart[i] * planeLeast
				}
			}
		}
		r.sum[k] += weight * math.Log(long)
		for i := range l.Apart {
			l.Apart[i][k] /= long
		}
	}
	return r.step >= planeBlock*p.blocks()
}

// told is what each place of a run that is done does, and its exponent.
func (r *planeRun) told() (ends []uint8, exponents []float32) {
	p, l := r.plane, r.lanes
	before := l.State
	if p.Step == 0 {
		l.Map(1)
	}
	for k := range l.Count {
		end, exponent := uint8(EndGone), 0.0
		switch {
		case r.none[k]:
			end = EndNone
		case !r.gone[k]:
			exponent = r.sum[k] / r.all / planeBlock / p.unit()
			moved, size := 0.0, 0.0
			for i := range l.State {
				moved += (l.State[i][k] - before[i][k]) * (l.State[i][k] - before[i][k])
				size += before[i][k] * before[i][k]
			}
			end = p.kind(exponent, moved < planeStill*(1+size))
		}
		ends, exponents = append(ends, end), append(exponents, float32(exponent))
	}
	return ends, exponents
}

// planeFew is the fewest places that a run has, if there are more.
const planeFew = 8

// planeStart is the run of the next places of c.
func (c *Chart) planeStart() *planeRun {
	// A coarse round is cut up smaller, for every core to have some of it.
	s := c.Next(min(max(c.Side*c.Side/runtime.GOMAXPROCS(0), planeFew), fieldcode.Wide))
	x, y := make([]float64, s.Count), make([]float64, s.Count)
	for i := range x {
		at := c.startAt(s.From + i)
		x[i], y[i] = at[0], at[1]
	}
	r := c.View.Of.run(x, y)
	r.span = s
	return r
}

// planeWork runs places for about as long as given: a run that is not done then is
// gone on with the next time.
func (c *Chart) planeWork(long time.Duration) {
	begin := time.Now()
	for !c.Finished() {
		for len(c.runs) < runtime.GOMAXPROCS(0) && c.left > 0 {
			c.runs = append(c.runs, c.planeStart())
		}
		if len(c.runs) == 0 {
			return // the rest is elsewhere
		}
		var all sync.WaitGroup
		done := make([]bool, len(c.runs))
		for i, r := range c.runs {
			work := func() {
				for !done[i] && time.Since(begin) < long {
					done[i] = r.on()
				}
			}
			if len(c.runs) == 1 {
				work()
				continue
			}
			all.Go(work)
		}
		all.Wait()
		runs := c.runs
		c.runs = nil
		for i, r := range runs {
			if !done[i] {
				c.runs = append(c.runs, r)
			}
		}
		for i, r := range runs {
			if done[i] {
				ends, exponents := r.told()
				c.Put(r.span, ends, exponents)
			}
		}
		if time.Since(begin) >= long {
			return
		}
	}
}

// planeFit has the shade and the height go from no chaos to the most there is, but
// for a few places.
func (c *Chart) planeFit() {
	var all []float32
	for i, end := range c.Ends {
		if end == EndChaos {
			all = append(all, c.Ticks[i])
		}
	}
	c.Quick, c.Slow = 0, 1
	if len(all) > 0 {
		slices.Sort(all)
		c.Slow = max(float64(all[len(all)-1-len(all)/50]), 1e-9)
	}
}

// PlaneHue is the place along the colors of what does end, wild being how much of the
// most chaos there is it has.
func PlaneHue(end uint8, wild float64) float64 {
	switch end {
	case EndSettles:
		return 0.1
	case EndRound:
		return 0.42
	}
	return 0.7 + 0.24*wild
}

// planePaint paints the points from one to before another. SHADE is how much darker
// faint chaos is, and a rest that is come to slowly.
func (c *Chart) planePaint(from, to int, shade float64) {
	p := c.painted
	for i := from; i < to; i++ {
		lit := 0.0
		switch e := float64(c.Ticks[i]); c.Ends[i] {
		case EndSettles:
			lit = planeLit * (1 - 0.4*shade*math.Exp(e/c.Slow))
		case EndRound:
			lit = planeLit * (1 - 0.25*shade)
		case EndChaos:
			wild := c.Shade(e)
			lit = planeLit * (1 - 0.5*shade*(1-math.Sqrt(wild)))
			p.Places[i] = uint8(PlaneHue(EndChaos, wild) * (rasterview.PaintingGray - 1))
			p.Lit[i] = uint8(255 * lit)
			continue
		case EndGone:
			p.Places[i], p.Lit[i] = rasterview.PaintingGray, planeGone
			continue
		default:
			p.Places[i], p.Lit[i] = rasterview.PaintingGray, 0
			continue
		}
		p.Places[i], p.Lit[i] = uint8(PlaneHue(c.Ends[i], 0)*(rasterview.PaintingGray-1)), uint8(255*lit)
	}
}

const (
	planeLit  = 0.85
	planeGone = 60 // of 255: what runs away
)

// planeAt is what the place of the map at x, y does, and its exponent, as far as the
// map is made.
func (c *Chart) planeAt(x, y float64) (end uint8, exponent float64) {
	if !(max(math.Abs(x), math.Abs(y)) <= 1) || !c.Begun() {
		return EndNone, 0
	}
	side := float64(c.Side)
	col, row := min(int((x+1)/2*side), c.Side-1), min(int((1-y)/2*side), c.Side-1)
	return c.Ends[row*c.Side+col], float64(c.Ticks[row*c.Side+col])
}

// Does is what place x, y of the plane does, each from -1 to 1, and its exponent.
func (p *Plane) Does(x, y float64) (end uint8, exponent float64) {
	r := p.run([]float64{x}, []float64{y})
	for !r.on() { //nolint:revive // it is on that does it
	}
	ends, exponents := r.told()
	return ends[0], float64(exponents[0])
}
