package attractor

import (
	"math"
	"sort"
	"strconv"
)

// The beam: a drawing as an XY display traces it.
//
// The rack draws a figure whole, every frame, which is how a raster screen
// shows one. A vector display has one beam, and the figure is wherever that
// beam has been lately: it runs round the path at its own speed, lit where
// the drawing is and blanked across the jumps between strokes, and the
// phosphor holds what it has drawn. So a longer path takes longer to go
// round at the same speed — at constant brightness, because brightness is
// speed — and the time round is the period of the sound the same beam makes
// when its deflections are listened to. The beam's speed is the pitch
// control, and the path's length is the figure's own say in it.

// beamPath is a figure as one closed circuit: segment i runs from pts[i] to
// pts[(i+1)%n] and is drawn where lit[i], blanked otherwise. The last
// segment closes the circuit and is lit only when the figure is a single
// closed stroke.
type beamPath struct {
	pts   [][3]float32
	lit   []bool
	verts []int // which vertex of the figure each point is

	ends   []float64 // as measured last, in a frame of endsOf
	endsOf any
}

// beamBlankSpeed is how many times faster than the beam the retrace crosses
// a blanked jump: fast enough that a jump costs little of the circuit, and
// still a slope rather than a step, so the sound does not click at every one.
const beamBlankSpeed = 8

// fromStrip makes p a line strip (x, y, z and the trail parameter per
// vertex, n of them from first) as a path: one stroke, closed by a blanked
// return unless it ends where it began.
//
// lights, if there are any, are how bright each vertex is: the way between two
// of 0 is a jump.
func (p *beamPath) fromStrip(v, lights []float32, first, n int) {
	const stride = 4
	p.reset()
	for i := first; i < first+n && (i+1)*stride <= len(v); i++ {
		p.pts, p.verts = append(p.pts, [3]float32{v[i*stride], v[i*stride+1], v[i*stride+2]}), append(p.verts, i)
		p.lit = append(p.lit, i+1 >= len(lights) || lights[i] > 0 || lights[i+1] > 0)
	}
	if len(p.lit) > 0 {
		last := len(p.lit) - 1
		p.lit[last] = p.pts[last] == p.pts[0]
	}
}

// fromLines makes p a set of separate segments — vertex pairs, by index when
// idx is given and in order when it is nil — chained into strokes wherever
// one segment starts at the vertex the last one ended on, and the strokes
// joined end to start by blanked jumps. Meshes list their lines in drawing
// order (a globe's rings, then its meridians), so that order is the beam's.
func (p *beamPath) fromLines(v []float32, stride int, idx []uint16, count int) {
	p.reset()
	at := func(i int) int {
		if idx != nil {
			return int(idx[i])
		}
		return i
	}
	vert := func(i int) [3]float32 {
		i = at(i)
		if (i+1)*stride > len(v) {
			return [3]float32{}
		}
		return [3]float32{v[i*stride], v[i*stride+1], v[i*stride+2]}
	}
	if idx != nil {
		count = min(count, len(idx))
	}
	for i := 0; i+1 < count; i += 2 {
		a, b := vert(i), vert(i+1)
		if n := len(p.pts); n > 0 && p.pts[n-1] == a {
			p.lit[n-1] = true
		} else {
			if n > 0 {
				p.lit[n-1] = false // the jump to this stroke
			}
			p.pts, p.verts = append(p.pts, a), append(p.verts, at(i))
			p.lit = append(p.lit, true)
		}
		p.pts, p.verts = append(p.pts, b), append(p.verts, at(i+1))
		p.lit = append(p.lit, false) // until a segment continues from it
	}
	if n := len(p.pts); n > 1 && p.pts[n-1] == p.pts[0] {
		p.lit[n-1] = true
	}
}

// reset empties p, keeping its arrays: a figure is rebuilt every frame it
// moves, and TinyGo's collector makes that much garbage visible as stutter.
func (p *beamPath) reset() {
	p.pts, p.lit, p.verts, p.ends = p.pts[:0], p.lit[:0], p.verts[:0], p.ends[:0]
}

// beamWalker is a beam's place on a path: on segment seg, at frac of the
// way along it.
type beamWalker struct {
	seg  int
	frac float64
}

// beamFrame places a point of the path in the coordinates the beam is
// measured and heard in. of is comparable, and frames of the same of measure
// every path alike.
type beamFrame struct {
	place func([3]float32) [3]float64
	of    any
}

// measured is how far round the circuit each segment ends in frame f, a
// blanked one shortened by the retrace's speed. It is worked out anew only when
// the path or the frame has changed.
func (p *beamPath) measured(f beamFrame) []float64 {
	n := len(p.pts)
	if len(p.ends) == n && p.endsOf == f.of {
		return p.ends
	}
	p.ends, p.endsOf = p.ends[:0], f.of
	if n == 0 {
		return p.ends
	}
	t, a := 0.0, f.place(p.pts[0])
	for i := range n {
		b := f.place(p.pts[(i+1)%n])
		d := math.Sqrt((b[0]-a[0])*(b[0]-a[0]) + (b[1]-a[1])*(b[1]-a[1]) + (b[2]-a[2])*(b[2]-a[2]))
		if !p.lit[i] {
			d /= beamBlankSpeed
		}
		t += d
		p.ends = append(p.ends, t)
		a = b
	}
	return p.ends
}

