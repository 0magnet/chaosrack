package rackhost

import (
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The angles of the model inside show the pose it opens in, and 0 is square, by hand and
// through a link.
func TestTheModelInsideShowsItsAngles(t *testing.T) {
	r := newRack(t)
	insideControls(r)
	angles := func() (out [3]float64) {
		r.mu.Lock()
		defer r.mu.Unlock()
		for i, id := range attractor.InsideAngles {
			out[i] = r.number(id)
		}
		return out
	}
	set(t, r, "mode-select", "videocube")
	set(t, r, attractor.InsideModel, "torus")
	if got := angles(); got != attractor.InsideOpening("torus", nil) {
		t.Errorf("the torus opens at %v", got)
	}
	set(t, r, attractor.InsideModel, "globe")
	if got := angles(); got != attractor.InsideOpening("globe", nil) {
		t.Errorf("the globe opens at %v", got)
	}
	for _, id := range attractor.InsideAngles {
		set(t, r, id, "0")
	}
	link := r.LinkNow()
	if !strings.Contains(link, "ivo=1") {
		t.Errorf("the link is %s", link)
	}
	if _, _, _, err := r.LinkLoad("#"+link, false); err != nil {
		t.Fatal(err)
	}
	if got := angles(); got != [3]float64{} {
		t.Errorf("a square globe comes back from its link at %v", got)
	}
}
