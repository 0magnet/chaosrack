package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The Features module's ladders are found over their wells, and light to the
// rack's sound as the page's do: dark in silence, lit by a tone.
func TestTheFeatureLaddersFollowTheSound(t *testing.T) {
	f := &fakeCapture{}
	withCapture(t, f)
	r, c := idleRack(t, "xy")
	for i, segs := range r.ladders.segs {
		if len(segs) != attractor.LadderSegments {
			t.Fatalf("ladder %d has %d segments", i, len(segs))
		}
	}
	look(t, r)
	if r.ladders.lit != [len(ladderLabels)]int{} {
		t.Fatalf("silence lit %v", r.ladders.lit)
	}
	f.feed(sampleRate/2, 300)
	looks(t, r, c, 0.5)
	if r.ladders.lit[0] == 0 || r.ladders.lit[1] == 0 {
		t.Fatalf("a 300 Hz tone lit %v; AMP and BASS should move", r.ladders.lit)
	}
	p, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	seg := p.Items[r.ladders.segs[0][0]]
	if *seg.Fill != ladderTints[0] {
		t.Errorf("AMP's bottom segment is %06x, want lit green", *seg.Fill)
	}
}
