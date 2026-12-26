package basin

import (
	"math"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// View is what a map is of, as the knobs have it: a system, its constants, the
// slice through its starting points, and the map's middle and size.
type View struct {
	System     int
	A, B       float64
	Slice      float64
	MidX, MidY float64 // in halves of the map as it opens
	Zoom       float64 // how many times over it is halved
}

// Chart is a map being made, coarse at first and then finer.
type Chart struct {
	View View
	// Side is how many points there are across and up in the end.
	Side  int
	Known *Ends
	// Ends is what the points end in, by rows from the top: a number in
	// Known.List, EndNone or EndGone. One not run yet has the nearest one's.
	Ends  []uint8
	Ticks []float32 // how long they took
	// Quick and Slow are the times the shade goes from and to.
	Quick, Slow float64
	// Change is another number whenever a point has been run.
	Change int

	step  int // how far apart the points being run now are
	next  int // the next of them, counted along the rows
	left  int // how many there are
	known int // how many ends were known when this round of them began

	asked   time.Time
	counted chartCount
	fresh   [2]int // the rows run since the painting, from and to
	painted *rasterview.Painting
	paint   chartPaint
}

// chartCount is what Count last said, and as of which change.
type chartCount struct {
	change, ends, open int
	gone               bool
}

// Span is some of the points of a Chart: every Step across and down, Count of
// them from the one numbered From, along the rows.
type Span struct{ Step, From, Count int }

// SystemOf is the system v is of.
func SystemOf(v View) *System { return &Systems[min(max(v.System, 0), len(Systems)-1)] }

// newChart is a map with side points a side, begun with first across.
func newChart(v View, known *Ends, side, first int) *Chart {
	c := &Chart{View: v, Side: side, Known: known, Ends: make([]uint8, side*side), Ticks: make([]float32, side*side)}
	for i := range c.Ends {
		c.Ends[i] = EndNone
	}
	c.fresh = [2]int{0, side}
	c.level(side / first)
	return c
}

func (c *Chart) level(step int) {
	c.step, c.next, c.left, c.known = step, 0, 0, len(c.Known.List)
	if step > 0 {
		c.left = (c.Side / step) * (c.Side / step)
	}
}

// Across is how many points a row of s has.
func (c *Chart) Across(s Span) int { return c.Side / s.Step }

// Finished reports whether every point has been run, and Begun whether there is
// a whole map, however coarse.
func (c *Chart) Finished() bool { return c.step == 0 }

// Begun is whether there is a whole map, however coarse.
func (c *Chart) Begun() bool { return c.Slow > 0 }

// Next is the next count points to run, or fewer where a round of them ends.
func (c *Chart) Next(count int) Span {
	s := Span{c.step, c.next, min(count, c.left)}
	c.next += s.Count
	c.left -= s.Count
	return s
}

// At is where in the map point i of s is.
func (c *Chart) At(s Span, i int) (x, y int) {
	across := c.Across(s)
	at := s.From + i
	return at % across * s.Step, at / across * s.Step
}

// Place is where the point at x, y of the map is in the system's own numbers.
func (v View) Place(x, y float64) (px, py float64) {
	s := SystemOf(v)
	half := s.Half * math.Pow(2, -v.Zoom)
	return s.MidX + s.Half*v.MidX + half*x, s.MidY + s.Half*v.MidY + half*y
}

// Spot is where in the map, from -1 to 1 each way, the system's place is.
func (v View) Spot(px, py float64) (x, y float64) {
	s := SystemOf(v)
	half := s.Half * math.Pow(2, -v.Zoom)
	return (px - s.MidX - s.Half*v.MidX) / half, (py - s.MidY - s.Half*v.MidY) / half
}

// Start is the state that the point at x, y of the map starts from.
func (v View) Start(x, y float64) State {
	s := SystemOf(v)
	px, py := v.Place(x, y)
	return s.Start(px, py, s.Slice.At(v.Slice))
}

// startAt is the state point x, y of the chart starts from.
func (c *Chart) startAt(x, y int) State {
	k := 2 / float64(c.Side)
	return c.View.Start((float64(x)+0.5)*k-1, 1-(float64(y)+0.5)*k)
}

// Put has the points of s end in ends after ticks, which it may change where
// one that ended in nothing shows an end that was not known.
func (c *Chart) Put(s Span, ends []uint8, ticks []float32) {
	_, first := c.At(s, 0)
	_, last := c.At(s, s.Count-1)
	c.fresh = [2]int{min(c.fresh[0], first-s.Step), max(c.fresh[1], last+s.Step)}
	begin := time.Now()
	for i := range s.Count {
		x, y := c.At(s, i)
		if ends[i] == EndNone && time.Since(begin) < putLong {
			ends[i], ticks[i] = c.Known.found(c.startAt(x, y), ticks[i])
		}
		c.fill(s.Step, x, y, ends[i], ticks[i])
	}
	c.Change++
	if c.left > 0 {
		return
	}
	if s.Step >= c.Side/shadeAcross || !c.Begun() {
		c.shadeFit(s.Step)
	}
	step := s.Step / 2
	if c.outgrown() {
		step = s.Step // again, for those that ended in what was not known yet
	}
	c.level(step)
}

// putLong is how long the points of a Put that ended in nothing are looked at.
const putLong = 4 * time.Millisecond

// outgrown reports whether an end was found since the round began and there are
// points that end in nothing, which may be that one's.
func (c *Chart) outgrown() bool {
	return len(c.Known.List) > c.known && slices.Contains(c.Ends, EndNone)
}

// Renew has the points of a finished map run again if it is outgrown: another
// map of the same system may have found an end.
func (c *Chart) Renew() {
	switch {
	case !c.Finished():
	case c.outgrown():
		c.level(1)
	default:
		c.known = len(c.Known.List)
	}
}

// shadeAcross is how many points across the shade is fitted to, no finer: it
// would change while the picture is being filled in.
const shadeAcross = 64

// shadeFit takes the shade's range from the points a step apart: from the
// quickest to the slowest but a few.
func (c *Chart) shadeFit(step int) {
	var all []float32
	for y := 0; y < c.Side; y += step {
		for x := 0; x < c.Side; x += step {
			if i := y*c.Side + x; c.Ends[i] != EndNone {
				all = append(all, c.Ticks[i])
			}
		}
	}
	c.Quick, c.Slow = 0, 1
	if len(all) > 0 {
		slices.Sort(all)
		c.Quick, c.Slow = float64(all[len(all)/50]), float64(all[len(all)-1-len(all)/50])
	}
	c.Slow = max(c.Slow, c.Quick+1)
}

// found is what a point starting at v ends in when the ends that are known say
// nothing of it.
func (e *Ends) found(v State, ticks float32) (uint8, float32) {
	for e.misses < learnMisses {
		at := v
		end, took := e.Settle(&at)
		if end != EndNone {
			return end, float32(took)
		}
		if !e.Learn(at) {
			break
		}
	}
	return EndNone, ticks
}

// ran reports whether the round before s ran the point at x, y.
func (c *Chart) ran(s Span, x, y int) bool {
	return c.Begun() && (x|y)&(2*s.Step-1) == 0 && c.Ends[y*c.Side+x] != EndNone
}

// fill has the square around x, y end as that does.
func (c *Chart) fill(step, x, y int, end uint8, ticks float32) {
	for row := max(y-step/2, 0); row < min(y+(step+1)/2, c.Side); row++ {
		from, to := row*c.Side+max(x-step/2, 0), row*c.Side+min(x+(step+1)/2, c.Side)
		for i := from; i < to; i++ {
			c.Ends[i], c.Ticks[i] = end, ticks
		}
	}
}

// Work runs points for about as long as given, and until there is a whole map.
func (c *Chart) Work(long time.Duration) {
	begin := time.Now()
	workers := runtime.GOMAXPROCS(0)
	ends, ticks := make([]uint8, 16*workers), make([]float32, 16*workers)
	for !c.Finished() {
		s := c.Next(len(ends))
		run := func(from int) {
			for i := from; i < s.Count; i += workers {
				x, y := c.At(s, i)
				if c.ran(s, x, y) {
					ends[i], ticks[i] = c.Ends[y*c.Side+x], c.Ticks[y*c.Side+x]
					continue
				}
				v := c.startAt(x, y)
				end, took := c.Known.Settle(&v)
				ends[i], ticks[i] = end, float32(took)
			}
		}
		if workers == 1 {
			run(0)
		} else {
			var all sync.WaitGroup
			for w := range workers {
				all.Go(func() { run(w) })
			}
			all.Wait()
		}
		c.Put(s, ends, ticks)
		if c.Begun() && time.Since(begin) > long {
			return
		}
	}
}

// Shade is how far between the quickest and the slowest a time is, 0 to 1.
func (c *Chart) Shade(ticks float64) float64 {
	return min(max((ticks-c.Quick)/(c.Slow-c.Quick), 0), 1)
}

// Count is how many ends are known, one more where points go away for good, and
// what share of the points has not settled.
func (c *Chart) Count() (ends int, unsettled float64) {
	n := &c.counted
	if n.change != c.Change || n.ends == 0 {
		*n = chartCount{change: c.Change, ends: 1}
		for _, end := range c.Ends {
			if end == EndNone {
				n.open++
			}
			n.gone = n.gone || end == EndGone
		}
	}
	ends = len(c.Known.List)
	if n.gone {
		ends++
	}
	return ends, float64(n.open) / float64(len(c.Ends))
}

// chartPaint is what all of the painting was made of.
type chartPaint struct {
	ends               int
	shade, quick, slow float64
}

const (
	mapLit   = 0.72 // the brightest of the map, so that a beam over it is seen
	goneLit  = 0.2  // what goes away
	noneLit  = 92.0 / 255
	shadeLit = 0.78 // how much of it all the shade takes at the most
)

// Hue is the place along the colors of end number i of Ends.List.
func (e *Ends) Hue(i int) float64 {
	return (float64(e.Order()[i]) + 0.5) / float64(len(e.List))
}

// Painting is the map as a picture, darker where a point takes long by shade, 0
// to 1.
func (c *Chart) Painting(shade float64) *rasterview.Painting {
	now := chartPaint{len(c.Known.List), shade, c.Quick, c.Slow}
	if c.painted == nil {
		c.painted = &rasterview.Painting{Wide: c.Side, Places: make([]uint8, len(c.Ends)), Lit: make([]uint8, len(c.Ends))}
		c.paint.ends = -1
	}
	if c.paint != now {
		c.paint, c.fresh = now, [2]int{0, c.Side}
	}
	from, to := max(c.fresh[0], 0), min(c.fresh[1], c.Side)
	if from >= to {
		return c.painted
	}
	c.fresh = [2]int{c.Side, 0}
	var places, bright [256]uint8
	for i := range places {
		places[i] = rasterview.PaintingGray
	}
	for i := range c.Known.List {
		places[i] = uint8(c.Known.Hue(i) * (rasterview.PaintingGray - 1))
	}
	for i := range bright {
		bright[i] = uint8(255 * mapLit * (1 - shadeLit*shade*float64(i)/255))
	}
	per := float32(255 / (c.Slow - c.Quick))
	quick := float32(c.Quick)
	for i := from * c.Side; i < to*c.Side; i++ {
		end := c.Ends[i]
		lit := uint8(noneLit * 255)
		if end != EndNone {
			lit = bright[uint8(min(max((c.Ticks[i]-quick)*per, 0), 255))]
			if end == EndGone {
				lit = uint8(float32(lit) * goneLit / mapLit)
			}
		}
		c.painted.Places[i], c.painted.Lit[i] = places[end], lit
	}
	c.painted.Changed(from, to)
	return c.painted
}

// Atlas keeps the maps of the last few views, for a Grid whose cells are at
// several settings at once and for a knob turned back.
type Atlas struct {
	// Side is how many points across the maps have in the end, and First how
	// many they begin with.
	Side, First int

	charts []*Chart // the one asked for last at the end
	known  []atlasEnds
}

type atlasEnds struct {
	of   View // with nothing in it that changes no end
	ends *Ends
}

// atlasMost is how many maps are kept, a Grid's most.
const atlasMost = 64

// Chart is the map of v, as far as it is made.
func (a *Atlas) Chart(v View) *Chart {
	now := time.Now()
	for i, c := range a.charts {
		if c.View == v {
			a.charts = append(slices.Delete(a.charts, i, i+1), c)
			c.asked = now
			return c
		}
	}
	c := newChart(v, a.ends(v), a.Side, a.First)
	c.asked = now
	for len(a.charts) >= atlasMost || len(a.charts) >= atlasIdle && now.Sub(a.charts[0].asked) > atlasLong {
		a.charts = slices.Delete(a.charts, 0, 1)
	}
	a.charts = append(a.charts, c)
	return c
}

const (
	// atlasIdle is how many maps are kept that nobody has asked for in
	// atlasLong.
	atlasIdle = 6
	atlasLong = time.Second / 2
)

// ends are those of v's system at its constants.
func (a *Atlas) ends(v View) *Ends {
	of := View{System: v.System, A: v.A, B: v.B}
	if SystemOf(v).Name == "duffing" {
		of.Slice = v.Slice // where the drive is when it is looked at
	}
	for _, k := range a.known {
		if k.of == of {
			return k.ends
		}
	}
	e := NewEnds(SystemOf(v), v.A, v.B, of.Slice)
	if len(a.known) >= atlasMost {
		a.known = slices.Delete(a.known, 0, 1)
	}
	a.known = append(a.known, atlasEnds{of, e})
	return e
}
