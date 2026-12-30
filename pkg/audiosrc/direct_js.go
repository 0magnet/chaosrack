//go:build js && wasm && !canvasonly

package audiosrc

import "time"

// direct is a feed of the system's sound with the page's own read past it.
//
// A note played on the page is in the feed too, but late: out of the
// speakers, recorded, sent back and queued. While the page is the only thing
// sounding (DirectChoice), what it plays is read off its own speakers
// instead, at the feed's rate, so a reader sees one stream at one rate.
//
// A server that can leaves the page's own sound out of the feed (OwnOut). Then
// there is nothing to choose: the feed is what everything else plays, and the
// page is added to it.
type direct struct {
	Source                         // the feed
	pageOpen         func() Source // the page's own sound, nil until it can be read
	page             Source        // that, once open
	choice           DirectChoice
	rate             rateStep
	now              func() time.Time // the clock, for a test to replace
	last             time.Time        // when it was last read
	fedAgo           float64          // seconds since the feed gave a sample
	l, r             []float32        // a block of the page as it comes
	atRateL, atRateR []float32        // the page at the feed's rate, not yet read

	// While the feed leaves the page out: the page on its way in, the feed
	// alone as last drained, and scratch.
	own          busReturn
	fedL, fedR   []float32
	ownL, ownR   []float32
	tmpL, tmpR   []float32
	silent       float64 // seconds the page has given nothing but zeros
	quiet        float64 // and nothing that counts as sounding
	soundedAfter float64 // the silence before the sound that began last
}

// NewDirect is feed with the page's own sound read past it. pageOpen opens
// that, and gives nil until it can.
func NewDirect(feed Source, pageOpen func() Source) Source {
	return &direct{Source: feed, pageOpen: pageOpen, choice: NewDirectChoice(), now: time.Now, fedAgo: captureStallMax}
}

// pageRead reports whether the page is read rather than the feed: while it is
// all that sounds, and while the feed gives nothing at all.
func (d *direct) pageRead() bool {
	return d.page != nil && (d.choice.direct && !d.told() || d.fedAgo >= captureStallMax)
}

// told reports whether the feed leaves the page's own sound out.
func (d *direct) told() bool {
	t, ok := d.Source.(OwnTalker)
	return ok && t.Told() == OwnOut
}

// Apart reports whether what is read is the feed and the page added together.
func (d *direct) Apart() bool { return d.page != nil && d.told() && !d.pageRead() }

// Feed is the feed alone over what DrainStereo last gave.
func (d *direct) Feed() (l, r []float32) { return d.fedL, d.fedR }

// FeedWindow is the feed's latest window alone.
func (d *direct) FeedWindow(l, r []float32) { d.Source.TimeDomainStereo(l, r) }

// HoldSet keeps the page's own sound back by seconds before it is added.
func (d *direct) HoldSet(seconds float64) {
	d.own.hold = min(max(int(seconds*float64(d.SampleRate())), 0), busHistoryLen/4)
}

// PageQuiet is for how many seconds the page has made no sound.
func (d *direct) PageQuiet() float64 { return d.quiet }

// PagePrint is a print of what the page plays now, or false while it plays
// nothing to be known by.
func (d *direct) PagePrint() (OwnPrint, bool) {
	page := d.pageReady()
	if page == nil {
		return OwnPrint{}, false
	}
	n := int(OwnPrintSeconds*float64(page.SampleRate())) + 2
	l, r := make([]float32, n), make([]float32, n)
	page.TimeDomainStereo(l, r)
	return OwnPrintOf(l, r, page.SampleRate())
}

// PageSounded reports, once, that a sound of the page's has followed at least
// seconds of nothing at all.
func (d *direct) PageSounded(seconds float64) bool {
	if d.soundedAfter < seconds {
		return false
	}
	d.soundedAfter = 0
	return true
}

// pageHeard takes the page's peak level over dt seconds.
func (d *direct) pageHeard(peak float32, dt float64) {
	if d.quiet += dt; peak >= directFloor {
		d.quiet = 0
	}
	if peak != 0 {
		d.soundedAfter, d.silent = max(d.soundedAfter, d.silent), 0
	} else {
		d.silent += dt
	}
}

// Say sends the server a word, where it listens.
func (d *direct) Say(w OwnWord) {
	if t, ok := d.Source.(OwnTalker); ok {
		t.Say(w)
	}
}

// Told is the server's last word.
func (d *direct) Told() OwnWord {
	if t, ok := d.Source.(OwnTalker); ok {
		return t.Told()
	}
	return ""
}

// Sessions counts the connections to the server.
func (d *direct) Sessions() int {
	if t, ok := d.Source.(OwnTalker); ok {
		return t.Sessions()
	}
	return 0
}

// Ready implements Source. A feed that never comes, as from a paired server
// that is off, leaves the page's own sound.
func (d *direct) Ready() bool { return d.Source.Ready() || d.pageReady() != nil }

// directStepMost is the longest a read counts for, so that a page back from
// being hidden does not decide on one block.
const directStepMost = 0.25

// elapsed is the seconds since it was last asked. Neither stream can say:
// the page's stops when its context suspends, and a feed's when it drops.
func (d *direct) elapsed() float64 {
	was := d.last
	d.last = d.now()
	if was.IsZero() {
		return 0
	}
	return min(d.last.Sub(was).Seconds(), directStepMost)
}

// directBlock is the most samples of the page read a call, a third of a
// second at 48 kHz.
const directBlock = 16384

