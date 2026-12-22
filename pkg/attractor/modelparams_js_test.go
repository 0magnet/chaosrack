//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"
	"testing"
)

// Every parameter has the variable its control writes, at the default its
// descriptor gives, and no variable is listed for a parameter there is not.
func TestModelKnobsHaveTheirVariables(t *testing.T) {
	listed := map[string]bool{}
	for mode, ps := range attractorParams {
		for _, p := range ps {
			listed[p.ID] = true
			switch {
			case p.Value == nil:
				t.Errorf("%s: %s has no variable (paramValues)", mode, p.ID)
			case *p.Value != p.Def && !strings.HasSuffix(p.ID, "-intg"):
				t.Errorf("%s: %s is at %v, its default is %v", mode, p.ID, *p.Value, p.Def)
			}
		}
	}
	for id := range paramValues {
		if !listed[id] {
			t.Errorf("paramValues has %s, which is no model's parameter", id)
		}
	}
}

// ModViewRows are the page's matrix rows for the view, in its order, with
// the controls and reaches its routes use.
func TestModViewRowsAreThePages(t *testing.T) {
	if len(ModViewRows) != len(modMxViewCols) {
		t.Fatalf("%d view rows, the page has %d", len(ModViewRows), len(modMxViewCols))
	}
	for i, row := range ModViewRows {
		if c := modMxViewCols[i]; row.ID != c.id || row.Label != c.label {
			t.Errorf("row %d is %s %q, the page's is %s %q", i, row.ID, row.Label, c.id, c.label)
		}
		found := false
		for _, vt := range viewModTargets {
			if vt.id == row.ID {
				found = true
				if row.Control != vt.anchor || row.Min != vt.min || row.Max != vt.max {
					t.Errorf("%s moves %s over %v..%v, the page's %s over %v..%v",
						row.ID, row.Control, row.Min, row.Max, vt.anchor, vt.min, vt.max)
				}
			}
		}
		if !found {
			t.Errorf("%s is no route the page has", row.ID)
		}
	}
}
