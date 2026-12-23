package audiosrc

// DirectChoice picks between two ways the page's own sound reaches it: the
// feed, which is everything the system plays, recorded off its speakers and
// sent to the page a while later, and the page's own speakers, at once.
//
// The feed carries both the page and whatever else plays, so it is the one
// read unless the page alone is sounding: the feed was quiet when the page
// began. A feed much louder than anything the page has just played has
// something else in it, and is read again.
type DirectChoice struct {
	direct  bool
	feedAgo float64 // seconds since the feed last sounded
	pageAgo float64 // and since the page did
	feedTop float32 // the feed's level lately, and the page's
	pageTop float32
	loud    float64 // seconds the feed has been too loud to be the page
}

// NewDirectChoice starts as if the feed had long been quiet: one that is not
// says so with its first samples.
func NewDirectChoice() DirectChoice { return DirectChoice{feedAgo: directQuiet} }

const (
	// directFloor is the level that counts as sounding, -60 dB.
	directFloor = 0.001
	// directQuiet is how long the feed must have been quiet, in seconds,
	// for a sound of the page's to be the only one.
	directQuiet = 0.25
	// directHold is how long the page is still read after it falls silent:
	// longer than the feed's lag, so its own echo is not drawn again.
	directHold = 1.0
	// directOther and directOtherFor are how much louder than the page the
	// feed must be, and for how many seconds, to have another sound in it.
	directOther    = 1.5
	directOtherFor = 0.3
	// directFall is how fast the two levels fall, a second: slower than the
	// feed's lag, so the page's is still up when its echo arrives.
	directFall = 0.4
)

// Step takes dt seconds of the feed and the page at their peak levels, and
// reports whether the page is the one to read.
func (d *DirectChoice) Step(feed, page float32, dt float64) bool {
	fall := float32(1 - min(dt*(1-directFall), 1))
	d.feedTop, d.pageTop = max(feed, d.feedTop*fall), max(page, d.pageTop*fall)
	if page >= directFloor {
		if !d.direct && d.feedAgo >= directQuiet && feed < directFloor {
			d.direct, d.loud = true, 0
		}
		d.pageAgo = 0
	} else {
		d.pageAgo += dt
	}
	if feed >= directFloor {
		d.feedAgo = 0
	} else {
		d.feedAgo += dt
	}
	if !d.direct {
		return false
	}
	if feed > d.pageTop*directOther {
		d.loud += dt
	} else if feed >= directFloor {
		d.loud = max(0, d.loud-dt)
	}
	if d.pageAgo > directHold || d.loud > directOtherFor {
		d.direct = false
	}
	return d.direct
}

// rateStep reads a stream at one rate as a stream at another, by linear
// interpolation, carrying the last sample and the position between calls.
type rateStep struct {
	at   float64 // where the next sample falls, from prev at 0
	prev [2]float32
}

// step appends l and r, at from samples a second, to dl and dr at to.
func (s *rateStep) step(dl, dr, l, r []float32, from, to int) (outL, outR []float32) {
	if len(l) == 0 || from <= 0 || to <= 0 {
		return dl, dr
	}
	by := float64(from) / float64(to)
	for ; s.at < float64(len(l)); s.at += by {
		i := int(s.at)
		f := float32(s.at - float64(i))
		a := s.prev
		if i > 0 {
			a = [2]float32{l[i-1], r[i-1]}
		}
		dl, dr = append(dl, a[0]*(1-f)+l[i]*f), append(dr, a[1]*(1-f)+r[i]*f)
	}
	s.at -= float64(len(l))
	s.prev = [2]float32{l[len(l)-1], r[len(r)-1]}
	return dl, dr
}