// pageReady is the page's own sound, or nil while there is none to read.
func (d *direct) pageReady() Source {
	if d.page == nil {
		d.page = d.pageOpen()
	}
	if d.page == nil || !d.page.Ready() {
		return nil
	}
	return d.page
}

// DrainStereo implements Source. Both are drained whichever is read, so the
// other is never behind when it is turned to.
func (d *direct) DrainStereo(l, r []float32) int {
	n, dt := d.Source.DrainStereo(l, r), d.elapsed()
	if d.fedAgo += dt; n > 0 {
		d.fedAgo = 0
	}
	page := d.pageReady()
	if page == nil {
		// The feed is heard before there is a page to read, so that the page's
		// first note is known to start in quiet.
		d.choice.Step(peakOf(l[:n], r[:n]), 0, dt)
		d.pageHeard(0, dt)
		return n
	}
	if d.told() && !d.pageRead() {
		d.add(l, r, n, page, dt)
		return n
	}
	if d.l == nil {
		d.l, d.r = make([]float32, directBlock), make([]float32, directBlock)
	}
	m := page.DrainStereo(d.l, d.r)
	d.pageHeard(peakOf(d.l[:m], d.r[:m]), dt)
	d.atRateL, d.atRateR = d.rate.step(d.atRateL, d.atRateR, d.l[:m], d.r[:m], page.SampleRate(), d.SampleRate())
	d.choice.Step(peakOf(l[:n], r[:n]), peakOf(d.l[:m], d.r[:m]), dt)
	if !d.pageRead() {
		d.atRateL, d.atRateR = d.atRateL[:0], d.atRateR[:0]
		return n
	}
	n = min(len(d.atRateL), len(l))
	copy(l, d.atRateL[:n])
	copy(r, d.atRateR[:n])
	d.atRateL = d.atRateL[:copy(d.atRateL, d.atRateL[n:])]
	d.atRateR = d.atRateR[:copy(d.atRateR, d.atRateR[n:])]
	return n
}

// add adds the page's next n samples to the feed's in l and r.
func (d *direct) add(l, r []float32, n int, page Source, dt float64) {
	d.fedL, d.fedR = append(d.fedL[:0], l[:n]...), append(d.fedR[:0], r[:n]...)
	if n == 0 {
		d.pageHeard(0, dt)
		return
	}
	d.own.take(page, n, d.SampleRate(), &d.ownL, &d.ownR, &d.tmpL, &d.tmpR)
	d.pageHeard(peakOf(d.ownL[:n], d.ownR[:n]), dt)
	for i := range n {
		l[i] += d.ownL[i]
		r[i] += d.ownR[i]
	}
}

// Drain implements Source.
func (d *direct) Drain(dst []float32) int {
	r := make([]float32, len(dst))
	n := d.DrainStereo(dst, r)
	for i := range n {
		dst[i] = (dst[i] + r[i]) / 2
	}
	return n
}

// TimeDomainStereo implements Source.
func (d *direct) TimeDomainStereo(l, r []float32) {
	if !d.pageRead() {
		d.Source.TimeDomainStereo(l, r)
		if d.Apart() && d.page.Ready() {
			d.ownL, d.ownR = grow(d.ownL, len(l)), grow(d.ownR, len(l))
			d.pageWindow(d.ownL, d.ownR)
			for i := range l {
				l[i] += d.ownL[i]
				r[i] += d.ownR[i]
			}
		}
		return
	}
	d.pageWindow(l, r)
}

// pageWindow is the page's latest window at the feed's rate.
func (d *direct) pageWindow(l, r []float32) {
	n := len(l) * d.page.SampleRate() / max(d.SampleRate(), 1)
	x, y := make([]float32, n), make([]float32, n)
	d.page.TimeDomainStereo(x, y)
	resample(l, x, n)
	resample(r, y, n)
}

// TimeDomain implements Source.
func (d *direct) TimeDomain(dst []float32) []float32 {
	if !d.pageRead() && !d.Apart() {
		return d.Source.TimeDomain(dst)
	}
	r := make([]float32, len(dst))
	d.TimeDomainStereo(dst, r)
	for i := range dst {
		dst[i] = (dst[i] + r[i]) / 2
	}
	return dst
}

// Leads reports whether what is read is ahead of what is heard (Leads).
func (d *direct) Leads() bool { return d.pageRead() || Leads(d.Source) }

// Notice is the feed's.
func (d *direct) Notice() string {
	if n, ok := d.Source.(Notifier); ok {
		return n.Notice()
	}
	return ""
}

// Close closes both.
func (d *direct) Close() {
	d.Source.Close()
	if d.page != nil {
		d.page.Close()
	}
}

// Leads reports whether s's newest sample is still to be heard, as what the
// page plays is until its speakers get to it. A microphone's and a feed's
// has been heard already.
func Leads(s Source) bool {
	l, ok := s.(interface{ Leads() bool })
	return ok && l.Leads()
}

// Leads reports whether s taps what the page plays rather than the
// microphone.
func (m *micSource) Leads() bool { return m.unpatch != nil || m.media.Truthy() }

// CaptureLeads reports whether the samples the mix keeps time by are ahead of
// what is heard: the return's always, the capture's as it says.
func (b *Bus) CaptureLeads() bool {
	if s := ready(b.Capture); s != nil && b.captureOn() {
		return Leads(s)
	}
	return true
}

// peakOf is the highest level in l and r.
func peakOf(l, r []float32) float32 {
	var top float32
	for i := range l {
		top = max(top, l[i], -l[i], r[i], -r[i])
	}
	return top
}
