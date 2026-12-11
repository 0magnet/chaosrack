package controlsurface

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// The text controls a model takes, which the page's picture does not place,
// get cells of their own in the model's bank, and go when the model does.
func TestAModelsTextControlsGetCells(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(r)
	if err != nil {
		t.Fatal(err)
	}
	shown := func(id string) bool {
		for ci := range s.Layout.Cells {
			if i := s.Shown(ci); i >= 0 && s.Controls[i].ID == id {
				return true
			}
		}
		return false
	}
	if shown("custom-eq-0") {
		t.Fatal("an equation is on the surface before Custom is chosen")
	}
	sel, ok := s.Index("bay-visual-0-sel-all")
	if !ok {
		t.Fatal("no model selector")
	}
	if err := s.Set(sel, "custom"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Refresh(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"custom-eq-0", "custom-eq-1", "custom-eq-2"} {
		if !shown(id) {
			t.Errorf("%s is not on the surface with Custom chosen", id)
		}
	}
	if err := s.Set(sel, "lorenz"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Refresh(); err != nil {
		t.Fatal(err)
	}
	if shown("custom-eq-0") {
		t.Error("an equation stays on the surface after Custom is let go")
	}
}
