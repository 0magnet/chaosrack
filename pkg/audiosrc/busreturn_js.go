//go:build js && wasm && !canvasonly

package audiosrc

// Returns are what the Web Audio sources send back to the bus. Each is read by
// a reader of its own, so in any one drain it may have a few render quanta more
// or less than the capture, whose count the bus goes by.

// busReturn is a return on its way into the mix: what it has delivered and
// the mix has not used, at the bus's rate.
type busReturn struct {
	from Source
	rate rateStep
	l, r []float32
	// hold is how many samples are kept back: a sound that will not be heard
	// for longer than it takes to draw it.
	hold int
	// spare is the fewest that were over at any drain lately, and since how
	// many samples ago that is counted from. They are delay for nothing.
	spare, since int
}

const (
	// busReturnSlack is how many samples may wait: one frame's jitter. What
	// piled up while nothing took it would delay all that follows.
	busReturnSlack = 2048
	// busReturnCushion is how many are held back once it has run short, so
	// that it runs short once and not at every late quantum.
	busReturnCushion = 256
	// busReturnEdge is over how many samples a cut is faded, and how many are
	// left over when the spare ones go.
	busReturnEdge = 48
)

// take puts the next n samples of ret, at rate samples a second, in dl and dr.
// What it is short of is silence at the start, so the newest sample stays last.
func (q *busReturn) take(ret Source, n, rate int, dl, dr, tl, tr *[]float32) {
	if q.from != ret {
		*q = busReturn{from: ret, l: q.l[:0], r: q.r[:0], hold: q.hold}
	}
	*tl, *tr = grow(*tl, busReturnSlack), grow(*tr, busReturnSlack)
	for len(q.l) < 1<<17 {
		got := ret.DrainStereo(*tl, *tr)
		q.l, q.r = q.rate.step(q.l, q.r, (*tl)[:got], (*tr)[:got], ret.SampleRate(), rate)
		if got < len(*tl) {
			break
		}
	}
	if over := len(q.l) - q.hold - n; over > busReturnSlack {
		q.drop(over - busReturnCushion)
	}
	*dl, *dr = grow(*dl, n), grow(*dr, n)
	waiting := max(len(q.l)-q.hold, 0)
	have := min(waiting, n)
	if waiting < n {
		have = max(have-busReturnCushion, 0)
	}
	pad := n - have
	clear((*dl)[:pad])
	clear((*dr)[:pad])
	copy((*dl)[pad:], q.l[:have])
	copy((*dr)[pad:], q.r[:have])
	q.drop(have)
	q.spared(waiting-have, n, rate)
}

// spared lets go of what was over at every drain for a second.
func (q *busReturn) spared(over, n, rate int) {
	if q.since == 0 {
		q.spare = over
	}
	q.spare = min(q.spare, over)
	if q.since += n; q.since < rate {
		return
	}
	q.since = 0
	cut := q.spare - busReturnEdge
	if cut < busReturnEdge {
		return
	}
	for i := range busReturnEdge {
		g := float32(i+1) / (busReturnEdge + 1)
		q.l[cut+i] = (1-g)*q.l[i] + g*q.l[cut+i]
		q.r[cut+i] = (1-g)*q.r[i] + g*q.r[cut+i]
	}
	q.drop(cut)
}

// drop lets go of the oldest n.
func (q *busReturn) drop(n int) {
	q.l = q.l[:copy(q.l, q.l[n:])]
	q.r = q.r[:copy(q.r, q.r[n:])]
}

// hearsPage reports whether s, a capture, is now what the page's own speakers
// play.
func hearsPage(s Source) bool {
	h, ok := s.(interface{ HearsPage() bool })
	return ok && h.HearsPage()
}

// HearsPage reports whether m taps the page's speakers.
func (m *micSource) HearsPage() bool { return m.unpatch != nil }

// HearsPage reports whether the page's speakers are read rather than the feed.
func (d *direct) HearsPage() bool { return d.pageRead() }

