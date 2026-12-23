//go:build js && wasm && !canvasonly

package audiosrc

import (
	"testing"
	"time"
)

// stallSource gives a level a block at a time, and nothing while stopped.
type stallSource struct {
	block   int
	level   float32
	rate    int
	waiting bool
}

func (s *stallSource) DrainStereo(l, r []float32) int {
	n := min(s.block, len(l))
	for i := range n {
		l[i], r[i] = s.level, s.level
	}
	return n
}
func (s *stallSource) TimeDomainStereo(_, _ []float32)    {}
func (s *stallSource) TimeDomain(dst []float32) []float32 { return dst }
func (s *stallSource) Drain([]float32) int                { return 0 }
func (s *stallSource) SampleRate() int                    { return s.rate }
func (s *stallSource) Channels() int                      { return 2 }
func (s *stallSource) Ready() bool                        { return !s.waiting }
func (s *stallSource) Err() error                         { return nil }
func (s *stallSource) Close()                             {}

// The page's context suspends after its last note, and gives no more samples:
// the feed is read again all the same.
func TestDirectLeavesAPageThatStopped(t *testing.T) {
	feed := &stallSource{block: 400, rate: 24000}
	page := &stallSource{block: 800, level: 0.2, rate: 48000}
	d := NewDirect(feed, func() Source { return page }).(*direct)
	at := time.Unix(0, 0)
	d.now = func() time.Time { return at }
	l, r := make([]float32, 4096), make([]float32, 4096)
	read := func(seconds float64) (heard int) {
		for range int(seconds * 60) {
			at = at.Add(time.Second / 60)
			if n := d.DrainStereo(l, r); n > 0 && l[0] == feed.level {
				heard += n
			}
		}
		return heard
	}
	read(0.5)
	if !d.choice.direct {
		t.Fatal("the page alone is not read directly")
	}
	page.block, feed.level = 0, 0.1
	read(2)
	if got := read(1); got < 23000 {
		t.Errorf("a second after the page stopped gave %d samples of the feed, want 24000", got)
	}
}

// With no capture in the mix the return is the clock, and its rate the bus's.
func TestBusRateIsTheReturnsWhenThatIsTheClock(t *testing.T) {
	b := NewBus(NewFuncGen())
	ret := &stallSource{block: 100, rate: 44100}
	b.Return, b.ReturnOn = func() Source { return ret }, true
	b.Gen.sr = 24000 // what an earlier capture left
	if got := b.SampleRate(); got != 44100 {
		t.Errorf("rate %d, want the return's 44100", got)
	}
}

// A point is recorded, as silence, while the capture is all the mix has and
// it is not delivering.
func TestBusIsReadyWhileRecorded(t *testing.T) {
	b := NewBus(NewFuncGen())
	b.Capture = func() Source { return &stallSource{waiting: true} }
	b.Mix[0][InCaptureL] = 1
	if b.Ready() {
		t.Fatal("ready with a capture that is not")
	}
	b.RecordStart(BusPointRack)
	if !b.Ready() {
		t.Error("not ready while its signal is recorded")
	}
}

// A feed that drops still says it is ready: the generators go on without it,
// at the clock's rate, and it is read again when it is back.
func TestBusGoesOnWithoutAStalledCapture(t *testing.T) {
	feed := &stallSource{block: 400, level: 0.25, rate: 24000}
	b := NewBus(NewFuncGen())
	b.Capture = func() Source { return feed }
	b.Mix[0][InCaptureL], b.Mix[1][InGen] = 1, 1
	b.Gen.SetWave(0, WaveSine)
	b.Gen.SetAmp(0, 1)
	l, r := make([]float32, 4096), make([]float32, 4096)
	frame := int64(0)
	run := func(frames int) (made int) {
		for range frames {
			frame++
			b.PaceTo(frame * 400)
			made += b.DrainStereo(l, r)
		}
		return made
	}
	if got := run(60); got != 24000 {
		t.Fatalf("%d samples with the feed, want its 24000", got)
	}
	feed.block = 0
	run(60)
	if got := run(60); got < 23600 || got > 24400 {
		t.Errorf("%d samples a second with the feed gone, want 24000", got)
	}
	feed.block = 400
	if got := run(60); got != 24000 || l[0] != feed.level {
		t.Errorf("%d samples and level %g with the feed back, want 24000 and %g", got, l[0], feed.level)
	}
}

// directRun is a bus on a feed with the page read past it, as a page that has
// a server's sound has it, run frame by frame.
type directRun struct {
	b    *Bus
	at   time.Time
	l, r []float32
	n    int64
}

func newDirectRun(feed, page Source) *directRun {
	d := &directRun{b: NewBus(NewFuncGen()), at: time.Unix(0, 0), l: make([]float32, 4096), r: make([]float32, 4096)}
	c := NewDirect(feed, func() Source { return page }).(*direct)
	c.now = func() time.Time { return d.at }
	d.b.Capture = func() Source { return c }
	d.b.Mix[0][InCaptureL], d.b.Mix[1][InCaptureR] = 1, 1
	return d
}

// run drains so many frames, and gives the samples there were, how many of
// them were at level, and the longest run of frames with none.
func (d *directRun) run(frames int, level float32) (made, heard, hole int) {
	none := 0
	for range frames {
		d.at = d.at.Add(time.Second / 60)
		d.n++
		d.b.PaceTo(d.n * 400)
		n := 0
		if d.b.Ready() {
			n = d.b.DrainStereo(d.l, d.r)
		}
		made += n
		for _, v := range d.l[:n] {
			if v > level-1e-4 && v < level+1e-4 {
				heard++
			}
		}
		none++
		if n > 0 {
			none = 0
		}
		hole = max(hole, none)
	}
	return made, heard, hole
}

// The page's sound reaches the rack when the feed never comes, when it comes
// and stops, and when it brings only silence, with no hole at each change; and
// music in the feed is read, the page's own sound coming back in it not.
func TestThePageIsHeardBesideAFeedThatBringsNothing(t *testing.T) {
	feed := &stallSource{block: 0, rate: 24000, waiting: true} // paired, no answer
	page := &stallSource{block: 800, level: 0.2, rate: 48000}
	d := newDirectRun(feed, page)
	second := func(what string, level float32) {
		t.Helper()
		made, heard, hole := d.run(60, level)
		if made < 23600 || made > 24400 || heard < 23500 || hole > 1 {
			t.Errorf("%s: %d samples in a second, %d at %g, %d frames without; want 24000", what, made, heard, level, hole)
		}
	}
	second("no answer", 0.2)
	page.level = 0
	second("no answer, and nothing played", 0)
	feed.waiting, feed.block = false, 400
	second("a feed that starts silent", 0)
	page.level = 0.2
	second("a silent feed", 0.2)
	feed.level = 0.15 // the page's, back through the speakers
	second("a feed of the page alone", 0.2)
	page.level = 0
	d.run(30, 0)
	feed.level = 0
	d.run(120, 0)
	feed.level = 0.5
	second("music", 0.5)
	page.level = 0.2
	second("music and the page", 0.5)
	feed.level, page.level = 0, 0
	d.run(60, 0)
	page.level, feed.block = 0.2, 0
	d.run(30, 0.2) // half a second may go by before a feed is known to be gone
	second("a feed that stopped", 0.2)
}
