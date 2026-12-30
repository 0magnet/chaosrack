package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// A figure of the sound is seen from as far as it can reach, as the page sees it, and
// not from where what it draws in silence would fill the view.
func TestAFigureOfTheSoundIsFramedByItsReach(t *testing.T) {
	r := presetRack(t, mapStore{})
	set(t, r, "auto-rotate", "0", r.selector, "dla")
	if _, err := r.SceneFrame(400, 300); err != nil {
		t.Fatal(err)
	}
	if f := r.scene.framing; f.snug != 0 || !attractor.ReachFitted("dla") || attractor.ReachFitted("lorenz") {
		t.Errorf("the cluster is framed at %v", f.snug)
	}
}
