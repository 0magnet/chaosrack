package audiosrc

import (
	"math"
	"testing"
)

// directPlay runs a choice over seconds of 16 ms frames.
func directPlay(d *directChoice, seconds float64, feed, page float32) bool {
	on := d.direct
	for t := 0.0; t < seconds; t += 0.016 {
		on = d.step(feed, page, 0.016)
	}
	return on
}

func TestThePageAloneIsReadDirectly(t *testing.T) {
	var d directChoice
	directPlay(&d, 1, 0, 0)
	if !directPlay(&d, 0.05, 0, 0.2) {
		t.Fatal("a note in silence is read off the feed")
	}
	if !directPlay(&d, 2, 0.2, 0.15) {
		t.Error("the note's own echo in the feed was taken for another sound")
	}
	if !directPlay(&d, 0.5, 0.1, 0) {
		t.Error("the note's echo is drawn again after it")
	}
	if directPlay(&d, 1, 0, 0) {
		t.Error("the page is still read a while after its last note")
	}
}

func TestMusicKeepsTheFeed(t *testing.T) {
	var d directChoice
	directPlay(&d, 1, 0.3, 0)
	if directPlay(&d, 1, 0.4, 0.2) {
		t.Error("a note over music dropped the music")
	}
}

func TestMusicStartingUnderTheKeysIsHeard(t *testing.T) {
	var d directChoice
	directPlay(&d, 1, 0, 0)
	directPlay(&d, 1, 0.1, 0.1)
	if directPlay(&d, 0.6, 0.5, 0.1) {
		t.Error("music louder than the keys is not drawn")
	}
}

// The rate step keeps time and pitch whatever sizes the blocks come in.
func TestRateStepKeepsTheTone(t *testing.T) {
	const from, to, hz = 48000, 24000, 440
	var s rateStep
	var l, r []float32
	n := 0
	for _, size := range []int{256, 511, 1, 800, 333, 256, 4096, 3} {
		x := make([]float32, size)
		for i := range x {
			x[i] = float32(math.Sin(2 * math.Pi * hz * float64(n) / from))
			n++
		}
		l, r = s.step(l, r, x, x, from, to)
	}
	if want := n / 2; len(l) < want-1 || len(l) > want+1 || len(r) != len(l) {
		t.Fatalf("%d samples from %d, want %d", len(l), n, want)
	}
	for k, v := range l {
		// The first input sample is at position 0, one after prev.
		want := math.Sin(2 * math.Pi * hz * (float64(2*k) - 1) / from)
		if k > 0 && math.Abs(float64(v)-want) > 0.002 {
			t.Fatalf("sample %d is %.4f, want %.4f", k, v, want)
		}
	}
}

// The page's first note, played before the feed has sent anything or after
// silence alone, is read off the page from its start.
func TestDirectFirstNoteIsThePages(t *testing.T) {
	c := newDirectChoice()
	if !c.step(0, 0.2, 0.01) {
		t.Error("the first note after the page opened was left to the feed")
	}
	c = newDirectChoice()
	c.step(0.2, 0, 0.01) // something else is playing
	if c.step(0.2, 0.2, 0.01) {
		t.Error("the first note was read off the page over a feed that was sounding")
	}
}
