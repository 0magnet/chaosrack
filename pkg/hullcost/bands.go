package hullcost

import (
	"math"
	"sort"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beadmesh"
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Sharing is which of the beads share something.
type Sharing int

// The ways the beads share.
const (
	ShareMixed  Sharing = iota // some in twos, some in threes, one four
	ShareAll                   // all of them one thing
	SharePairs                 // each with the next
	ShareThrees                // each with the next two
)

// SharingNames are the ways' names, in their order.
var SharingNames = []string{"mixed", "all", "pairs", "threes"}

// The most beads a Bands has of its own, and the fewest.
const (
	BeadsMin = 2
	BeadsMax = 8
)

// Bands is beads with a rubber band round each group that shares one piece of
// information, and what each band costs. A chord sounding takes the beads for
// its notes, a fifth a unit apart.
type Bands struct {
	Listener *harmony.Listener
	Beads    int
	Share    Sharing
	Values   int  // how many values each piece of information may have
	Solid    bool // in three dimensions
	Drift    float64
	Notes    bool // a chord takes the beads
	Names    bool
	Beamed   bool          // drawn by Beam, which writes nothing under the figure
	View     beampath.View // the side it is seen from, for its names (beam.go)
	Eye      float64       // how far before the middle it is seen from, 0 for no perspective

	clock     float64
	depth     float64 // 0 flat to 1 solid, on the way to Solid; under 0 before the first
	home      [BeadsMax]Point
	homeFor   int // the beads home is laid out for
	homeSolid bool
	held      int // the bead in hand, or -1
	heldAt    Point
	beads     []bead
	playing   bool
	quiet     float64 // seconds since the last note
	mesh      beadmesh.Mesh

	labels []int           // which way each cost has stepped aside
	names  beampath.Labels // where the beam wrote them (beam.go)

	beampath.Fitting[float64] // from units to the model's size, for the beads of its own

	written [][3]float64 // where the costs were last written, x and y, and how wide
}

// bead is a place now.
type bead struct {
	at, to Point
	size   float64 // 0 to 1
	note   int     // the note it stands for, or -1
}

// Extent is half the side of the square the model fills.
const Extent = 3.0

// NewBands is a Bands that has heard nothing.
func NewBands() *Bands {
	b := &Bands{Listener: harmony.NewListener(), Beads: 7, Values: 2, Notes: true, held: -1, depth: -1, quiet: 9}
	for range BeadsMax + harmony.Classes {
		b.beads = append(b.beads, bead{note: -1})
	}
	for c := range harmony.Classes {
		b.beads[BeadsMax+c].note = c
	}
	return b
}

// Hear takes the next samples of the signal, rate a second.
func (b *Bands) Hear(x []float32, rate int) { b.Listener.Hear(x, rate) }

// Reach is how far the figure goes from its middle.
func (b *Bands) Reach() float64 { return Extent }

// rest is where n beads lie at rest, the nearest ones one unit apart: on a
// ring in the plane, from seven up with one in the middle, and in space at the
// corners of a solid whose edges are all one unit.
func rest(n int, solid bool) (out [BeadsMax]Point) {
	solid = solid && n != 3 // three are flat either way, and stand facing the viewer
	ring := func(from, count int, turn, y float64) {
		r := 0.5 / math.Sin(math.Pi/float64(count))
		for i := range count {
			sin, cos := math.Sincos(2*math.Pi*(float64(i)/float64(count)+turn) + math.Pi/2)
			if solid {
				out[from+i] = Point{r * cos, r * sin, y}
			} else {
				out[from+i] = Point{r * cos, r*sin + y, 0}
			}
		}
	}
	// apex is how far over a ring's plane a corner a unit from all of it is.
	apex := func(count int) float64 {
		r := 0.5 / math.Sin(math.Pi/float64(count))
		return math.Sqrt(1 - r*r)
	}
	switch {
	case n == 2:
		out[0], out[1] = Point{-0.5}, Point{0.5}
	case !solid && n < 7:
		ring(0, n, 0, 0)
	case !solid:
		ring(0, n-1, 0, 0)
	case n == 4:
		ring(0, 3, 0, -apex(3)/4)
		out[3] = Point{0, 0, 0.75 * apex(3)}
	case n < 8:
		ring(0, n-2, 0, 0)
		out[n-2], out[n-1] = Point{0, 0, apex(n - 2)}, Point{0, 0, -apex(n - 2)}
	default: // the square antiprism
		h := math.Sqrt(math.Sqrt2) / 4 * math.Sqrt2 // half of 2^(-1/4)
		ring(0, 4, 0, -h)
		ring(4, 4, 0.125, h)
	}
	return out
}

// groupsOf are the beads that share, by the way they do.
func groupsOf(share Sharing, n int) [][]int {
	var out [][]int
	switch share {
	case ShareAll:
		all := make([]int, n)
		for i := range all {
			all[i] = i
		}
		return [][]int{all}
	case SharePairs, ShareThrees:
		size := int(share-SharePairs) + 2
		if n <= size {
			return groupsOf(ShareAll, n)
		}
		for i := range n {
			var g []int
			for k := range size {
				g = append(g, (i+k)%n)
			}
			out = append(out, g)
		}
		return out
	}
	taken := map[string]bool{}
	for _, g := range [][]int{{0, 3, 6, 4}, {0, 1, 2}, {3, 4, 5}, {1, 6, 5}, {2, 3}, {7, 0}, {7, 6}} {
		var kept []int
		key := ""
		for _, i := range g {
			if i < n {
				kept = append(kept, i)
				key += strconv.Itoa(i)
			}
		}
		if len(kept) > 1 && !taken[key] {
			taken[key] = true
			out = append(out, kept)
		}
	}
	return out
}

// noteAt is where note c lies, C at the front: round the circle of fifths in
// the plane, and in space on the spiral of E. Chew's spiral array, a quarter
// turn a fifth, so that a major third is straight above ("Towards a
// Mathematical Model of Tonality", PhD thesis, MIT, 2000, section 3.1). A fifth
// is one unit.
func noteAt(c int, solid bool) Point {
	fifths := c * 7 % harmony.Classes
	if !solid {
		sin, cos := math.Sincos(2 * math.Pi * float64(fifths) / harmony.Classes)
		r := 0.5 / math.Sin(math.Pi/harmony.Classes)
		return Point{r * sin, r * cos, 0}
	}
	if fifths > 6 {
		fifths -= harmony.Classes
	}
	// The root of 2/15, the least that Chew's Theorem 5 (section 4.1) lets the
	// rise be of the radius: there a major third is as long as a fifth.
	const rise = 0.3651
	k := 1 / math.Sqrt(2+rise*rise)
	sin, cos := math.Sincos(math.Pi / 2 * (float64(fifths) - 0.5))
	return Point{k * sin, k * rise * (float64(fifths) - 0.5), k * cos}
}

// scaleOf is from units to the model's size. The notes' beads lie farther out than
// those they take the place of, and have a scale of their own.
func (b *Bands) scaleOf(notes bool) float64 {
	switch {
	case !notes:
		return b.Held(b.Solid, func() float64 { return Extent / b.reachOf() })
	case b.Solid:
		return Extent / 1.6
	}
	return Extent / 2.2
}

// reachOf is how far the beads of its own go from the middle, in units.
func (b *Bands) reachOf() float64 {
	drift := min(max(b.Drift, 0), 1)
	r := 0.35 + 0.42*drift
	for _, p := range b.home[:b.count()] {
		r = max(r, length(p)+0.24+0.12*drift)
	}
	return r
}

func (b *Bands) count() int { return min(max(b.Beads, BeadsMin), BeadsMax) }

// Advance moves the beads on dt seconds.
func (b *Bands) Advance(dt float64) {
	first := b.depth < 0
	deep := 0.0
	if b.Solid {
		deep = 1
	}
	n := b.count()
	if b.homeFor != n || b.homeSolid != b.Solid {
		b.home, b.homeFor, b.homeSolid = rest(n, b.Solid), n, b.Solid
		b.held = -1
	}
	if first {
		b.depth = deep
	}
	if dt <= 0 && !first {
		return
	}
	dt = min(max(dt, 0), 0.25)
	b.Listener.Advance(dt)
	b.clock += dt * (0.25 + 0.75*min(max(b.Drift, 0), 1))
	quick := 1 - math.Exp(-dt/0.18)
	b.depth += (deep - b.depth) * (1 - math.Exp(-dt/0.25))

	chord := b.Listener.Chord()
	b.quiet += dt
	if chord != ([harmony.Classes]bool{}) {
		b.quiet = 0
	}
	b.playing = b.Notes && b.quiet < 1.2
	for i := range b.beads {
		d := &b.beads[i]
		there := false
		if d.note >= 0 {
			d.to = noteAt(d.note, b.Solid)
			there = b.playing && (chord[d.note] || b.quiet > 0 && d.size > 0.3)
		} else if i < n {
			d.to = b.wander(i)
			there = !b.playing
		}
		size := 0.0
		if there {
			size = 1
		}
		if first {
			d.at, d.size = d.to, size
		}
		if d.size < 0.02 {
			d.at = d.to
		}
		d.size += (size - d.size) * quick
		for k := range 3 {
			d.at[k] += (d.to[k] - d.at[k]) * quick
		}
		if i == b.held {
			d.at = d.to
		}
	}
}

// wander is where bead i has drifted to from its home.
func (b *Bands) wander(i int) Point {
	if i == b.held {
		return b.heldAt
	}
	p := b.home[i]
	f, t := float64(i), b.clock
	far := 0.36 * min(max(b.Drift, 0), 1)
	p[0] += far * (math.Sin(0.53*t+2.4*f) + 0.6*math.Sin(0.31*t+1.7*f+1)) / 1.2
	p[1] += far * (math.Sin(0.47*t+1.9*f+2) + 0.6*math.Sin(0.37*t+2.9*f)) / 1.2
	if b.Solid {
		p[2] += far * (math.Sin(0.43*t+2.1*f+4) + 0.6*math.Sin(0.29*t+1.3*f+3)) / 1.2
	}
	return p
}

// Band is one band round some places now, and its cost.
type Band struct {
	Places []Point
	Cost   float64
	hue    float64
	size   float64
}

// BandsNow are the bands and what they cost together.
func (b *Bands) BandsNow() (out []Band, total float64) {
	add := func(places []Point, hue, size float64) {
		c := Cost(places, b.Values)
		out = append(out, Band{Places: places, Cost: c, hue: hue, size: size})
		total += c
	}
	if b.playing {
		var places []Point
		size := 0.0
		for _, d := range b.beads[BeadsMax:] {
			if d.size > 0.3 {
				places = append(places, d.at)
				size = max(size, d.size)
			}
		}
		if len(places) > 0 {
			add(places, 0.5, size)
		}
		return out, total
	}
	groups := groupsOf(b.Share, b.count())
	for i, g := range groups {
		var places []Point
		size := 1.0
		for _, k := range g {
			places = append(places, b.beads[k].at)
			size = min(size, b.beads[k].size)
		}
		add(places, (float64(i)+0.5)/float64(len(groups)), size)
	}
	return out, total
}

// raised lifts the figure clear of the writing under it, where there is any.
func (b *Bands) raised() Point {
	if b.Beamed {
		return Point{}
	}
	return Point{0, Extent * 0.1, 0}
}

// shown is place p on the model, of the notes' beads or of its own, and placed
// undoes it for its own.
func (b *Bands) shown(p Point, notes bool) Point {
	return add(scale(p, b.scaleOf(notes)), b.raised())
}

func (b *Bands) placed(p Point) Point {
	return scale(sub(p, b.raised()), 1/b.scaleOf(false))
}

// BeadsShown are where the beads that may be dragged are on the model: none
// while a chord has them.
func (b *Bands) BeadsShown() []Point {
	if b.playing || b.depth < 0 {
		return nil
	}
	out := make([]Point, b.count())
	for i := range out {
		out[i] = b.shown(b.beads[i].at, false)
	}
	return out
}

// Drag holds bead i at p on the model.
func (b *Bands) Drag(i int, p Point) {
	if i < 0 || i >= b.count() || b.depth < 0 {
		return
	}
	q := b.placed(p)
	for k := range q {
		q[k] = min(max(q[k], -2.5), 2.5)
	}
	if !b.Solid {
		q[2] = 0
	}
	b.held, b.heldAt = i, q
}

// Drop lets go of the bead in hand, which stays by where it was put.
func (b *Bands) Drop() {
	if b.held < 0 {
		return
	}
	i := b.held
	b.held = -1
	drifted := sub(b.wander(i), b.home[i])
	b.home[i] = sub(b.heldAt, drifted)
}

// Surface is the bands now.
func (b *Bands) Surface() *rasterview.Surface {
	if b.depth < 0 {
		b.Advance(0)
	}
	m := &b.mesh
	m.Reset()
	bands, total := b.BandsNow()
	const beadR = Extent * 0.034
	// The biggest band is the farthest back, and lies widest round its beads.
	order := make([]int, len(bands))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return bands[order[i]].Cost > bands[order[j]].Cost })
	var marks []mark
	for rank, i := range order {
		band := &bands[i]
		if band.size < 0.05 || len(band.Places) == 0 {
			continue
		}
		places := make([]Point, len(band.Places))
		var middle Point
		nearest := math.Inf(-1)
		for k, p := range band.Places {
			places[k] = b.shown(p, b.playing)
			middle = add(middle, scale(places[k], 1/float64(len(places))))
			nearest = max(nearest, places[k][2])
		}
		round := beadR * (2.1 + 0.62*float64(len(bands)-1-rank)*min(1, 5/float64(len(bands))))
		b.band(places, round, band.hue, band.size, float64(rank)/float64(len(bands)))
		if b.Names && len(places) > 1 && len(bands) > 1 {
			middle[2] = nearest
			spots := []Point{middle}
			if b.Solid {
				spots = netSpots(places)
			}
			marks = append(marks, mark{strconv.FormatFloat(band.Cost, 'f', 2, 64), spots, band.hue})
		}
	}
	if b.playing {
		b.circle()
	}
	for i, d := range b.beads {
		if d.size < 0.05 {
			continue
		}
		r := beadR * 1.15 * d.size
		if i == b.held {
			r *= 1.35
		}
		at := b.shown(d.at, d.note >= 0)
		m.Bead(at, r, beadmesh.White, 1.05, true)
		if d.note >= 0 && b.Names {
			out := at
			if l := length(out); l > 0.1 {
				out = add(at, scale(unitFlat(at), Extent*0.13))
			}
			out[2] = at[2] + Extent*0.1
			m.Lettering(harmony.NoteName(d.note), out, Extent*0.085, beadmesh.White, 0.9)
		}
	}
	if b.Names {
		b.write(marks, Extent*0.075)
		text := "COST " + strconv.FormatFloat(total, 'f', 2, 64)
		if b.playing || len(bands) > 0 {
			m.Lettering(text, Point{0, -Extent * 0.93, Extent * 0.45}, Extent*0.1, beadmesh.White, 0.9)
		}
	}
	return m.Surface()
}

