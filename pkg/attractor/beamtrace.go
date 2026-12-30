package attractor

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// BeamSpeed is the beam's speed at SPD 0, in half-screens a second.
const BeamSpeed = 16000

// BeamHzEveryMs is how often the circuit's frequency is measured for its
// readout: a number to be read, not followed.
const BeamHzEveryMs = 250

// BeamTrace is the beam (beampath.go) for a figure drawn off the page: the
// figure as a path, where on it the display's beam is, and the circuit Model
// Out plays.
type BeamTrace struct {
	path beamPath
	fig  Figure // the figure the path is of, its points a copy
	in   beamFrame
	w    beamWalker

	verts    []float32
	drawn    Figure
	circuits [2]BeamCircuit
	spare    int
	of       any // the frame the last circuit was measured in
	stale    bool
}

// BeamTraceable reports whether model is a figure a beam can trace: a solid, or
// a parametric figure drawn as lines.
func BeamTraceable(model string) bool { m := ModelOf(model); return m.Solid || m.Traced }

// ModelOutRound says how Model Out plays model where it has no equations: by the
// beam going round it, or by its trail as one period. drawing is whether the
// beam draws it, and beamed whether it is a BeamFigure in its beam look.
func ModelOutRound(model string, drawing, beamed bool) (beam, trail bool) {
	if ModelOf(model).Solid || drawing && BeamTraceable(model) || beamed {
		return true, false
	}
	if _, flow := dynamics.FlowFor4(model); flow || !isAttractorMode(model) {
		return false, false
	}
	return false, true
}

// FigureBeamed reports whether f is a BeamFigure in its beam look.
func FigureBeamed(f SoundFigure) bool {
	b, ok := f.(BeamFigure)
	return ok && b.beamed()
}

// Restart puts the beam back at the figure's start.
func (b *BeamTrace) Restart() { b.w = beamWalker{} }

// FigureSet makes f the figure traced: a path, or a set of lines.
func (b *BeamTrace) FigureSet(f Figure) {
	was := b.fig
	b.fig = f
	if was.Kind == f.Kind && slices.Equal(was.Points, f.Points) && slices.Equal(was.Edges, f.Edges) && slices.Equal(was.Lights, f.Lights) {
		b.fig.Points, b.fig.Edges, b.fig.Lights = was.Points, was.Edges, was.Lights
		return
	}
	b.fig.Points, b.fig.Edges, b.fig.Lights = was.Points[:0], was.Edges[:0], was.Lights[:0] // its own memory
	b.fig.Points = append(b.fig.Points, f.Points...)
	b.fig.Edges = append(b.fig.Edges, f.Edges...)
	b.fig.Lights = append(b.fig.Lights, f.Lights...)
	b.stale = true
	b.verts = b.verts[:0]
	for _, p := range f.Points {
		b.verts = append(b.verts, float32(p[0]), float32(p[1]), float32(p[2]), 0)
	}
	switch f.Kind {
	case FigurePath:
		b.path.fromStrip(b.verts, f.Lights, 0, len(f.Points))
	case FigureLines:
		b.path.fromLines(b.verts, 4, b.fig.Edges, len(b.fig.Edges))
	default:
		b.path.reset()
	}
}

// ModelFrame has the beam measured and heard in the model's own coordinates,
// reach of them from mid being full swing.
func (b *BeamTrace) ModelFrame(mid [3]float64, reach float64) {
	k := 1.0
	if reach > 0 {
		k = 1 / reach
	}
	s := beamSeen{rows: [3][3]float64{{k}, {0, k}, {0, 0, k}}, mid: mid}
	b.in = beamFrame{of: s, place: s.place}
}

// beamSeen is a view's place for a point: its rows are across, up and
// toward the viewer in half-heights, from shift.
type beamSeen struct {
	rows       [3][3]float64
	mid, shift [3]float64
	// lens is the camera's (rasterview.View), 0 for a view with no perspective.
	lens float64
}

func (s beamSeen) place(p [3]float32) (out [3]float64) {
	for i, row := range s.rows {
		for a := range 3 {
			out[i] += row[a] * (float64(p[a]) - s.mid[a])
		}
	}
	// The eye is 1/lens half-heights off, and nothing is seen from behind it.
	nearer := 1 / max(1-out[2]*s.lens, 1e-6)
	for i := range out {
		if i < 2 {
			out[i] *= nearer
		}
		out[i] += s.shift[i]
	}
	return out
}

// CameraFrame has it measured and heard as DrawFigure's picture under o shows
// it, in half-heights.
func (b *BeamTrace) CameraFrame(o DrawOptions) {
	o = o.withDefaults()
	fit := o.Fit
	if fit == nil {
		fit = b.fig.Points
	}
	s := beamSeen{rows: o.View.Rows(), mid: BoundsMid(fit), lens: o.View.Lens}
	far := 0.0
	for _, p := range fit {
		far = max(far, math.Hypot(math.Hypot(p[0]-s.mid[0], p[1]-s.mid[1]), p[2]-s.mid[2]))
	}
	if !(far > 0) {
		far = 1
	}
	half, aspect := float64(o.Height)/2, o.View.PixelAspect
	if !(aspect > 0) {
		aspect = 1
	}
	x, y, _ := o.View.PointPlace([3]float64{}, o.Width, o.Height, far)
	_, up, _ := o.View.PointPlace(s.rows[1], o.Width, o.Height, far)
	s.shift[0], s.shift[1] = (x-float64(o.Width)/2)*aspect/half, (half-y)/half
	for i := range s.rows {
		for a := range 3 {
			s.rows[i][a] *= (y - up) / half
		}
	}
	b.in = beamFrame{of: s, place: s.place}
}

