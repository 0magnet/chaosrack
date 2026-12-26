package flame

import (
	"image"
	"runtime"
	"sync"
	"time"
)

// Live makes flames beside what shows them, a picture for each of its places: one
// is there at once, coarse, and fills in while it is looked at.
type Live struct {
	// Settled has a picture made whole before it is shown, for one that is written to
	// a file.
	Settled bool

	mu      sync.Mutex
	places  [LivePlaces]*livePlace
	working bool
}

// LivePlaces is how many pictures there can be at once: the model's own, and one for
// each cell of a full Grid.
const LivePlaces = 1 + 16

const (
	// CellWide is how many cells across a Grid cell's picture is.
	CellWide = 480
	// CellHigh is how many it is high.
	CellHigh = 320
	// playedSettled is how many steps a settled picture has.
	playedSettled = 8_000_000
	// liveRest is how long a picture goes unasked for before no more is made of it.
	liveRest = 1500 * time.Millisecond
	// liveTurn is how long is worked at one picture before the next, or on a page
	// before the page has its turn.
	liveTurn = 4 * time.Millisecond
)

// livePlace is one picture. Picture is the worker's alone while Live is working, and
// the rest is under Live's lock.
type livePlace struct {
	picture *Picture
	made    asked // what picture is of
	want    asked
	at      time.Time // when it was last asked for
	done    bool
	hits    float64
	pic     *image.RGBA
	change  int
	first   bool // pic is of made
}

// asked is what a picture is asked to be of.
type asked struct {
	shape Shape
	light Light
}

// Show is the picture at a place as far as it is made, of shape in light soon if it
// is not yet, and another number whenever it is another. It is not painted on again.
func (l *Live) Show(place int, shape Shape, light *Light) (pic *image.RGBA, change int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	place = min(max(place, 0), LivePlaces-1)
	want := asked{shape, *light}
	p := l.places[place]
	if p == nil {
		p = &livePlace{picture: NewPicture(0, 0), made: want}
		if place > 0 {
			p.picture = NewPicture(CellWide, CellHigh)
		}
		l.places[place] = p
		p.picture.Set(shape, light)
		p.picture.Play(l.steps())
		p.taken()
	}
	p.want, p.at = want, time.Now()
	switch {
	case l.Settled:
		if p.made != want {
			p.made = want
			p.picture.Set(shape, light)
			p.picture.Play(l.steps())
			p.taken()
		}
	case !l.working && p.wants():
		l.working = true
		go l.work()
	}
	return p.pic, p.change
}

// steps is how many a picture has when it is first shown.
func (l *Live) steps() int {
	if l.Settled {
		return playedSettled
	}
	return playedFirst
}

// taken takes over what the picture has come to.
func (p *livePlace) taken() {
	p.done, p.hits = p.picture.Done(), p.picture.counts.hits
	if pic := p.picture.front; pic != nil {
		p.pic, p.first = pic, true
		p.change++
		p.picture.front = nil // the next is painted on another
	}
}

// wants reports whether there is something to be made of it.
func (p *livePlace) wants() bool { return p.want != p.made || !p.done }

// next is the picture to work at, of those looked at the one with the fewest steps.
func (l *Live) next(now time.Time) (out *livePlace) {
	for _, p := range l.places {
		if p != nil && p.wants() && now.Sub(p.at) < liveRest && (out == nil || p.hits < out.hits) {
			out = p
		}
	}
	return out
}

// work works at the pictures until none is looked at that wants it.
func (l *Live) work() {
	for {
		l.mu.Lock()
		now := time.Now()
		p := l.next(now)
		if p == nil {
			l.working = false
			l.mu.Unlock()
			return
		}
		// A flame that is still being turned is shown once before the next is begun, or
		// nothing would be seen until the knob is let go.
		if p.want != p.made && p.first {
			p.made, p.first = p.want, false
			p.picture.Set(p.made.shape, &p.made.light)
		}
		l.mu.Unlock()
		for time.Since(now) < liveTurn && !p.picture.Work() {
			if p.picture.Done() {
				break
			}
		}
		l.mu.Lock()
		p.taken()
		l.mu.Unlock()
		if runtime.GOOS == "js" {
			time.Sleep(liveTurn)
		}
	}
}