// rackSources is the return and the gains the rack's signal is mixed from
// with s, the capture, delivering or nil. A source pinned to the rack that the
// capture hears on the speakers as well would be in the mix twice, the one a
// few milliseconds after the other, which cancels some notes and doubles
// others. While the capture is the page's own speakers there is a return that
// has every source of theirs once (Whole), and that is read instead of both.
//
// A feed that leaves the page's own sound out has it added (direct), and then
// too a source may be there twice. It is the feed alone, then, with Whole.
func (b *Bus) rackSources(s Source) (ret Source, mix *mixGains) {
	if s != nil && b.WholeOn && b.captureOn() && partsOf(s) != nil {
		if w := ready(b.Whole); w != nil {
			b.wholeMix = b.Mix
			return w, &b.wholeMix
		}
	}
	if s != nil && b.WholeOn && b.captureOn() && hearsPage(s) {
		if w := ready(b.Whole); w != nil {
			b.wholeMix = captureLeftOut(&b.Mix)
			return w, &b.wholeMix
		}
	}
	if b.ReturnOn {
		ret = ready(b.Return)
	}
	return ret, &b.Mix
}

// wholeClock reports whether ret, of rackSources, is Whole and so to be the
// clock itself: with the capture not in the mix there is nothing to match, and
// read as it comes it is never short of samples nor left with some over. The
// first drain of it matches the capture, which leaves out what had piled up.
func (b *Bus) wholeClock(ret Source, mix *mixGains) bool {
	whole := mix == &b.wholeMix && !uses(mix, InCaptureL) && !uses(mix, InCaptureR)
	was := b.wholeFed
	b.wholeFed = whole
	return whole && was && ret.SampleRate() == b.SampleRate()
}

// sendSources is rackSources for the sends to modulation.
func (b *Bus) sendSources(s Source) (ret Source, mix *mixGains) {
	if s != nil && b.ModWholeOn && partsOf(s) != nil {
		if w := ready(b.ModWhole); w != nil {
			b.modWholeMix = b.ModMix
			return w, &b.modWholeMix
		}
	}
	if s != nil && b.ModWholeOn && hearsPage(s) {
		if w := ready(b.ModWhole); w != nil {
			b.modWholeMix = captureLeftOut(&b.ModMix)
			return w, &b.modWholeMix
		}
	}
	if b.ModReturnOn {
		ret = ready(b.ModReturn)
	}
	return ret, &b.ModMix
}

func captureLeftOut(mix *mixGains) mixGains {
	m := *mix
	for side := range m {
		m[side][InCaptureL], m[side][InCaptureR] = 0, 0
	}
	return m
}

// parted is a capture with the page's own sound added to a feed that leaves it
// out, which can give the feed alone.
type parted interface {
	// Apart reports whether it is one now.
	Apart() bool
	// Feed is the feed alone over what DrainStereo last gave, and FeedWindow
	// its latest window.
	Feed() (l, r []float32)
	FeedWindow(l, r []float32)
}

// partsOf is s where it comes apart, else nil.
func partsOf(s Source) parted {
	if p, ok := s.(parted); ok && p.Apart() {
		return p
	}
	return nil
}

// feedWindow puts the latest n samples of s's feed alone where a mix with
// Whole in it takes them.
func (b *Bus) feedWindow(s Source, n int) {
	if p := partsOf(s); p != nil {
		b.feedL, b.feedR = grow(b.feedL, n), grow(b.feedR, n)
		p.FeedWindow(b.feedL, b.feedR)
	}
}

// ReturnReader reads a source for something other than the bus, as the bus
// reads its returns.
type ReturnReader struct {
	in           busReturn
	l, r, tl, tr []float32
}

// Next is the next n samples of from at rate samples a second.
func (r *ReturnReader) Next(from Source, n, rate int) (left, right []float32) {
	r.in.take(from, n, rate, &r.l, &r.r, &r.tl, &r.tr)
	return r.l[:n], r.r[:n]
}