// Hz is how many times a second a beam at speed goes round the figure, 0 with
// no circuit.
func (b *BeamTrace) Hz(speed float64) float64 {
	if total := b.path.length(b.in); len(b.path.pts) > 1 && total > 0 {
		return speed / total
	}
	return 0
}

// Drawn moves the beam on by dist and is what it crossed, as a figure colored and
// framed as the whole one would be. Its arrays are the next call's too.
func (b *BeamTrace) Drawn(dist float64) Figure {
	f, src := &b.drawn, &b.fig
	pts, ages, lights, colors := f.Points[:0], f.Ages[:0], f.Lights[:0], f.Colors[:0]
	*f = *src
	f.Kind, f.Edges = FigurePath, nil
	n := len(src.Points)
	put := func(v, next int, t float64, lit bool) {
		p, q := src.Points[v], src.Points[next]
		at := [3]float64{p[0] + (q[0]-p[0])*t, p[1] + (q[1]-p[1])*t, p[2] + (q[2]-p[2])*t}
		a, light, k := beamAge(src.Ages, v, n), float32(0), float32(t)
		if a1 := beamAge(src.Ages, next, n); next == v+1 || len(src.Ages) == n {
			a += (a1 - a) * k
		}
		if lit {
			light = 1
			if len(src.Lights) == n {
				light = src.Lights[v] + (src.Lights[next]-src.Lights[v])*k
			}
		}
		pts, ages, lights = append(pts, at), append(ages, a), append(lights, light)
		if len(src.Colors) == n {
			colors = append(colors, mix3(src.Colors[v], src.Colors[next], k))
		}
	}
	// The colors follow what is drawn at its farthest, so the box is in it, dark.
	for _, v := range beamBox(src.Points) {
		put(v, v, 0, false)
	}
	last := -1
	b.w.walk(&b.path, b.in, dist, func(seg int, f0, f1 float64) {
		v, next := b.path.verts[seg], b.path.verts[(seg+1)%len(b.path.verts)]
		if last != seg || f0 > 0 {
			if k := len(pts) - 1; last >= 0 {
				pts, ages, lights = append(pts, pts[k]), append(ages, ages[k]), append(lights, 0)
				if len(colors) > 0 {
					colors = append(colors, colors[k])
				}
			}
			put(v, next, f0, false)
			put(v, next, f0, true)
		}
		put(v, next, f1, true)
		last = (seg + 1) % len(b.path.pts)
	})
	f.Points, f.Ages, f.Lights, f.Colors = pts, ages, lights, colors
	return *f
}

// beamAge is vertex v's place along a trail of n, as RenderColors has it.
func beamAge(ages []float32, v, n int) float32 {
	if len(ages) == n {
		return ages[v]
	}
	return float32(v) / float32(max(n-1, 1))
}

// beamBox are the vertices that reach farthest each way.
func beamBox(pts [][3]float64) []int {
	if len(pts) == 0 {
		return nil
	}
	out := make([]int, 6)
	for i, p := range pts {
		for a := range 3 {
			if p[a] < pts[out[a]][a] {
				out[a] = i
			}
			if p[a] > pts[out[a+3]][a] {
				out[a+3] = i
			}
		}
	}
	return out
}

// Circuit is the figure as Model Out plays it, and whether it is another than
// the last call's. One is left alone until the call after the next change.
func (b *BeamTrace) Circuit() (c BeamCircuit, changed bool) {
	if !b.stale && b.of == b.in.of {
		return b.circuits[1-b.spare], false
	}
	to := &b.circuits[b.spare]
	b.spare, b.of, b.stale = 1-b.spare, b.in.of, false
	to.ends = append(to.ends[:0], b.path.measured(b.in)...)
	to.places = to.places[:0]
	for _, p := range b.path.pts {
		to.places = append(to.places, b.in.place(p))
	}
	return *to, true
}

// BeamCircuit is a figure as the beam's sound: where the beam goes, and how far
// round each stretch ends.
type BeamCircuit struct {
	places [][3]float64
	ends   []float64
}

// Sounds reports whether there is a circuit to go round.
func (c BeamCircuit) Sounds() bool { return len(c.places) > 1 }

// BeamPlace is where a sound's beam is on its circuit.
type BeamPlace struct{ w beamWalker }

// Play fills out with a beam going round c by step a sample, at level: X against
// Y keep the figure's proportions.
func (at *BeamPlace) Play(out *[3][]float32, c BeamCircuit, step, level float64) {
	n := len(c.places)
	for i := range out[0] {
		at.w.advance(c.ends, step)
		if at.w.seg >= n {
			at.w = beamWalker{}
		}
		a, b := c.places[at.w.seg], c.places[(at.w.seg+1)%n]
		for k := range out {
			v := a[k] + (b[k]-a[k])*at.w.frac
			out[k][i] = float32(min(max(v*level, -1), 1))
		}
	}
}

// TrailPlay fills out with a trail as one period of a waveform, 440 times speed
// a second, from phase on, and is the phase reached.
func TrailPlay(out *[3][]float32, trail [][3]float64, phase, speed, sampleRate float64) float64 {
	inc := 440 * speed / sampleRate
	for i := range out[0] {
		phase += inc
		phase -= math.Floor(phase)
		f := phase * float64(len(trail)-1)
		j := int(f)
		a, b, t := trail[j], trail[min(j+1, len(trail)-1)], f-float64(j)
		for k := range out {
			out[k][i] = float32(a[k] + (b[k]-a[k])*t)
		}
	}
	return phase
}
