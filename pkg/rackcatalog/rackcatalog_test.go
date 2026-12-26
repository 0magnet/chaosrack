package rackcatalog

import "testing"

// TestTheCatalogIsAWholeRack fails on a capture that came back short: one
// taken from a page still building had a dozen modules missing, and nothing
// that reads the catalog minded. A change to the rack that really does add or
// remove a module or a bay changes these numbers with it.
func TestTheCatalogIsAWholeRack(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	const modules, bays = 47, 15
	if len(c.Modules) != modules {
		t.Errorf("%d modules, want %d", len(c.Modules), modules)
	}
	if len(c.Manual) != bays {
		t.Errorf("%d bays in the manual, want %d", len(c.Manual), bays)
	}
	if len(c.Controls) < 500 {
		t.Errorf("only %d controls", len(c.Controls))
	}
	if len(c.Banks) < 75 {
		t.Errorf("only %d models' banks", len(c.Banks))
	}
	// A narrower window captures every control too small.
	if w := c.Picture.W; w < 1840 || w > 1856 {
		t.Errorf("the panel is %.0f wide, want the 1848 of a window of 1920x1080", w)
	}
	// The Mixer and the Mod matrix fill their bay between them.
	routing := 0
	for _, m := range c.Modules {
		if m.Section == "mod" {
			routing += m.Slots
		}
	}
	if routing != c.SlotsPerRow {
		t.Errorf("the Mixer and Mod take %d of their bay's %d slots", routing, c.SlotsPerRow)
	}
	for model, b := range c.Banks {
		// The model selector and the measure and touch switches at the least;
		// a terminal model leaves every cell of its bank dormant.
		if len(b.Ctls) < 3 || len(b.Items) == 0 {
			t.Errorf("%s: a bank of %d controls and %d items", model, len(b.Ctls), len(b.Items))
		}
	}
}