func unitFlat(p Point) Point {
	l := math.Hypot(p[0], p[1])
	if l < 1e-6 {
		return Point{0, 1, 0}
	}
	return Point{p[0] / l, p[1] / l, 0}
}

// mark is a band's cost to be written on it, and the places it may go, the best
// first. With one place it may also go a little over or under that.
type mark struct {
	text  string
	spots []Point
	hue   float64
}

// netSpots are where a net's cost may go: on the middle of the net, and along
// each line between two of its beads, so that wherever it is put it is on the
// net. They are in the same order as long as the beads are.
func netSpots(places []Point) []Point {
	var middle Point
	for _, p := range places {
		middle = add(middle, scale(p, 1/float64(len(places))))
	}
	out := []Point{middle}
	for _, k := range []float64{0.5, 0.35, 0.65, 0.22, 0.78} {
		for i := range places {
			for j := range places[:i] {
				out = append(out, between(places[i], places[j], k))
			}
		}
	}
	return out
}

// asides are how many places beside a net its cost may step to when all on it
// are taken: seen edge-on, a net is a line with room for few.
const (
	asidesAround = 8
	asidesOut    = 5
	asides       = asidesAround * asidesOut
)

// aside is place way of the asides round middle, the nearest first, for a label
// so wide and high.
func aside(middle Point, way int, wide, high float64) Point {
	sin, cos := math.Sincos(2 * math.Pi * float64(way%asidesAround) / asidesAround)
	out := float64(way/asidesAround + 1)
	middle[0] += cos * (wide*0.6 + out*high*1.3)
	middle[1] += sin * (high*0.6 + out*high*1.3)
	return middle
}

