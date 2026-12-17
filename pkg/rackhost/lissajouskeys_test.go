package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// Lissajous's KEYS switch, thrown from the head or a link, draws the held
// chord's ratio.
func TestLissajousFollowsTheHeldChord(t *testing.T) {
	r := newRack(t)
	if _, _, _, err := r.LinkLoad("#lissajou&"+attractor.LissajousKeysLink+"=1", false); err != nil {
		t.Fatal(err)
	}
	if v := r.value(attractor.LissajousKeysID); v != "1" {
		t.Fatalf("the link left KEYS at %q", v)
	}
	r.sound.mu.Lock()
	for _, m := range []int{60, 64, 67} {
		r.sound.keys.down(m, 0)
	}
	r.sound.mu.Unlock()
	if _, err := r.Scene(64, 48, 1); err != nil {
		t.Fatal(err)
	}
	if a, b, c := r.scene.liss.Ratios(); a != 4 || b != 5 || c != 6 {
		t.Errorf("C major draws %v:%v:%v, want 4:5:6", a, b, c)
	}
	set(t, r, "model-sw-0", "1", "model-sw-0", "0")
	if v := r.value(attractor.LissajousKeysID); v != "0" {
		t.Errorf("the head's switch left KEYS at %q", v)
	}
	if _, err := r.Scene(64, 48, 1); err != nil {
		t.Fatal(err)
	}
	if a, b, c := r.scene.liss.Ratios(); a != 3 || b != 2 || c != 5 {
		t.Errorf("KEYS off draws %v:%v:%v, want the knobs' 3:2:5", a, b, c)
	}
}
