package kleinian

import (
	"math"
	"time"
)

// Settings are what a Line is of.
type Settings struct {
	Group  int
	Traces Traces
	Fine   int
	Sphere bool
}

// Line is a limit set as one line, made coarse first and then finer.
type Line struct {
	of      Settings
	maps    [4]moebius
	ring    ring
	marks   [4][]ratio // the places of ring.repeats
	shares  [4][]float64
	middle  complex128
	size    float64 // of the plane's 1 in the picture
	step    float64 // how far apart two places next to each other are at most, in the pass being made
	last    bool    // no pass comes after it
	counts  []int   // of the places of the passes made, each with half the step of the one before
	words   int     // looked at for it
	begun   bool
	branch  []branch // where the search is
	making  pass
	shown   pass
	changes int // another number whenever shown is another
}

// pass is the line as fine as one search makes it.
type pass struct {
	step   float64
	places [][3]float32
	shares []float32 // how far along the set each is, by the letters of its word
	deeps  []uint16  // how many letters it took
	joined []bool    // the line goes there from the last one
	deep   int       // the most letters
	parted bool      // the last place looked at was left out
}

// branch is a word whose longer ones are looked at.
type branch struct {
	before moebius // the word without its last letter
	last   int
	turn   int // which of the letters after it is next
	deep   int // how many letters it has
	at     float64
	wide   float64 // its part of the set
}

const (
	// stepFirst is the step of the first pass, which is always whole, for its words
	// have firstDeep letters at most.
	stepFirst = 0.16
	firstDeep = 6
	// FineMax is the most of a LimitSet's Fine.
	FineMax = 7
	// placesMost is how many places a line has at most, and wordsMost how many
	// words are looked at for one. Where a pass needs more the last one stays.
	placesMost = 28000
	// placesAim is how many the last pass is to have where half the step is too many.
	placesAim = 0.8 * placesMost
	wordsMost = 300000
	// deepMost is after how many letters a word is taken as it is.
	deepMost = 1500
	// wordsAtOnce are looked at between two looks at the clock.
	wordsAtOnce = 64
	// thinned is how near a place may be to the last, against a step.
	thinned = 0.5
	// sphereWide is how large the circle round the set is for a sphere of 1, whose
	// middle is where the set's is: most of the sphere is in it.
	sphereWide = 2.2
	// farOff is how far from the middle a place is left out, in the picture.
	farOff = Extent * 1.1
)

// Begin has it be the set of settings s.
func (l *Line) Begin(s Settings) {
	g := &Groups[s.Group]
	l.of, l.middle, l.size, l.begun = s, g.Middle, reach/g.Wide, false
	l.step, l.last, l.counts = stepFirst, false, l.counts[:0]
	l.ring = ringTorus
	if g.Trousers {
		l.ring = ringTrousers
	}
	a, b := s.Traces.maps()
	l.maps = [4]moebius{a, b, a.inverse(), b.inverse()}
	for x, words := range l.ring.repeats(g.Word) {
		l.marks[x], l.shares[x] = l.marks[x][:0], l.shares[x][:0]
		for _, w := range words {
			l.marks[x] = append(l.marks[x], wordMap(w, &l.maps).fixed())
			l.shares[x] = append(l.shares[x], 4*l.ring.share(w)-float64(l.ring.place(x)))
		}
	}
}

// Work goes on with the line for about so long, and reports whether it is as fine
// as it gets.
func (l *Line) Work(budget time.Duration) bool { return l.workTo(FineMax+1, budget) }

// workTo is Work that stops after so many passes too.
func (l *Line) workTo(passes int, budget time.Duration) bool {
	for began := time.Now(); ; {
		if l.look() {
			l.begun = false
			l.shown, l.making = l.making, l.shown
			l.changes++
			if l.last || !l.finer() {
				return true
			}
		} else if l.words > wordsMost || len(l.making.places) > placesMost {
			return true
		}
		// The first pass is always made whole, for there to be something to show.
		if n := len(l.counts); n >= passes || n > 0 && time.Since(began) >= budget {
			return false
		}
	}
}

// finer sets the step of the next pass, and reports whether there is one: half the
// last, or as much as a line has places for if they go on to grow as they did.
func (l *Line) finer() bool {
	l.counts = append(l.counts, len(l.shown.places))
	if len(l.counts) > l.of.Fine {
		return false
	}
	l.step /= 2
	d := l.Dimension()
	if d == 0 && len(l.counts) == 2 && len(l.shown.places) > placesAim/4 {
		d = 1.8 // as the closest lines have
	}
	if d > 0 {
		if part := math.Pow(placesAim/float64(len(l.shown.places)), 1/d); part < 2 {
			l.step, l.last = 2*l.step/part, true
			return part > 1.1
		}
	}
	return true
}

