package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// A control on another page of the bank is found by the search, which turns to it.
func TestTheSearchTurnsTheBank(t *testing.T) {
	r := sourcedRack(t, "ruttetra", "lorenz")
	first := ""
	for _, k := range attractor.InsideKnobs("lorenz") {
		if attractor.InsideKnobPlaced(k.ID) {
			first = k.ID
			break
		}
	}
	for _, id := range []string{first, attractor.RuttColor} {
		r.mu.Lock()
		for r.paging.page != 0 {
			r.bankTurn()
		}
		r.mu.Unlock()
		if r.inBank[id] {
			t.Fatalf("%s is on the first page", id)
		}
		at := r.PanelSearchShow(id)
		if at == "" || !r.inBank[id] || r.ctls[r.byID[id]].Loc != at {
			t.Errorf("%s is said to be at %q, and is in the bank: %v", id, at, r.inBank[id])
		}
		if at := r.PanelSearchShow(id); at != "" {
			t.Errorf("%s was there, and the bank was turned to %s", id, at)
		}
	}
	page := r.paging.page
	if at := r.PanelSearchShow("zoom"); at != "" || r.paging.page != page {
		t.Error("a control that is not of the bank turned it")
	}
}
