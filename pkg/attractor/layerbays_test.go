package attractor

import (
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/racksurface"
)

// The bay of layer 1 has the knobs where bay 1 has them, without LAYER and the turn of the
// model inside, which its View has no part in. That of layer 2 has the model inside first
// and its knobs after it.
func TestTheBaysOfTheLayersHaveTheirKnobs(t *testing.T) {
	var cells []LayerBayCell
	for _, c := range []BankSpot{{0, 0}, {0, 1}, {0, 10}, {0, 11}, {0, 23}, {0, 24}, {0, 27}, {1, 0}, {1, 1}} {
		id := map[int]string{0: "bay-cat", 1: "cube-open", 10: BankSource, 11: BankInside, 23: InsideLayer, 24: InsideX, 27: "mo-spd"}[c.At]
		cells = append(cells, LayerBayCell{ID: id, Page: c.Page, At: c.At})
	}
	none := BankSpot{BankNoPage, 0}
	if got, want := LayerBayPlaces(InsideLayerOuter, cells), []BankSpot{{0, 0}, {0, 1}, {0, 10}, {0, 11}, none, none, {0, 27}, {1, 0}, {1, 1}}; !slices.Equal(got, want) {
		t.Errorf("layer 1 has them at %v, want %v", got, want)
	}
	var inner []LayerBayCell
	for i, id := range []string{"bay-cat", InsideSize, InsideFrame, BankSource, BankInside, "inside-globe-lat", InsidePosX, "water-rain", "mo-lvl", "spect-win"} {
		inner = append(inner, LayerBayCell{ID: id, At: i, Idle: id == "water-rain"})
	}
	if got, want := LayerBayPlaces(InsideLayerInner, inner), []BankSpot{none, none, {0, 1}, none, {0, 0}, {0, 2}, none, none, none, {0, 3}}; !slices.Equal(got, want) {
		t.Errorf("layer 2 has them at %v, want %v", got, want)
	}
	for _, m := range InsideModels("") {
		n := 2
		for _, k := range InsideKnobs(m) {
			if InsideKnobPlaced(k.ID) {
				n++
			}
		}
		if n > LayerBayPositions {
			t.Errorf("%s inside has %d cells", m, n)
		}
	}
}

// Both are away until a record has them on the rack, where they stand under bay 1.
func TestTheBaysOfTheLayersAreAwayAtFirst(t *testing.T) {
	var items []racksurface.Item
	for i, m := range rackModules {
		items = append(items, racksurface.Item{Key: m.Key(), Section: m.Section, Slots: 2 + i%3})
	}
	made := RackArrange(items, nil, "")
	for _, k := range []string{secLayerOuter + "#0", secLayerInner + "#0"} {
		if !made.Edit.Away[k] || slices.Contains(made.Keys, k) {
			t.Errorf("%s is on the rack as it is made", k)
		}
	}
	if !made.Edit.AsMade() {
		t.Error("the rack as it is made is not said to be")
	}
	e := made.Edit
	e.PutAway(secLayerInner+"#0", false)
	if e.AsMade() {
		t.Error("with a bay more the rack is said to be as it is made")
	}
	now := RackArrange(items, nil, e.Record())
	if at := slices.Index(now.Keys, secLayerInner+"#0"); at < 0 || at > slices.Index(now.Keys, secDisplay+"#0") {
		t.Errorf("put back it stands at %d of %v", at, now.Keys)
	}
	if old := RackArrange(items, nil, bayOrderMark+",display#0"); !old.Edit.AsMade() {
		t.Error("a record from before them has them on the rack")
	}
}
