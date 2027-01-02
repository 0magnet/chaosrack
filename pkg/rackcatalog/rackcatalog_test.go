package rackcatalog

import (
	"fmt"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// TestTheCatalogIsAWholeRack fails on a capture that came back short: one
// taken from a page still building had a dozen modules missing, and nothing
// that reads the catalog minded. A change to the rack that really does add or
// remove a module or a bay changes these numbers with it.
func TestTheCatalogIsAWholeRack(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	const modules, bays = 61, 19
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
		// The model selector and the measure switch at the least, as Video has: LAYER
		// stands where the others have the touch switch. A terminal model leaves every
		// cell of its bank dormant.
		if len(b.Ctls) < 2 || len(b.Items) == 0 {
			t.Errorf("%s: a bank of %d controls and %d items", model, len(b.Ctls), len(b.Items))
		}
	}
}

// TestTheDisplaysAreFewParts fails on a dot matrix display of a size of its own: each
// size is a part to buy and a cutout to mill. The sizes are pkg/attractor's
// displaysize.go, and a place that needs another is listed here with why.
func TestTheDisplaysAreFewParts(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	const label, full, half, line, lineMore = 8, 8, 4, 18, 36
	// The lines of the TV and the Radio say what plays.
	lines := 0
	odd, place := map[string]int{}, map[string]string{}
	check := func(where string, it *rackpic.Item) {
		if it == nil || it.FontFace != "dmd" {
			return
		}
		switch n := it.DotChars; {
		case it.Vertical != 0 && n == label && len([]rune(it.Text)) <= n, it.Vertical == 0 && n == full:
		case it.Vertical == 0 && n == half && halfDisplayPlace(c, it):
		case it.Vertical == 0 && (n == line || n == lineMore):
			lines++
		default:
			size := fmt.Sprintf("%d characters, upright %v, %.0f by %.0f", n, it.Vertical != 0, it.W, it.H)
			odd[size]++
			place[size] = fmt.Sprintf("%s %q at %.0f, %.0f", where, it.Text, it.X, it.Y)
		}
	}
	for _, it := range c.Picture.Items {
		check("the panel's", it)
	}
	if lines != 8 {
		t.Errorf("%d long lines, want the TV's four and the Radio's four", lines)
	}
	lines = 0
	for model, b := range c.Banks {
		for _, it := range b.Items {
			check(model+"'s", it)
		}
	}
	if lines != 0 {
		t.Errorf("%d long lines in the models' banks", lines)
	}
	for size, n := range odd {
		t.Errorf("%d displays of another size: %s, as %s", n, size, place[size])
	}
}

// halfDisplayPlace reports whether it stands where a half display may: under the
// model's monitor, whose width four of them share, over the four switches there and
// in a model's line of short readouts.
func halfDisplayPlace(c *Catalog, it *rackpic.Item) bool {
	if it.Mark == "mro" {
		return true
	}
	for _, id := range []string{"pong-score-l", "pong-score-r", "bounce-kicks"} {
		if it.Mark == "led "+id {
			return true
		}
	}
	for _, id := range []string{"bay-visual-0-mon-on", "model-sw-0", "model-sw-1", "model-sw-2"} {
		if b, ok := c.Picture.Ctls[id]; ok && it.X < b[0]+b[2] && it.X+it.W > b[0] && it.Y+it.H > b[1]-4 && it.Y < b[1]+b[3] {
			return true
		}
	}
	return false
}
