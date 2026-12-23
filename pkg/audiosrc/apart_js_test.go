//go:build js && wasm && !canvasonly

package audiosrc

import "testing"

// apartFeed is a server's feed that leaves the page's own sound out.
type apartFeed struct {
	stallSource
	word OwnWord
}

func (f *apartFeed) Say(OwnWord)   {}
func (f *apartFeed) Told() OwnWord { return f.word }
func (f *apartFeed) Sessions() int { return 1 }

// The page is added to a feed that leaves it out, at the feed's rate, once,
// while music plays in it too; a page that plays what is read is not. A sound
// of its own is there within apartDelayMost of the page having it.
func TestThePageIsAddedToAFeedThatLeavesItOut(t *testing.T) {
	const apartDelayMost = 300 // samples at 24 kHz: 12.5 ms
	feed := &apartFeed{stallSource{block: 400, level: 0.1, rate: 24000}, OwnOut}
	page := &stallSource{block: 800, rate: 48000}
	d := newDirectRun(feed, page)
	if _, heard, _ := d.run(60, 0.1); heard < 23900 {
		t.Errorf("%d samples of the feed alone, want 24000", heard)
	}
	page.level = 0.2
	if _, heard, _ := d.run(60, 0.3); heard < 24000-apartDelayMost {
		t.Errorf("%d samples of both, want 24000 less %d at most", heard, apartDelayMost)
	}
	l, r := make([]float32, 256), make([]float32, 256)
	d.b.TimeDomainStereo(l, r)
	if l[255] < 0.299 || l[255] > 0.301 {
		t.Errorf("the window ends at %g, want both", l[255])
	}
	d.b.Capture().(*direct).LoopsSet(true)
	d.run(1, 0)
	if _, heard, _ := d.run(60, 0.1); heard < 23900 {
		t.Errorf("%d samples of the feed alone while the page plays it, want 24000", heard)
	}
	d.b.Capture().(*direct).LoopsSet(false)
	feed.word = OwnIn
	d.run(60, 0)
	if _, heard, _ := d.run(60, 0.1); heard < 23900 {
		t.Errorf("%d samples of a feed with everything as it is, want 24000", heard)
	}
}

// What was over at every drain for a second is delay for nothing, and goes.
func TestAReturnsSpareSamplesGo(t *testing.T) {
	ret := &stallSource{block: 1600, level: 0.2, rate: 48000}
	var q busReturn
	var l, r, x, y []float32
	q.take(ret, 800, 48000, &l, &r, &x, &y)
	ret.block = 800
	for range 180 {
		q.take(ret, 800, 48000, &l, &r, &x, &y)
	}
	if len(q.l) > 2*busReturnEdge {
		t.Errorf("%d samples still wait, want no more than %d", len(q.l), 2*busReturnEdge)
	}
}