// write puts the bands' costs in front of them, letters high, each clear of the
// others and of the beads. A label stays where it was while it is clear there,
// so that it does not jump about. One that finds no room on its net stands
// beside it, on a thread to its middle.
func (b *Bands) write(marks []mark, high float64) {
	b.written = b.written[:0]
	var beads []Point
	front := 0.0
	for _, d := range b.beads {
		if d.size > 0.05 {
			p := b.shown(d.at, d.note >= 0)
			beads = append(beads, p)
			front = max(front, p[2])
		}
	}
	for _, k := range marks {
		if len(k.spots) > 1 {
			for _, s := range k.spots {
				front = max(front, s[2])
			}
		}
	}
	front += Extent * 0.1
	// A net's cost stands before every net, so that none is drawn across it, and
	// is seen from Eye over the place on the net it is for.
	forward := func(p Point) Point {
		if b.Eye > 2*front {
			by := (b.Eye - front) / (b.Eye - p[2])
			p[0], p[1] = p[0]*by, p[1]*by
		}
		return p
	}
	if b.Solid {
		for i := range beads {
			beads[i] = forward(beads[i])
		}
	}
	for n, k := range marks {
		if n == len(b.labels) {
			b.labels = append(b.labels, 0)
		}
		wide := beadmesh.LetteringWidth(k.text, high)
		ways := 7
		at := func(way int) Point {
			p := k.spots[0]
			p[1] += float64((way+1)/2) * float64(1-2*(way%2)) * high * 1.1
			return p
		}
		onNet := ways
		if len(k.spots) > 1 {
			onNet = len(k.spots)
			ways = onNet + asides
			at = func(way int) Point {
				if way %= ways; way >= onNet {
					return aside(forward(k.spots[0]), way-onNet, wide, high)
				}
				return forward(k.spots[way])
			}
		}
		// crowded is how far a label at p would lie over others and beads, each
		// taking so many times the room it needs.
		crowded := func(p Point, room float64) (over float64) {
			for _, s := range b.written {
				x, y := room*wide*1.15-math.Abs(s[0]-p[0]), room*high*1.6-math.Abs(s[1]-p[1])
				if x > 0 && y > 0 {
					over += x * y
				}
			}
			for _, s := range beads {
				x, y := room*(wide/2+high*1.25)-math.Abs(s[0]-p[0]), room*high*1.4-math.Abs(s[1]-p[1])
				if x > 0 && y > 0 {
					over += x * y
				}
			}
			// Nothing is written past the edge, or over the sum at the foot.
			past := max(math.Abs(p[0])+wide/2-Extent, 0) + max(p[1]+high-Extent, 0) + max(-Extent*0.82+high-p[1], 0)
			return over + past*high
		}
		// It moves to where there is room to spare, so as not to move again
		// soon, or with no way clear to the least crowded. From beside its net
		// it goes back on it when there is that room.
		const spare = 1.35
		roomy := func(p Point) float64 { return 100*crowded(p, 1) + crowded(p, spare) }
		switch {
		case crowded(at(b.labels[n]), 1) > 0:
			best := roomy(at(b.labels[n]))
			for way := 0; way < ways && best > 0; way++ {
				if c := roomy(at(way)); c < best-1e-9 {
					best, b.labels[n] = c, way
				}
			}
		case b.labels[n]%ways >= onNet:
			for way := range onNet {
				if roomy(at(way)) == 0 {
					b.labels[n] = way
					break
				}
			}
		}
		p := at(b.labels[n])
		b.written = append(b.written, [3]float64{p[0], p[1], wide})
		z := p[2] + Extent*0.1
		if len(k.spots) > 1 {
			z = front
		}
		if len(k.spots) > 1 && b.labels[n]%ways >= onNet {
			on := forward(k.spots[0])
			on[2] = z - Extent*0.01
			thin := [2]float64{0.018, 0.018}
			b.mesh.Rod(on, Point{p[0], p[1], on[2]}, thin, [2]float64{k.hue, k.hue}, [2]float64{0.7, 0.7}, 3)
		}
		x, y, h, w := p[0], p[1], high*0.8, wide/2+high*0.35
		b.mesh.Sheet([]Point{{x - w, y - h, z}, {x + w, y - h, z}, {x + w, y + h, z}, {x - w, y + h, z}}, k.hue, 0.12)
		b.mesh.Lettering(k.text, Point{x, y, z + Extent*0.02}, high, k.hue, 0.93)
	}
}

