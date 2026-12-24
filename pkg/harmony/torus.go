package harmony

import (
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Torus is the notes of an octave on a torus, where the notes that sound well
// together are neighbors: a step round the ring is a minor third, a step round
// the tube a major third, and the diagonal of the two a fifth. It is the
// Tonnetz (Leonhard Euler, Tentamen novae theoriae musicae, 1739), closed on
// itself since four minor thirds and three major ones are each an octave. The
// 24 triangles are the 12 major and the 12 minor chords, one kind pointing one
// way and the other the other.
type Torus struct {
	Listener *Listener
	Path     float64       // how many chords the path goes back
	Follow   float64       // how far the torus turns to face its chord, 0 to 1
	Fat      float64       // the tube's radius, for a ring of 1
	Names    bool          // the notes' names are on them
	Beamed   bool          // drawn by Beam, whose notes are dots
	View     beampath.View // the side it is seen from, for its names (beam.go)
	Keyed    KeyChord      // the chord helper (chord.go)

	turn   [2]float64 // how far it has turned, in steps round the ring and tube
	names  beampath.Labels
	stops  [][2]float64 // the chords' middles, the newest last, in steps
	grown  float64      // how much of the way to the newest the path has gone
	verts  []float32
	faces  []uint16
	pic    *image.RGBA
	fading float64 // how much of the path is left, in silence
	stood  float64 // seconds since the newest stop

	last      Triad // the last chord heard that is a triangle
	lastKnown bool

	outline   [][3]float64 // Outline's, for a tube outlineOf wide
	outlineOf float64
	dotted    bool // it is that of the Beamed

	painted   [tilePath + 1]int // how lit each tile was painted, in paintSteps, plus 1
	named     [Classes]int      // the same for each name's disc
	picChange int
}

// paintSteps is how finely a tile's light is painted: a tile is painted again
// only when its step changes.
const paintSteps = 64

// stepped is level rounded to a step, and which.
func stepped(level float64) (float64, int) {
	k := math.Round(min(max(level, 0), 1) * paintSteps)
	return k / paintSteps, int(k)
}

// The steps round the ring and round the tube, and how many edges and
// triangles they make.
const (
	ringSteps = 4
	tubeSteps = 3
	stopsMax  = 32

	followTime = 0.3 // seconds the torus takes to turn to a chord
	pathTime   = 0.2 // seconds the path takes to reach one
	fadeTime   = 6.0 // seconds of silence the path lasts

	passingTime = 0.4 // seconds under which a chord was only passed through
	torusTilt   = 0.55

	knobRadius = 0.16 // a note's disc, for a ring of 1
	knobSwell  = 0.07 // how much larger it is while it sounds
	knobLift   = 0.03 // how far off the tube it is
)

// The torus's picture: a column a note, an edge and a triangle, each a small
// tile (tileAt).
const (
	tile      = 16
	tilesWide = 16
	tilesHigh = 6
	tileEdges = Classes
	tileFaces = tileEdges + 3*Classes
	tilePath  = tileFaces + 2*Classes

	picWide = namesWide * nameSide
	picHigh = tilesHigh*tile + namesHigh
)

// NewTorus is a Torus that has heard nothing.
func NewTorus() *Torus {
	return &Torus{Listener: NewListener(), Path: 6, Fat: 0.52}
}

// placeOf is note p's place in steps: up a minor third is a step back round the
// ring, and up a major third a step on round the tube.
func placeOf(p int) [2]float64 { return [2]float64{float64(p % ringSteps), float64(p % tubeSteps)} }

// nearest is place moved by whole turns to where it is nearest to.
func nearest(place, to [2]float64) [2]float64 {
	place[0] -= ringSteps * math.Round((place[0]-to[0])/ringSteps)
	place[1] -= tubeSteps * math.Round((place[1]-to[1])/tubeSteps)
	return place
}

// middle is the middle of the notes sounding, by how much they do, near to.
// False when they are all round the tube or the ring and have none.
func (t *Torus) middle(to [2]float64) ([2]float64, bool) {
	var x, y [2]float64
	sum := 0.0
	for p, l := range t.Listener.Level {
		if !t.Listener.chord[p] {
			continue
		}
		at := placeOf(p)
		for a, steps := range [2]float64{ringSteps, tubeSteps} {
			s, c := math.Sincos(2 * math.Pi * at[a] / steps)
			x[a] += l * c
			y[a] += l * s
		}
		sum += l
	}
	if sum == 0 {
		return to, false
	}
	out, found := to, false
	for a, steps := range [2]float64{ringSteps, tubeSteps} {
		if math.Hypot(x[a], y[a]) > 0.15*sum {
			out[a], found = math.Atan2(y[a], x[a])/(2*math.Pi)*steps, true
		}
	}
	return nearest(out, to), found
}

// Advance moves the torus on dt seconds.
func (t *Torus) Advance(dt float64) {
	if dt <= 0 {
		return
	}
	settled := t.Listener.Advance(dt)
	if settled {
		t.follow()
	}
	last := t.turn
	if n := len(t.stops); n > 0 {
		last = t.stops[n-1]
	}
	middle, found := t.middle(last)
	if settled && found {
		if t.fading <= 0 {
			t.stops = t.stops[:0]
		}
		if n := len(t.stops); n > 0 && t.Listener.passed(t.stood) {
			t.stops = t.stops[:n-1] // half a chord, on the way to this one
			if n > 1 {
				last = t.stops[n-2]
			}
		}
		t.stood = 0
		if n := len(t.stops); n == 0 || math.Hypot(middle[0]-last[0], middle[1]-last[1]) > 0.1 {
			if n == stopsMax {
				t.stops = t.stops[:copy(t.stops, t.stops[1:])]
			}
			t.stops, t.grown = append(t.stops, middle), 0
		}
		t.fading = 1
	}
	t.stood += dt
	if t.Listener.chord == ([Classes]bool{}) {
		t.fading = max(t.fading-dt/fadeTime, 0)
	}
	t.grown += (1 - t.grown) * (1 - math.Exp(-dt/pathTime))
	if n := len(t.stops); n > 0 {
		to := t.stops[n-1]
		ease := (1 - math.Exp(-dt/followTime)) * min(max(t.Follow, 0), 1)
		for a := range t.turn {
			t.turn[a] += (to[a] - t.turn[a]) * ease
		}
	}
	if t.Follow <= 0 {
		t.turn[0] += (math.Round(t.turn[0]/ringSteps)*ringSteps - t.turn[0]) * (1 - math.Exp(-dt/followTime))
		t.turn[1] += (math.Round(t.turn[1]/tubeSteps)*tubeSteps - t.turn[1]) * (1 - math.Exp(-dt/followTime))
	}
}

// Reach is how far the torus goes from its middle, whatever its knobs.
func (t *Torus) Reach() float64 { return Size * (1 + t.tube() + 0.4) }

// Outline is points round the torus at its largest, notes and path with it,
// whichever way it has turned: what a view of it has to hold.
func (t *Torus) Outline() [][3]float64 {
	if t.outline != nil && t.outlineOf == t.tube() && t.dotted == t.Beamed {
		return t.outline
	}
	const around, over = 24, 12
	disc, front := Size*(knobRadius+knobSwell), 1.5*Size*(knobRadius+knobSwell)
	if t.Beamed {
		disc, front = Size*0.03, 0
	}
	still := *t
	still.turn = [2]float64{}
	out := make([][3]float64, 0, 8*around*over)
	for i := range around {
		for j := range over {
			p := still.at([2]float64{ringSteps * float64(i) / around, tubeSteps * float64(j) / over}, knobLift)
			for _, way := range [4][2]float64{{disc, 0}, {-disc, 0}, {0, disc}, {0, -disc}} {
				for _, z := range [2]float64{0, front} {
					w := untipped([3]float64{way[0], way[1], z})
					out = append(out, [3]float64{p[0] + w[0], p[1] + w[1], p[2] + w[2]})
				}
			}
		}
	}
	t.outline, t.outlineOf, t.dotted = out, t.tube(), t.Beamed
	return out
}

func (t *Torus) tube() float64 { return min(max(t.Fat, 0.1), 0.9) }

// Size is the ring's radius in the model's units.
const Size = 3.0

// at is the point over place, up from the tube by lift.
func (t *Torus) at(place [2]float64, lift float64) [3]float64 {
	st, ct := math.Sincos(2 * math.Pi * (place[0] - t.turn[0]) / ringSteps)
	sp, cp := math.Sincos(2*math.Pi*(place[1]-t.turn[1])/tubeSteps + torusTilt + 0.4)
	r := t.tube() + lift
	return [3]float64{Size * (1 + r*cp) * st, Size * r * sp, Size * (1 + r*cp) * ct}
}

// tipped is p as it is seen in the pose the torus opens in, the hole showing,
// and untipped undoes it.
func tipped(p [3]float64) [3]float64 {
	s, c := math.Sincos(torusTilt)
	return [3]float64{p[0], p[1]*c - p[2]*s, p[1]*s + p[2]*c}
}

func untipped(p [3]float64) [3]float64 {
	s, c := math.Sincos(torusTilt)
	return [3]float64{p[0], p[1]*c + p[2]*s, p[2]*c - p[1]*s}
}

// tileAt is the picture's place (u, v) in tile i, x and y from 0 to 1 in it.
func tileAt(i int, x, y float64) (u, v float32) {
	const inset = 1.0
	px := float64(i%tilesWide*tile) + inset + x*(tile-2*inset)
	py := float64(i/tilesWide*tile) + inset + y*(tile-2*inset)
	return float32(px / picWide), float32(1 - py/picHigh)
}

func (t *Torus) vertex(p [3]float64, u, v float32) uint16 {
	t.verts = append(t.verts, float32(p[0]), float32(p[1]), float32(p[2]), u, v)
	return uint16(len(t.verts)/5 - 1) //nolint:gosec // a few thousand vertices
}

// ribbon lays a strip from place a to b, wide steps across, over tile i.
func (t *Torus) ribbon(a, b [2]float64, wide, lift float64, i int, from, to float64) {
	const parts = 10
	dx, dy := b[0]-a[0], b[1]-a[1]
	// Across it on the surface, where a step round the ring is longer.
	kx, ky := 2*math.Pi/ringSteps, 2*math.Pi*t.tube()/tubeSteps
	long := math.Hypot(dx*kx, dy*ky)
	if long < 1e-9 {
		return
	}
	nx, ny := -dy*ky/long*wide/2/kx, dx*kx/long*wide/2/ky
	for k := range parts + 1 {
		f := float64(k) / parts
		at := [2]float64{a[0] + dx*f, a[1] + dy*f}
		along := from + (to-from)*f
		u, v := tileAt(i, along, 0)
		l := t.vertex(t.at([2]float64{at[0] + nx, at[1] + ny}, lift), u, v)
		u, v = tileAt(i, along, 1)
		r := t.vertex(t.at([2]float64{at[0] - nx, at[1] - ny}, lift), u, v)
		if k > 0 {
			t.faces = append(t.faces, l-2, r-2, l, r-2, r, l)
		}
	}
}

// intervals are the neighbors of a note: a minor third, a major third and a
// fifth up, each as steps round the ring and the tube.
var intervals = [3]struct {
	up   int
	step [2]float64
}{{3, [2]float64{-1, 0}}, {4, [2]float64{0, 1}}, {7, [2]float64{-1, 1}}}

// Surface is the torus now.
func (t *Torus) Surface() *rasterview.Surface {
	t.verts, t.faces = t.verts[:0], t.faces[:0]
	level := &t.Listener.Level
	t.paint(level)
	for p := range Classes {
		at := placeOf(p)
		for k, iv := range intervals {
			both := math.Sqrt(level[p] * level[(p+iv.up)%Classes])
			t.ribbon(at, [2]float64{at[0] + iv.step[0], at[1] + iv.step[1]}, 0.035+0.09*both, 0.012, tileEdges+3*p+k, 0, 1)
		}
		// The major chord on the note, and the minor.
		for k, third := range [2]int{1, 0} {
			q, r := (p+intervals[third].up)%Classes, (p+7)%Classes
			lit := chordLit(level[p], level[q], level[r])
			if lit == 0 {
				continue
			}
			mid := intervals[third].step
			t.triangle(at, [2]float64{at[0] + mid[0], at[1] + mid[1]}, [2]float64{at[0] - 1, at[1] + 1}, min(1.5*lit, 1), tileFaces+2*p+k)
		}
		t.knob(p, at, knobRadius+knobSwell*level[p])
	}
	t.path()
	t.marksRibbon()
	return &rasterview.Surface{Verts: t.verts, Faces: t.faces, Pic: t.pic, PicChange: t.picChange}
}

// chordLit is how lit the triangle of three notes is, 0 to 1.
func chordLit(a, b, c float64) float64 {
	const gone = 0.15
	return max(math.Cbrt(a*b*c)-gone, 0) / (1 - gone)
}

// triangle fills a chord's triangle, over tile i's lower left half, drawn in
// toward its middle to grown of its size.
func (t *Torus) triangle(a, b, c [2]float64, grown float64, i int) {
	const parts = 8
	for axis := range 2 {
		mid := (a[axis] + b[axis] + c[axis]) / 3
		for _, p := range []*[2]float64{&a, &b, &c} {
			p[axis] = mid + (p[axis]-mid)*grown
		}
	}
	first := uint16(len(t.verts) / 5) //nolint:gosec // as vertex
	row := func(k int) uint16 {
		n := 0
		for j := range k {
			n += parts + 1 - j
		}
		return first + uint16(n) //nolint:gosec // as vertex
	}
	for k := range parts + 1 {
		for j := range parts + 1 - k {
			fb, fc := float64(j)/parts, float64(k)/parts
			fa := 1 - fb - fc
			u, v := tileAt(i, fb, fc)
			t.vertex(t.at([2]float64{fa*a[0] + fb*b[0] + fc*c[0], fa*a[1] + fb*b[1] + fc*c[1]}, 0), u, v)
		}
	}
	for k := range uint16(parts) {
		lo, hi := row(int(k)), row(int(k)+1)
		for j := range parts - k {
			t.faces = append(t.faces, lo+j, lo+j+1, hi+j)
			if j+1 < parts-k {
				t.faces = append(t.faces, lo+j+1, hi+j+1, hi+j)
			}
		}
	}
}

// knob is note p, a disc of radius r. It faces the opening view wherever it is, so
// that its name can be read at the edge too, and stands before the surface by
// as much as the surface leans under it, so that nothing there cuts into it.
func (t *Torus) knob(p int, at [2]float64, r float64) {
	const parts = 36
	mid := tipped(t.at(at, knobLift))
	up := tipped(t.at(at, knobLift+1))
	lean := math.Acos(min(max((up[2]-mid[2])/Size, -1), 1))
	mid[2] += Size * r * min(0.1+math.Tan(min(lean, 1.1)), 1.5)
	u, v := nameAt(p, 0.5, 0.5)
	middle := t.vertex(untipped(mid), u, v)
	for k := range uint16(parts + 1) {
		s, c := math.Sincos(2 * math.Pi * float64(k) / parts)
		u, v := nameAt(p, 0.5+0.5*c, 0.5-0.5*s)
		i := t.vertex(untipped([3]float64{mid[0] + Size*r*c, mid[1] + Size*r*s, mid[2]}), u, v)
		if k > 0 {
			t.faces = append(t.faces, middle, i-1, i)
		}
	}
}

// path is the way from chord to chord, the newest stretch the brightest.
func (t *Torus) path() {
	most := int(min(max(t.Path, 0), stopsMax-1) + 0.5)
	n := len(t.stops)
	if n < 2 || most == 0 || t.fading <= 0 {
		return
	}
	for k := range min(most, n-1) {
		a, b := t.stops[n-2-k], t.stops[n-1-k]
		if k == 0 {
			b = [2]float64{a[0] + (b[0]-a[0])*t.grown, a[1] + (b[1]-a[1])*t.grown}
		}
		bright := func(back float64) float64 { return min(max(1-back/float64(most), 0), 1) * t.fading }
		// The newer above the older, where the path goes the same way twice.
		lift := 0.09 - 0.03*float64(k)/float64(most)
		t.ribbon(a, b, 0.06, lift, tilePath, bright(float64(k)+t.grown), bright(float64(k)-1+t.grown))
	}
}

// noteColor is note p's color, the hue round the octave as the page's note
// source has it, light enough to read on black.
func noteColor(p int) [3]float64 {
	var c [3]float64
	for a, at := range [3]float64{1, 2.0 / 3, 1.0 / 3} {
		x := math.Mod(float64(p)/Classes+at, 1)*6 - 3
		c[a] = 0.12 + 0.88*min(max(math.Abs(x)-1, 0), 1)
	}
	return c
}

// paint draws the picture: how each note, edge and triangle is lit.
func (t *Torus) paint(level *[Classes]float64) {
	if t.pic == nil {
		t.pic = image.NewRGBA(image.Rect(0, 0, picWide, picHigh))
	}
	put := func(x, y int, c [3]float64) {
		o := t.pic.PixOffset(x, y)
		for a := range c {
			t.pic.Pix[o+a] = uint8(min(max(c[a], 0), 1) * 255)
		}
		t.pic.Pix[o+3] = 255
	}
	fill := func(i, step int, of func(x, y float64) [3]float64) {
		if t.painted[i] == step+1 {
			return
		}
		t.painted[i] = step + 1
		t.picChange++
		for y := range tile {
			for x := range tile {
				put(i%tilesWide*tile+x, i/tilesWide*tile+y, of(min(max((float64(x)-0.5)/(tile-2), 0), 1), min(max((float64(y)-0.5)/(tile-2), 0), 1)))
			}
		}
	}
	for p := range Classes {
		own := noteColor(p)
		for k, iv := range intervals {
			q := (p + iv.up) % Classes
			other := noteColor(q)
			both, step := stepped(math.Sqrt(level[p] * level[q]))
			fill(tileEdges+3*p+k, step, func(x, _ float64) (c [3]float64) {
				for a := range c {
					hue := own[a] + (other[a]-own[a])*x
					c[a] = 0.17*(0.45+0.55*hue) + both*(0.25+0.75*hue)
				}
				return c
			})
		}
		for k, third := range [2]int{1, 0} {
			q, r := (p+intervals[third].up)%Classes, (p+7)%Classes
			b, e := noteColor(q), noteColor(r)
			lit, step := stepped(chordLit(level[p], level[q], level[r]))
			fill(tileFaces+2*p+k, step, func(x, y float64) (c [3]float64) {
				far := max(1-x-y, 0)
				for a := range c {
					// Between adding the lights and mixing the paints.
					c[a] = (0.4 + 0.6*lit) * min(0.08+1.15*(own[a]*far+b[a]*x+e[a]*y), 0.9)
				}
				return c
			})
		}
		lit, step := stepped(level[p])
		if step = 2 * step; t.Names {
			step++
		}
		if t.named[p] != step+1 {
			t.named[p] = step + 1
			t.picChange++
			t.name(p, own, lit, put)
		}
	}
	fill(tilePath, 0, func(x, _ float64) [3]float64 { return [3]float64{x, x, x} })
}
