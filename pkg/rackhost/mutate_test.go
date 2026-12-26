package rackhost

import (
	"maps"
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// mutated is a rack of model at a seed of its own, and what its knobs are at.
func mutated(t *testing.T, model string) (r *Rack, now func() map[string]string) {
	t.Helper()
	r = newRack(t)
	r.chance.seedSet(11)
	set(t, r, "auto-rotate", "0", r.selector, model)
	return r, func() map[string]string {
		out := map[string]string{}
		for _, k := range attractor.MutateKnobs(model) {
			out[k.ID] = panelAt(t, r, k.ID)
		}
		return out
	}
}

func TestRandomAndMutateAndBack(t *testing.T) {
	r, now := mutated(t, "rossler")
	first := now()
	set(t, r, "mutate-random", "1")
	second := now()
	if maps.Equal(first, second) {
		t.Fatal("RANDOM changed nothing")
	}
	set(t, r, "mutate-near", "1")
	if maps.Equal(second, now()) {
		t.Fatal("MUTATE changed nothing")
	}
	for _, id := range []string{"mutate-random", "mutate-near"} {
		if v := panelAt(t, r, id); v != "0" {
			t.Errorf("%s did not spring back", id)
		}
	}
	set(t, r, "mutate-back", "1")
	if got := now(); !maps.Equal(got, second) {
		t.Errorf("BACK gave %v, want %v", got, second)
	}
	set(t, r, "grid-back", "1") // the same BACK
	if got := now(); !maps.Equal(got, first) {
		t.Errorf("BACK twice gave %v, want %v", got, first)
	}
}

// A click on a variation makes it the first cell of the next, and a second click
// closes the sheet with it.
func TestVaryAndTake(t *testing.T) {
	r, now := mutated(t, "lorenz")
	parent := now()
	set(t, r, "mutate-sheet", "1")
	gridShot(t, r)
	if v := panelAt(t, r, "view-n"); v != "4" || !maps.Equal(parent, now()) {
		t.Fatalf("the sheet stands at GRID %s and %v", v, now())
	}
	h := &r.grid.hand
	if h.paths[0].key != "" || h.paths[15].key != "lorenz" || h.cells.Figure("lorenz", 0) {
		t.Error("the first cell is not the parent, or the last has no path of its own")
	}
	near, _ := h.cells.Own(6, "lorenz-r")
	set(t, r, "grid-focus", "7")
	want := now()
	if near != 0 && panelAt(t, r, "lorenz-r") == parent["lorenz-r"] {
		t.Error("the panel does not show cell G in focus")
	}
	set(t, r, "mutate-take", "1")
	if got := now(); !maps.Equal(got, want) || panelAt(t, r, "grid-focus") != "0" || panelAt(t, r, "mutate-sheet") != "1" {
		t.Errorf("taken, cell G gave %v, want %v", got, want)
	}

	// The same by hand, in the middle of the fourth cell of the first row.
	want = map[string]string{}
	r.mu.Lock()
	for id := range parent {
		want[id] = panelText(r, id)
	}
	maps.Copy(want, r.cellSetting(3))
	r.mu.Unlock()
	click := func() {
		t.Helper()
		for _, kind := range []string{"down", "up"} {
			if err := r.SceneAct(gridW, gridH, 1, gridW*7/8, gridH/8, kind, 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	click()
	if got := now(); !maps.Equal(got, want) {
		t.Errorf("clicked, cell D gave %v, want %v", got, want)
	}
	click()
	if panelAt(t, r, "mutate-sheet") != "0" || panelAt(t, r, "view-n") != "0" || !maps.Equal(now(), want) {
		t.Errorf("a second click left VARY %s, GRID %s and %v", panelAt(t, r, "mutate-sheet"), panelAt(t, r, "view-n"), now())
	}
	for range 4 {
		set(t, r, "mutate-back", "1")
	}
	if !maps.Equal(now(), parent) || panelAt(t, r, "view-n") != "0" {
		t.Errorf("all the way back is GRID %s and %v", panelAt(t, r, "view-n"), now())
	}
}

// panelText is control id's value on the panel, with r.mu held.
func panelText(r *Rack, id string) string { return r.ctls[r.byID[id]].Value }

func TestVaryIsInALinkAndEndsWithTheModel(t *testing.T) {
	r, _ := mutated(t, "torus")
	const cells = "B:R:2;C:r:0.8"
	if _, skipped, _, err := r.LinkLoad("#lorenz&vw=4&cs=B:r:30;C:s:12&mts=1", false); err != nil || len(skipped) > 0 {
		t.Fatal(err, skipped)
	}
	if panelAt(t, r, "mutate-sheet") != "1" || !r.mutate.Sheet() {
		t.Error("the link did not say the cells are variations")
	}
	if got := r.grid.hand.cells.Link("lorenz", 16, nil); got != "B:r:30;C:s:12" {
		t.Errorf("the link's cells are %q", got)
	}
	set(t, r, r.selector, "torus")
	if panelAt(t, r, "mutate-sheet") != "0" || panelAt(t, r, "view-n") != "0" {
		t.Error("another model left the sheet on")
	}
	if _, _, _, err := r.LinkLoad("#torus&vw=2&cs="+cells, false); err != nil {
		t.Fatal(err)
	}
	if panelAt(t, r, "mutate-sheet") != "0" || r.grid.hand.cells.Link("torus", 4, nil) != cells {
		t.Error("a link without VARY switched it on, or lost its cells")
	}
}

// A button that does nothing says why.
func TestMutateRefusesWithAReason(t *testing.T) {
	r, _ := mutated(t, "sprottb")
	for _, id := range []string{"mutate-random", "mutate-near", "mutate-sheet", "mutate-take"} {
		if err := r.Set(id, "1"); err == nil || !strings.Contains(err.Error(), "settings") {
			t.Errorf("%s on Sprott B says %v", id, err)
		}
	}
	set(t, r, r.selector, "turtle")
	if err := r.Set("mutate-sheet", "1"); err == nil {
		t.Error("the turtle has sixteen variations")
	}
	set(t, r, "mutate-random", "1")
}

// MUTATE and TAKE leave the view where it is, and RANDOM frames only a figure that
// is far from fitting.
func TestMutateLeavesTheView(t *testing.T) {
	o, err := NewOffline(20)
	if err != nil {
		t.Fatal(err)
	}
	o.SeedSet(3)
	if _, _, _, err := o.LinkLoad("lorenz", false); err != nil {
		t.Fatal(err)
	}
	frame := func() {
		t.Helper()
		for range 3 {
			if _, _, _, err := o.Frame(96, 54, nil, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	press := func(id string) {
		t.Helper()
		if err := o.Set(id, "1"); err != nil {
			t.Fatal(err)
		}
		frame()
	}
	frame()
	scale, mid := viewOf(o)
	for range 10 {
		press("mutate-near")
		if now, at := viewOf(o); math.Abs(now-scale) > 1e-9*scale || at != mid {
			t.Fatalf("MUTATE moved the view from %.4g at %.3g to %.4g at %.3g", scale, mid, now, at)
		}
	}
	moved := 0
	for range 12 {
		press("mutate-random")
		if now, _ := viewOf(o); now != scale {
			moved, scale = moved+1, now
		}
	}
	if moved == 0 || moved == 12 {
		t.Errorf("of 12 presses RANDOM framed the view %d times", moved)
	}
}