// segSpan is where segment i begins and ends, of the ends measured.
func segSpan(ends []float64, i int) (from, to float64) {
	if i > 0 {
		from = ends[i-1]
	}
	return from, ends[i]
}

// length is the time round the circuit, as a distance at the beam's speed.
func (p *beamPath) length(f beamFrame) float64 {
	if len(p.pts) == 0 {
		return 0
	}
	return p.measured(f)[len(p.pts)-1]
}

// walk moves w dist along p, measured in frame f, calling visit with each
// lit stretch it crosses as two points of the path and their fractions of
// the way along their segment. A walk of a whole circuit or more draws the
// whole figure once.
func (w *beamWalker) walk(p *beamPath, f beamFrame, dist float64, visit func(seg int, f0, f1 float64)) {
	n, total := len(p.pts), p.length(f)
	if n < 2 || !(dist > 0) || !(total > 0) {
		return
	}
	if w.seg >= n {
		w.seg, w.frac = 0, 0
	}
	if dist >= total {
		for i := range n {
			if p.lit[i] {
				visit(i, 0, 1)
			}
		}
		dist = math.Mod(dist, total)
	}
	from := *w
	w.advance(p.ends, dist)
	// What it crossed, each segment at most once but the one it began on.
	for range n + 1 {
		last := from.seg == w.seg && from.frac <= w.frac
		to := 1.0
		if last {
			to = w.frac
		}
		if p.lit[from.seg] && from.frac < to {
			visit(from.seg, from.frac, to)
		}
		if last {
			return
		}
		from.seg, from.frac = (from.seg+1)%n, 0
	}
}

// advance is walk with nothing drawn, round a path whose segments end at ends, for
// the sound, which moves the beam a sample at a time: however many segments that
// passes, it costs about the same.
func (w *beamWalker) advance(ends []float64, dist float64) {
	n := len(ends)
	if n < 2 || !(dist > 0) || !(ends[n-1] > 0) {
		return
	}
	if w.seg >= n {
		w.seg, w.frac = 0, 0
	}
	from, to := segSpan(ends, w.seg)
	total := ends[n-1]
	at, first := from+w.frac*(to-from)+math.Mod(dist, total), w.seg
	if at >= total {
		at, first = at-total, 0
	}
	w.seg = first + sort.Search(n-first, func(i int) bool { return ends[first+i] > at })
	if w.seg >= n { // all but there, by the rounding
		w.seg, w.frac = 0, 0
		return
	}
	from, to = segSpan(ends, w.seg)
	w.frac = max(at-from, 0) / (to - from)
}

// at is where the beam is, in frame f.
func (w *beamWalker) at(p *beamPath, f beamFrame) [3]float64 {
	n := len(p.pts)
	if n == 0 {
		return [3]float64{}
	}
	if w.seg >= n {
		w.seg, w.frac = 0, 0
	}
	a, b := f.place(p.pts[w.seg]), f.place(p.pts[(w.seg+1)%n])
	t := w.frac
	return [3]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

// beamHzText is a circuit frequency as its readout (a full display, eight
// characters) shows it: four significant figures up to 9999, whole hertz
// above, and "--" when there is no circuit to measure.
func beamHzText(hz float64) string {
	switch {
	case !(hz > 0) || math.IsInf(hz, 0):
		return "--"
	case hz < 10:
		return strconv.FormatFloat(hz, 'f', 3, 64)
	case hz < 100:
		return strconv.FormatFloat(hz, 'f', 2, 64)
	case hz < 1000:
		return strconv.FormatFloat(hz, 'f', 1, 64)
	case hz < 1e7:
		return strconv.FormatFloat(hz, 'f', 0, 64)
	}
	return ">9999999"
}

// beamHzShort is it in a half display: two or three figures, and thousands with a k.
func beamHzShort(hz float64) string {
	switch {
	case !(hz > 0) || math.IsInf(hz, 0):
		return "--"
	case hz < 9.995:
		return strconv.FormatFloat(hz, 'f', 2, 64)
	case hz < 99.95:
		return strconv.FormatFloat(hz, 'f', 1, 64)
	case hz < 9999.5:
		return strconv.FormatFloat(hz, 'f', 0, 64)
	case hz < 999.5e3:
		return strconv.FormatFloat(hz/1000, 'f', 0, 64) + "k"
	}
	return ">1M"
}

// beamHzShortFrom is with how many readouts of a figure the line has room for no more
// than a half display.
const beamHzShortFrom = 3

// BeamHzSays is how long the frequency's display is beside that many readouts of a
// figure, and what writes it.
func BeamHzSays(readouts int) (chars int, says func(hz float64) string) {
	if readouts >= beamHzShortFrom {
		return dispHalfChars, beamHzShort
	}
	return dispFullChars, beamHzText
}
