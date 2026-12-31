package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// Each key beside a knob does what is printed on it, and not a step of the knob.
func TestTheSmallKeysDoWhatTheySay(t *testing.T) {
	r := presetRack(t, mapStore{})
	set(t, r, r.selector, "globe")
	for _, c := range []struct{ title, id, want string }{
		{"SUM — ", "scope-chan", "2"}, {"X-Y — ", "scope-chan", "3"}, {"IN 1 — ", "scope-chan", "0"},
		{"− — slope: ", "scope-slope", "1"}, {"norm — sweep mode: ", "scope-tmode", "1"},
		{"env — envelope: lit, Gen 2", "gen-y-env", "rpt"}, {"env — envelope: lit, Gen 2", "gen-y-env", "off"},
		{"solo — solo: lit, Gen 3", "gen-solo", "z"}, {"solo — solo: lit, Gen 3", "gen-solo", ""},
		{"P33 — ", "phosphor", "9"}, {"P1 — ", "phosphor", "2"},
		{"Werckmeister III — ", "syn-scal", "wrk3"},
		{"O — O: overlay", "grid-ovl", "1"}, {"T — T: tile", "grid-ovl", "0"},
	} {
		itemClick(t, r, c.title)
		if got := valueNow(r, c.id); got != c.want {
			t.Errorf("%q leaves %s at %q, want %q", c.title, c.id, got, c.want)
		}
	}
	set(t, r, "gen-x-freq", "34.4") // G3, and a little
	itemClick(t, r, "Gen X — set note C# ")
	if got, want := valueNow(r, "gen-x-freq"), "28"; got != want {
		t.Errorf("C# puts Gen 1 at %s, want %s", got, want)
	}
	set(t, r, "rotation-controls-y", "2")
	itemClick(t, r, "Normalize X+ ")
	if _, err := r.Scene(64, 48, 1); err != nil {
		t.Fatal(err)
	}
	want := attractor.NormalPose(0, false)
	for i, a := range r.scene.angle {
		if d := math.Remainder(a-float64(want[i]), 2*math.Pi); math.Abs(d) > 1e-3 {
			t.Errorf("Normalize X+ leaves the pose at %v, want %v", r.scene.angle, want)
			break
		}
	}
	if got := valueNow(r, "rotation-controls-y"); got != "0" {
		t.Errorf("Normalize leaves the model turning at %s", got)
	}
}

// A bank with fewer parts than the last leaves no key past the panel's end.
func TestNoKeyIsLeftPastTheBank(t *testing.T) {
	r := newRack(t)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.keysAt = append(r.keysAt, panelKeyAt{item: len(r.pic.Items) + 5})
	r.useBank("lorenz")
	for _, k := range r.keysAt {
		if k.item >= len(r.pic.Items) {
			t.Errorf("a key at %d of %d parts", k.item, len(r.pic.Items))
		}
	}
}
