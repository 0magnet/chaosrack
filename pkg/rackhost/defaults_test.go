package rackhost

import (
	"strconv"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// A constant stands at its own default, which its knob may have no stop for, until it is
// turned. The Canard has no canard at -1.01.
func TestAConstantStandsAtItsDefault(t *testing.T) {
	r := newRack(t)
	off := 0
	for _, mode := range []string{"canard", "doublegyre", "deng", "hyperjia"} {
		set(t, r, r.selector, mode)
		for _, p := range dynamics.Constants(mode) {
			r.mu.Lock()
			got, def := r.knob(p.ID), r.ctls[r.byID[p.ID]].Def
			if run := r.flowValues()[p.Value]; run != float32(def) {
				t.Errorf("%s is run at %v and its default is %v", p.ID, run, def)
			}
			if shown, err := strconv.ParseFloat(r.value(p.ID), 64); err == nil && shown != def {
				off++
			}
			r.mu.Unlock()
			if got != def {
				t.Errorf("%s stands at %v and its default is %v", p.ID, got, def)
			}
		}
	}
	if off < 4 {
		t.Errorf("%d defaults lie off their knob's stops", off)
	}
	set(t, r, r.selector, "canard", "canard-a", "-1.02")
	r.mu.Lock()
	defer r.mu.Unlock()
	if got := r.knob("canard-a"); got != -1.02 {
		t.Errorf("turned to -1.02, it stands at %v", got)
	}
}