// circle is every note's place, faint, under a chord.
func (b *Bands) circle() {
	size := 0.0
	for _, d := range b.beads[BeadsMax:] {
		size = max(size, d.size)
	}
	var last Point
	for k := range harmony.Classes + 1 {
		fifths := k
		if b.Solid {
			fifths = k - 5
			if k == harmony.Classes {
				break
			}
		}
		at := b.shown(noteAt((fifths*7+7*harmony.Classes)%harmony.Classes, b.Solid), true)
		at[2] -= Extent * 0.02
		if k > 0 {
			b.mesh.Rod(last, at, [2]float64{0.012, 0.012}, [2]float64{beadmesh.White, beadmesh.White}, [2]float64{0.42 * size, 0.42 * size}, 3)
		}
		if k < harmony.Classes {
			b.mesh.Bead(at, Extent*0.014, beadmesh.White, 0.55*size, false)
		}
		last = at
	}
}

// band lays the rubber round places, so far from their middles: round a flat
// group a band, and over a solid one a net.
func (b *Bands) band(places []Point, round, hue, size, back float64) {
	h := HullOf(places)
	const rubber = Extent * 0.0125
	bright := 0.95 * size
	if len(h.Ring) == 3 && b.depth > 0.5 {
		// A triangle in space is a net too, so that it hides nothing.
		h.Faces = [][3]int{{h.Ring[0], h.Ring[1], h.Ring[2]}}
	}
	if len(h.Faces) > 0 {
		b.net(places, h, hue, bright)
		return
	}
	path := outline(places, h, round)
	behind := Extent * 0.03 * (0.4 + 0.6*(1-back))
	var sheet []Point
	for _, p := range path {
		sheet = append(sheet, add(p, Point{0, 0, -behind - Extent*0.02}))
	}
	b.mesh.Sheet(sheet, hue, 0.13*size)
	lift := Point{0, 0, Extent * 0.012 * back}
	for i := range path {
		b.mesh.Rod(add(path[i], lift), add(path[(i+1)%len(path)], lift), [2]float64{rubber, rubber}, [2]float64{hue, hue}, [2]float64{bright, bright}, 6)
	}
}

