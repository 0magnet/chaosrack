//go:build js && wasm && !canvasonly

package audiosrc

import "time"

// direct is a feed of the system's sound with the page's own read past it.
//
// A note played on the page is in the feed too, but late: out of the
// speakers, recorded, sent back and queued. While the page is the only thing
// sounding (DirectChoice), what it plays is read off its own speakers
// instead, at the feed's rate, so a reader sees one stream at one rate.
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
}

// NewDirect is feed with the page's own sound read past it. pageOpen opens
// that, and gives nil until it can.
func NewDirect(feed Source, pageOpen func() Source) Source {
	return &direct{Source: feed, pageOpen: pageOpen, choice: NewDirectChoice(), now: time.Now, fedAgo: captureStallMax}
}

// pageRead reports whether the page is read rather than the feed: while it is
// all that sounds, and while the feed gives nothing at all.
func (d *direct) pageRead() bool {
	return d.page != nil && (d.choice.direct || d.fedAgo >= captureStallMax)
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
		return n
	}
	if d.l == nil {
		d.l, d.r = make([]float32, directBlock), make([]float32, directBlock)
	}
	m := page.DrainStereo(d.l, d.r)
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
		return
	}
	n := len(l) * d.page.SampleRate() / max(d.SampleRate(), 1)
	x, y := make([]float32, n), make([]float32, n)
	d.page.TimeDomainStereo(x, y)
	resample(l, x, n)
	resample(r, y, n)
}

// TimeDomain implements Source.
func (d *direct) TimeDomain(dst []float32) []float32 {
	if !d.pageRead() {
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