// Dimension is the line's, by how many more places it took for half the step, or 0
// where there were too few to say.
func (l *Line) Dimension() float64 {
	const few = 300
	n := len(l.counts)
	if n < 3 || l.counts[n-2] < few || l.counts[n-1] <= l.counts[n-2] {
		return 0
	}
	return math.Log2(float64(l.counts[n-1]) / float64(l.counts[n-2]))
}

// look goes on with the pass for some words, and reports whether it is whole.
func (l *Line) look() bool {
	if !l.begun {
		l.begun, l.words, l.branch = true, 0, l.branch[:0]
		m := &l.making
		*m = pass{step: l.step, places: m.places[:0], shares: m.shares[:0], deeps: m.deeps[:0], joined: m.joined[:0]}
		for i := range l.ring { // the first of them on top
			at := len(l.ring) - 1 - i
			l.branch = append(l.branch, branch{before: Groups[l.of.Group].turned(), last: l.ring[at], deep: 1, at: float64(at) / 4, wide: 1.0 / 4})
		}
	}
	deepest := deepMost
	if len(l.counts) == 0 {
		deepest = firstDeep
	}
	for range wordsAtOnce {
		n := len(l.branch)
		if n == 0 {
			return true
		}
		top := &l.branch[n-1]
		if top.turn == 0 {
			l.words++
			if top.deep >= deepest || top.deep > 1 && l.near(top) {
				l.take(top)
				l.branch = l.branch[:n-1]
				continue
			}
		}
		next := branch{before: top.before.times(l.maps[top.last]), last: l.ring.next(top.last, top.turn), deep: top.deep + 1, wide: top.wide / 3}
		next.at = top.at + float64(top.turn)*next.wide
		if top.turn == 2 {
			l.branch = l.branch[:n-1] // the last of them needs it no more
		} else {
			top.turn++
		}
		l.branch = append(l.branch, next)
	}
	return false
}

// locate is where a place is in the picture. In the plane those far out are not.
func (l *Line) locate(r ratio) (at [3]float64, there bool) {
	if l.of.Sphere {
		k := complex(sphereWide*l.size/reach, 0)
		r.p = (r.p - l.middle*r.q) * k
	}
	p, q := square(r.p), square(r.q)
	if l.of.Sphere {
		k := reach / (p + q)
		return [3]float64{
			2 * k * (real(r.p)*real(r.q) + imag(r.p)*imag(r.q)), 2 * k * (imag(r.p)*real(r.q) - real(r.p)*imag(r.q)), k * (q - p),
		}, p+q > 0
	}
	if !(p*l.size*l.size < 1e4*q) { // too far off to say where
		return at, false
	}
	w := r.place() - l.middle
	at = [3]float64{l.size * real(w), l.size * imag(w)}
	return at, at[0]*at[0]+at[1]*at[1] < farOff*farOff
}

func apart(a, b [3]float64) float64 {
	return (a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2])
}

// near reports whether the places of the words that begin with b's are no more
// than a step from one another, or all far out.
func (l *Line) near(b *branch) bool {
	most := l.step * l.step
	was, before := [3]float64{}, false
	for i, r := range l.marks[b.last] {
		at, there := l.locate(b.before.of(r))
		if i > 0 && (there || before) && !(apart(at, was) < most) {
			return false
		}
		was, before = at, there
	}
	return true
}

// take puts the places of b's words in the line.
func (l *Line) take(b *branch) {
	m := &l.making
	m.deep = max(m.deep, b.deep)
	bridge, thin := l.step/2, l.step*thinned
	for i, r := range l.marks[b.last] {
		at, there := l.locate(b.before.of(r))
		if !there {
			m.parted = true
			continue
		}
		n := len(m.places)
		joined := n > 0 && !m.parted
		if joined {
			was := m.places[n-1]
			far := apart(at, [3]float64{float64(was[0]), float64(was[1]), float64(was[2])})
			if far < 1e-12 {
				continue // the end of one part is where the next begins
			}
			joined = i > 0 || far < bridge*bridge
			if joined && far < thin*thin {
				continue
			}
		}
		m.parted = false
		m.places = append(m.places, [3]float32{float32(at[0]), float32(at[1]), float32(at[2])})
		m.shares = append(m.shares, float32(b.at+b.wide*l.shares[b.last][i]))
		m.deeps = append(m.deeps, uint16(b.deep)) //nolint:gosec // deepMost at most
		m.joined = append(m.joined, joined)
	}
}