// outline is the way round a flat group's band, so far from the middles of its
// places, with one place or more.
func outline(places []Point, h Hull, round float64) (path []Point) {
	ring := h.Ring
	if len(ring) == 0 {
		ring = []int{0}
	}
	// The plane it lies in, seen as much from the front as can be.
	normal := Point{0, 0, 1}
	if len(ring) > 2 {
		normal = cross(sub(places[ring[1]], places[ring[0]]), sub(places[ring[2]], places[ring[0]]))
	} else if len(ring) == 2 {
		d := sub(places[ring[1]], places[ring[0]])
		normal = sub(normal, scale(d, d[2]/max(dot(d, d), 1e-12)))
	}
	if l := length(normal); l > 1e-9 {
		normal = scale(normal, 1/l)
	} else {
		normal = Point{0, 0, 1}
	}

	const bend = 0.3 // radians between the points of a corner
	for i, k := range ring {
		p := places[k]
		in := sub(p, places[ring[(i+len(ring)-1)%len(ring)]])
		out := sub(places[ring[(i+1)%len(ring)]], p)
		if length(in) < 1e-9 || length(out) < 1e-9 {
			in, out = Point{1}, Point{1}
		}
		a := scale(cross(in, normal), 1/length(in))
		c := scale(cross(out, normal), 1/length(out))
		angle := math.Atan2(dot(cross(a, c), normal), dot(a, c))
		if angle < 0 || len(ring) == 2 && angle < 1 {
			angle += 2 * math.Pi
		}
		if len(ring) == 2 {
			angle = math.Pi
		} else if len(ring) == 1 {
			angle = 2 * math.Pi
		}
		side := cross(normal, a)
		steps := max(int(math.Ceil(angle/bend)), 1)
		for s := range steps + 1 {
			sin, cos := math.Sincos(angle * float64(s) / float64(steps))
			path = append(path, add(p, scale(add(scale(a, cos), scale(side, sin)), round)))
		}
	}
	return path
}

// net draws a solid hull: its edges, and thinner threads across its faces so
// that what is behind shows through.
func (b *Bands) net(places []Point, h Hull, hue, bright float64) {
	const edge, thread = Extent * 0.0125, Extent * 0.0034
	for _, e := range h.Edges {
		if e.Angle > 1e-6 {
			b.mesh.Rod(places[e.From], places[e.To], [2]float64{edge, edge}, [2]float64{hue, hue}, [2]float64{bright, bright}, 6)
		}
	}
	for _, f := range h.Faces {
		p, q, r := places[f[0]], places[f[1]], places[f[2]]
		const threads = 7
		for i := 1; i < threads; i++ {
			k := float64(i) / threads
			for _, l := range [][2]Point{{between(p, q, k), between(p, r, k)}, {between(q, r, k), between(q, p, k)}, {between(r, p, k), between(r, q, k)}} {
				b.mesh.Rod(l[0], l[1], [2]float64{thread, thread}, [2]float64{hue, hue}, [2]float64{0.5 * bright, 0.5 * bright}, 3)
			}
		}
	}
}

func between(a, b Point, k float64) Point { return add(a, scale(sub(b, a), k)) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (b *Bands) Press(held, struck []int) { b.Listener.Press(held, struck) }
