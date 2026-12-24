package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/analysis"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// How large each figure that runs on gets, worked out before it is drawn, so
// that its opening view is framed once and holds.

// openingRunLength is how many times longer than a default trace a flow is run
// to see how far it goes: some excursions are rare.
const openingRunLength = 4

// OpeningRun is a run of flow mode at its constants now, nil for another
// model. pause is dynamics.TrajectoryOptions'.
func OpeningRun(mode string, pause func()) [][3]float64 {
	if !dynamics.HasFlow(mode) {
		return nil
	}
	o := dynamics.DefaultTrajectory()
	o.Free, o.Pause = true, pause
	sys, ok := dynamics.FlowFor4(mode)
	if ok && sys.Settle > 0 {
		o.Transient, o.Duration = sys.Settle, sys.Settle/2
	}
	if !ok || !sys.Interpreted {
		o.Duration *= openingRunLength
		o.MaxPoints *= openingRunLength
	}
	return dynamics.Trajectory(mode, o)
}

// openingLooks is about how many products outermost takes.
const openingLooks = 4_000_000

// outermost are the points of a figure that lie farthest out, looked at from
// all sides: a view that holds them holds the figure.
func outermost(points [][3]float64) [][3]float64 {
	sides := min(max(openingLooks/max(len(points), 1), 40), 400)
	if len(points) <= sides {
		return points
	}
	looks := [][3]float64{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	for i := range sides {
		// Evenly round a ball, by the golden angle.
		z := 1 - (2*float64(i)+1)/float64(sides)
		r, turn := math.Sqrt(1-z*z), float64(i)*math.Pi*(3-math.Sqrt(5))
		looks = append(looks, [3]float64{r * math.Cos(turn), r * math.Sin(turn), z})
	}
	out := make([][3]float64, 0, len(looks))
	for _, d := range looks {
		far, at := math.Inf(-1), 0
		for i, p := range points {
			if v := p[0]*d[0] + p[1]*d[1] + p[2]*d[2]; v > far {
				far, at = v, i
			}
		}
		out = append(out, points[at])
	}
	return out
}

// NewOpeningWhole is the frame of a figure whose reach is known: points are
// all the places it goes.
func NewOpeningWhole(points [][3]float64) *OpeningFrame {
	f := &OpeningFrame{}
	if len(points) == 0 {
		return f
	}
	f.Reached = outermost(points)
	f.box()
	for a := range 3 {
		f.low[a], f.high[a] = math.Inf(-1), math.Inf(1)
	}
	return f
}

// Reach is everywhere the beam goes as its phases drift. With KEYS on, whose
// chord can be any, it is the whole cube.
func (l *LissajousBeam) Reach(keys bool) [][3]float64 {
	if keys {
		var cube [][3]float64
		for i := range 8 {
			cube = append(cube, [3]float64{float64(2*(i&1) - 1), float64(i&2 - 1), float64(i&4/2 - 1)})
		}
		return cube
	}
	const phases, steps = 64, 600
	beam := LissajousBeam{a: l.a, b: l.b, c: l.c}
	out := make([][3]float64, 0, phases*steps)
	for k := range phases {
		// Z's phase goes at half the pace of X's.
		beam.phase = 4 * math.Pi * float32(k) / phases
		for i := range steps {
			x, y, z := beam.At(i, steps)
			out = append(out, [3]float64{float64(x), float64(y), float64(z)})
		}
	}
	return out
}

// Reach is everywhere the trace goes as B, C and D slip against A. A source in
// an oscillator's place is taken for the oscillator: it is scaled to the same
// swing.
func (g *GraphicArtist) Reach() [][3]float64 {
	const phases, steps = 8, 512
	of := *g
	of.phase, of.feeds = 0, GraphicArtistFeeds{}
	of.rcIn, of.rcLead, of.rcLag = nil, nil, nil
	for _, w := range []*float32{&of.waveA, &of.waveB, &of.waveC, &of.waveD} {
		if *w >= float32(len(gaWaveInternal))-0.5 {
			*w = 0
		}
	}
	slips := [3]bool{g.slipB != 0 || !g.synced(1), g.slipC != 0 || !g.synced(2), g.slipD != 0 || !g.synced(3)}
	var out [][3]float64
	for k := range phases * phases * phases {
		at, seen := [3]int{k % phases, k / phases % phases, k / phases / phases}, false
		for i, slipping := range slips {
			if slipping {
				of.drift[i] = 2 * math.Pi * float64(at[i]) / phases
			} else {
				seen = seen || at[i] > 0
			}
		}
		if seen {
			continue
		}
		of.Trace(steps, func(_ int, x, y, z float64) { out = append(out, [3]float64{x, y, z}) })
	}
	return out
}

const (
	// sectReachSteps is how many steps ahead of its picture a section is
	// looked at.
	sectReachSteps = 250_000
	// sectReachRoom is room for the crossings still to come, a share of it.
	sectReachRoom = 0.05
)

// Reach is where the section of mode goes, as the view knob shows it.
func (p *PoincareSection) Reach(mode string) (out [][3]float64) {
	sys, ok := dynamics.FlowFor4(mode)
	if !ok || !(sys.Dt() > 0) {
		return nil
	}
	of := *p
	of.log = analysis.PoincareLog{}
	of.log.Reset(sectCap)
	steps := sectReachSteps
	if sys.Interpreted {
		steps /= 10
	}
	of.advance(mode, sys, sys.Dt(), steps)
	of.Points(p.View(), math.MaxInt32, func(x, y, z, _ float32) {
		out = append(out, [3]float64{float64(x), float64(y), float64(z)})
	})
	if len(out) == 0 {
		return nil
	}
	mid := BoundsMid(out)
	for i := range out {
		for a := range 3 {
			out[i][a] += (out[i][a] - mid[a]) * sectReachRoom
		}
	}
	return out
}

// Seeds counts the times the section was begun.
func (p *PoincareSection) Seeds() int { return p.seeds }

// Iterates looked at to see how large a map gets: a typed one's are slower.
const (
	openingMapIterates = 100_000
	openingMapTyped    = 20_000
)

// OpeningMapWhole is how many iterates of map mode show how large it gets, when
// a cloud of trail points is drawn.
func OpeningMapWhole(mode string, trail int) int {
	if m, _ := dynamics.MapFor(mode); m.Wanders {
		return max(trail, 2)
	}
	if mode == dynamics.CustomKey {
		return openingMapTyped
	}
	return openingMapIterates
}

// NewOpeningMap is the frame of map mode at its constants now, shown as a cloud
// of trail points.
func NewOpeningMap(mode string, trail int) *OpeningFrame {
	return NewOpeningWhole(dynamics.MapPoints(mode, OpeningMapWhole(mode, trail)))
}
