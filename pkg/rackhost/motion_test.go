package rackhost

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// Every model of the page is on the native rack, and every one of them can be
// chosen by its key: the Sprott systems past the first are on the MODEL knob's
// family dial, and choosing one turns both.
func TestEveryPageModelIsOnTheNativeRack(t *testing.T) {
	r := newRack(t)
	native, page := r.Models(), attractor.CatalogKeys()
	for _, key := range page {
		if !slices.Contains(native, key) {
			t.Errorf("the native rack does not list %q", key)
			continue
		}
		if err := r.Set(r.selector, key); err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		r.mu.Lock()
		got := r.model()
		r.mu.Unlock()
		if got != key {
			t.Errorf("choosing %q plays %q", key, got)
		}
	}
	for _, key := range native {
		if !slices.Contains(page, key) {
			t.Errorf("the native rack lists %q, which the page does not have", key)
		}
	}
}

// A model that moves on the page with its turning off moves here: every flow,
// every map but those that wander, whose cloud is the start of their orbit, and the
// figures drawn in time.
func TestAModelThatMovesOnThePageMoves(t *testing.T) {
	moving := attractor.ModeKeys(attractor.ClassFlow3D, attractor.ClassFlow4D, attractor.ClassMap)
	r, c := idleRack(t, "globe") // one for all: a rack each took longer than the frames
	for _, key := range append(moving, "turtle", "lissajou", "graphicartist", "bounceball", "pong", "scopeclock") {
		if key == "bifurcation" || key == "poincare" {
			// Built up a frame at a time, and then finished.
			continue
		}
		if m, ok := dynamics.MapFor(key); ok && m.Wanders {
			continue
		}
		t.Run(key, func(t *testing.T) {
			set(t, r, r.selector, key, "auto-rotate", "0", "rotation-controls-x", "0", "rotation-controls-y", "0", "rotation-controls-z", "0")
			first := frame(t, r)
			for range 30 { // the scope clock's hand steps once a second
				c.t = c.t.Add(50 * time.Millisecond)
				if !bytes.Equal(frame(t, r), first) {
					return
				}
			}
			t.Error("a second and a half of it is one still picture")
		})
	}
}

// The hyperchaotic Rössler is drawn at its full size from the first frame,
// not while it is still spiraling out from its start.
func TestTheHyperRosslerStartsAtItsFullSize(t *testing.T) {
	var tr trail
	if !tr.advance("hyperrossler", 20_000, 0, 1) {
		t.Fatal("it did not run")
	}
	var high float64
	for _, p := range tr.pts {
		high = max(high, p[2])
	}
	if high < 20 {
		t.Errorf("its first trail reaches z = %.1f; settled it passes 40", high)
	}
}

// The MODEL display names the system the family's dial is on, so a hand
// turning the dial sees Sprott B come up, not Sprott A.
func TestTheModelDisplayNamesTheFamilyMember(t *testing.T) {
	r := newRack(t)
	shown := func() string {
		r.mu.Lock()
		defer r.mu.Unlock()
		ro, ok := r.reads[r.selector]
		if !ok {
			return "nothing"
		}
		return r.pic.Items[ro.item].Text
	}
	set(t, r, r.selector, "sprotta")
	for _, step := range []struct{ dial, want string }{{"sprottb", "Sprott B"}, {"sprotts", "Sprott S"}, {"sprotta", "Sprott A"}} {
		set(t, r, "fam-sprott", step.dial)
		if got := shown(); got != step.want {
			t.Errorf("with the dial on %s the display says %q, want %q", step.dial, got, step.want)
		}
	}
	set(t, r, r.selector, "lorenz")
	if got := shown(); got != "Lorenz" {
		t.Errorf("on Lorenz the display says %q", got)
	}
}
