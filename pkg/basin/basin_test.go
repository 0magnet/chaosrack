package basin

import (
	"math"
	"math/rand"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// mapped is a finished map of v and its ends, side points across.
func mapped(v View, side int) *Chart {
	system := SystemOf(v)
	known := NewEnds(system, v.A, v.B, v.Slice)
	known.Seed(v, time.Hour)
	c := newChart(v, known, side, side/8)
	for !c.Finished() {
		c.Work(time.Hour)
	}
	return c
}

func systemAt(name string) int {
	return slices.IndexFunc(Systems, func(s System) bool { return s.Name == name })
}

// The ends of each system at its published constants are those the sources have:
// how many, of what kind and with how many places.
func TestEndsAreThoseOfTheSources(t *testing.T) {
	for name, want := range map[string]struct {
		kinds []EndKind
		sizes []int
		gone  bool
		open  float64
	}{
		"magnets": {[]EndKind{EndRest, EndRest, EndRest}, []int{1, 1, 1}, false, 0.001},
		"newton":  {[]EndKind{EndRest, EndRest, EndRest}, []int{1, 1, 1}, false, 0.001},
		"duffing": {[]EndKind{EndRest, EndRest, EndRest, EndRest}, []int{1, 1, 1, 1}, false, 0.001},
		"henon":   {[]EndKind{EndRest, EndCycle, EndCycle}, []int{1, 3, 9}, true, 0.001},
		"leipnik": {[]EndKind{EndSet, EndSet}, nil, false, 0.02},
		"lorenz":  {[]EndKind{EndRest, EndRest, EndSet}, nil, false, 0.01},
	} {
		c := mapped(View{System: systemAt(name)}, 64)
		var kinds []EndKind
		var sizes []int
		for _, end := range c.Known.List {
			kinds = append(kinds, end.Kind)
			sizes = append(sizes, len(end.Places))
		}
		slices.Sort(kinds)
		slices.Sort(sizes)
		if !slices.Equal(kinds, want.kinds) || want.sizes != nil && !slices.Equal(sizes, want.sizes) {
			t.Errorf("%s ends in kinds %v of %v places, not %v of %v", name, kinds, sizes, want.kinds, want.sizes)
		}
		count, open := c.Count()
		if want.gone != (count == len(kinds)+1) || open > want.open {
			t.Errorf("%s: %d ends counted and %.4f open", name, count, open)
		}
	}
}

// Each root of 1 is found, and each is where algebra has it.
func TestNewtonFindsEveryRoot(t *testing.T) {
	for power := 2; power <= 8; power++ {
		v := View{System: systemAt("newton"), A: float64(power-3) / 5}
		if power < 3 {
			v.A = float64(power - 3)
		}
		c := mapped(v, 64)
		if len(c.Known.List) != power {
			t.Errorf("power %d: %d roots", power, len(c.Known.List))
		}
		for _, end := range c.Known.List {
			p := end.Places[0]
			turns := math.Atan2(p[1], p[0]) / (2 * math.Pi) * float64(power)
			if math.Abs(math.Hypot(p[0], p[1])-1) > 1e-6 || math.Abs(turns-math.Round(turns)) > 1e-6 {
				t.Errorf("power %d: %v is no root", power, p)
			}
		}
	}
}

// A system looks the same after a turn, and so does where its points end.
func TestMapsHaveTheirSystemsSymmetry(t *testing.T) {
	for _, c := range []struct {
		name  string
		a     float64
		slice float64
		turns int
		least float64
	}{
		{"magnets", 0, 0, 3, 0.98}, {"magnets", 0, 0.4, 3, 0.97},
		{"newton", 0, 0, 3, 0.99}, {"newton", 0.4, 0, 5, 0.99}, {"newton", 1, 0, 8, 0.98},
		{"lorenz", 0, 0, 2, 1}, {"leipnik", 0, 0.3, 2, 1},
	} {
		v := View{System: systemAt(c.name), A: c.a, Slice: c.slice}
		known := mapped(v, 32).Known
		sin, cos := math.Sincos(2 * math.Pi / float64(c.turns))
		if c.turns == 2 {
			sin, cos = 0, -1
		}
		turned := func(p State) State {
			q := State{p[0]*cos - p[1]*sin, p[0]*sin + p[1]*cos, p[2], p[3]}
			if SystemOf(v).Size[3] > 0 {
				q[2], q[3] = p[2]*cos-p[3]*sin, p[2]*sin+p[3]*cos
			}
			return q
		}
		// What each end becomes.
		becomes := map[uint8]uint8{EndNone: EndNone, EndGone: EndGone}
		for i, end := range known.List {
			p := turned(end.Places[0])
			becomes[uint8(i)], _ = known.Settle(&p)
			if c.turns > 2 && becomes[uint8(i)] == uint8(i) {
				t.Errorf("%s: end %d is its own neighbor", c.name, i)
			}
		}
		random := rand.New(rand.NewSource(1)) //nolint:gosec // the same points every time
		same, count := 0, 400
		for range count {
			p := v.Start(2*random.Float64()-1, 2*random.Float64()-1)
			q := turned(p)
			a, _ := known.Settle(&p)
			b, _ := known.Settle(&q)
			if becomes[a] == b {
				same++
			}
		}
		if part := float64(same) / float64(count); part < c.least {
			t.Errorf("%s: %.3f of the points end as their turned ones do, not %v", c.name, part, c.least)
		}
	}
}

// testField is a flow written out again, from the sources and not from the laws.
func testField(name string, a, b float64) func(at float64, v State) State {
	switch name {
	case "magnets":
		return func(_ float64, v State) (d State) {
			d = State{v[2], v[3], -0.25*v[0] - b*v[2], -0.25*v[1] - b*v[3]}
			for k := range 3 {
				sin, cos := math.Sincos(2 * math.Pi * float64(k) / 3)
				x, y := cos/math.Sqrt(3)-v[0], sin/math.Sqrt(3)-v[1]
				far := math.Pow(x*x+y*y+a*a, 1.5)
				d[2] += x / far
				d[3] += y / far
			}
			return d
		}
	case "duffing":
		return func(at float64, v State) State {
			return State{v[1], -b*v[1] + v[0] - v[0]*v[0]*v[0] + a*math.Cos(1.15*at)}
		}
	case "leipnik":
		return func(_ float64, v State) State {
			dx, dy, dz := dynamics.NlDeriv(v[0], v[1], v[2])
			return State{dx, dy, dz}
		}
	}
	return func(_ float64, v State) State {
		return State{10 * (v[1] - v[0]), v[0]*(a-v[2]) - v[1], v[0]*v[1] - b*v[2]}
	}
}

// finer runs v for a tick in fours of the law's steps.
func finer(f func(float64, State) State, v State, at, tick float64, steps int) State {
	h := tick / float64(steps)
	to := func(v, d State, h float64) State {
		for i := range v {
			v[i] += h * d[i]
		}
		return v
	}
	for i := range steps {
		now := at + float64(i)*h
		a := f(now, v)
		b := f(now+h/2, to(v, a, h/2))
		c := f(now+h/2, to(v, b, h/2))
		d := f(now+h, to(v, c, h))
		for k := range v {
			v[k] += h / 6 * (a[k] + 2*b[k] + 2*c[k] + d[k])
		}
	}
	return v
}

// Points away from the borders end where a four times finer integration of the
// equations, written out again, has them end.
func TestEndsAreThoseOfAFinerStep(t *testing.T) {
	for name, steps := range map[string]int{"magnets": 8, "duffing": 192, "leipnik": 8, "lorenz": 20} {
		v := View{System: systemAt(name), Slice: 0.2}
		if name == "duffing" {
			v.Slice = 0
		}
		system := SystemOf(v)
		known := mapped(v, 32).Known
		f := testField(name, system.A.At(v.A), system.B.At(v.B))
		random := rand.New(rand.NewSource(2)) //nolint:gosec // the same points every time
		same, count := 0, 0
		for range 600 {
			if count == 60 {
				break
			}
			x, y := 2*random.Float64()-1, 2*random.Float64()-1
			p := v.Start(x, y)
			end, took := known.Settle(&p)
			if end == EndNone {
				continue
			}
			inside := true
			for _, off := range [4][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				q := v.Start(x+0.002*off[0], y+0.002*off[1])
				near, _ := known.Settle(&q)
				inside = inside && near == end
			}
			if !inside {
				continue
			}
			count++
			q := v.Start(x, y)
			for tick := range int(took) + 2 {
				q = finer(f, q, float64(tick)*system.TickTime, system.TickTime, steps)
			}
			if at, _ := known.Settle(&q); at == end {
				same++
			}
		}
		if count < 30 || float64(same) < 0.95*float64(count) {
			t.Errorf("%s: %d of %d points end the same with a finer step", name, same, count)
		}
	}
}

// Work, coarse first and in pieces, comes to what running each point does.
func TestWorkIsEveryPointRun(t *testing.T) {
	for i := range Systems {
		if Systems[i].Density != 0 {
			continue // its points are not run one by one
		}
		v := View{System: i, Slice: 0.1, MidX: 0.1, Zoom: 0.5}
		c := newChart(v, NewEnds(&Systems[i], 0, 0, v.Slice), 64, 8)
		c.Work(0)
		if !c.Begun() {
			t.Errorf("%s: no whole map at once", Systems[i].Name)
		}
		for !c.Finished() {
			c.Work(0)
		}
		for k := range c.Ends {
			p := c.startAt(k)
			if end, took := c.Known.Settle(&p); end != c.Ends[k] || end != EndNone && math.Abs(took-float64(c.Ticks[k])) > 1 {
				t.Errorf("%s: point %d ends in %d after %v, not %d after %v", Systems[i].Name, k, end, took, c.Ends[k], c.Ticks[k])
				break
			}
		}
	}
}

// Points that are given too little time are counted as not settled, and gray.
func TestUnsettledPointsAreSaidToBe(t *testing.T) {
	short := Systems[0]
	short.Ticks = 3
	known := NewEnds(&short, 0, 0, 0)
	known.misses = learnMisses // looks for no ends
	c := newChart(View{}, known, 32, 8)
	for !c.Finished() {
		c.Work(time.Hour)
	}
	ends, open := c.Count()
	if ends != 0 || open != 1 {
		t.Errorf("%d ends and %v open with no time to settle", ends, open)
	}
	for _, place := range c.Painting(0.5).Places {
		if place != rasterview.PaintingGray {
			t.Fatalf("a point that has not settled has color %d", place)
		}
	}
}

// The way of a point ends where the map says that it does, for as long.
func TestWayGoesWhereTheMapSays(t *testing.T) {
	for i := range DensityFirst {
		e := NewExplorer()
		e.Atlas = Atlas{Side: 32, First: 8}
		e.View.System = i
		e.Finish()
		c := e.Chart()
		for k := 5; k < len(c.Ends); k += 211 {
			x, y := k%c.Side, k/c.Side
			e.X, e.Y = (float64(x)+0.5)*2/float64(c.Side)-1, 1-(float64(y)+0.5)*2/float64(c.Side)
			end, took := e.End()
			if want := float64(c.Ticks[k]) * Systems[i].TickTime; end != c.Ends[k] || end != EndNone && math.Abs(took-want) > 1e-3*want+1e-6 {
				t.Errorf("%s at %.2f, %.2f: the way ends in %d after %v, the map has %d after %v", Systems[i].Name, e.X, e.Y, end, took, c.Ends[k], want)
			}
		}
	}
}

// Under finds the point that was drawn, on the flat map and on the hills.
func TestUnderIsWhereThePointIs(t *testing.T) {
	sin, cos := math.Sincos(0.6)
	see := func(p [3]float64) (x, y, near float64) { // from above the front, far off
		x, y = 100+30*p[0], 100-30*(cos*p[1]-sin*p[2])
		return float64(float32(x)), float64(float32(y)), sin*p[1] + cos*p[2]
	}
	e := NewExplorer()
	e.Atlas = Atlas{Side: 64, First: 8}
	e.View.System = systemAt("newton")
	e.Finish()
	for _, solid := range []bool{false, true} {
		e.Solid = solid
		for _, at := range [][2]float64{{0.3, 0.7}, {-0.6, 0.6}, {0.8, -0.1}, {0.3, -0.8}, {-0.5, -0.7}} {
			level := 0.0
			if solid {
				level = e.shown.near((at[0]+1)/2, (at[1]+1)/2, 1.0/terrainAcross)
			}
			sx, sy, near := see(e.lift(at[0], at[1], level))
			x, y, found := e.Under(see, sx, sy)
			if solid { // or a hill before it, that is nearer
				if _, _, nearer := see(e.lift(x, y, e.shown.near((x+1)/2, (y+1)/2, 1.0/terrainAcross))); nearer > near+0.05 {
					continue
				}
			}
			if !found || math.Hypot(x-at[0], y-at[1]) > 0.05 {
				t.Errorf("solid %v: %v is found at %.3f, %.3f (%v)", solid, at, x, y, found)
			}
		}
	}
}

// One place is silent, and a pattern that goes round is not.
func TestOnlyMotionSounds(t *testing.T) {
	for _, c := range []struct {
		name  string
		last  bool
		sound bool
	}{{"magnets", false, true}, {"magnets", true, false}, {"newton", true, false}, {"lorenz", true, true}, {"duffing", true, true}, {"leipnik", true, true}} {
		e := NewExplorer()
		e.Atlas = Atlas{Side: 32, First: 8}
		e.View.System, e.Last = systemAt(c.name), c.last
		e.Finish()
		if got := len(e.Cycle().Places) > 0; got != c.sound {
			t.Errorf("%s, last %v: sounds %v", c.name, c.last, got)
		}
	}
}

// The starts exactly on a line between two roots stay on it by their symmetry,
// and that is no end: what is beside the line leaves it.
func TestABorderIsNoEnd(t *testing.T) {
	v := View{System: systemAt("newton"), A: 0.2}
	known := NewEnds(SystemOf(v), v.A, 0, 0)
	if known.Learn(State{0.7, 0.7}) {
		t.Errorf("the diagonal is taken for an end: %d places", len(known.List[0].Places))
	}
}

// BenchmarkPointTurned is a frame in which the point has moved.
func BenchmarkPointTurned(b *testing.B) {
	for i := range Systems {
		b.Run(Systems[i].Name, func(b *testing.B) {
			e := NewExplorer()
			e.View.System = i
			e.Finish()
			var path beampath.Path
			for n := 0; b.Loop(); n++ {
				e.X = float64(n%800)/500 - 0.8
				e.Advance(1.0 / 60)
				e.Beam(&path)
				e.Surface()
				e.Cycle()
			}
		})
	}
}

// While a knob goes on turning, the map shown is of a moment ago and not of
// before, though each is only ready some frames after it was asked for.
func TestATurningKnobShowsMaps(t *testing.T) {
	e := NewExplorer()
	e.Atlas = Atlas{Side: 32, First: 32}
	e.View.System = systemAt("newton")
	var asked []*Chart
	e.Settler = func(c *Chart) bool { // three frames late
		asked = append(asked, c)
		if n := len(asked) - 3; n >= 0 && !asked[n].Finished() {
			asked[n].Work(time.Hour)
		}
		return true
	}
	for i := range 40 {
		e.View.MidX = float64(i) / 100
		e.Advance(1.0 / 60)
		if late := e.View.MidX - e.Chart().View.MidX; i > 5 && late > 0.05 {
			t.Fatalf("frame %d shows the map of %.0f frames ago", i, late*100)
		}
	}
}
