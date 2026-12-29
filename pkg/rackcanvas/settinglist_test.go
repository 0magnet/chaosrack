package rackcanvas

import (
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/progterm/glterm"
)

// A click on the display of any selector in the model bank opens the list of its
// options with the present one in it, Escape and a click beside close it, and a
// row chooses: the named dials of the models as well as the rack's selectors.
func TestEverySettingOfAModelHasItsList(t *testing.T) {
	b := fingerBenchNew(t)
	models, _ := b.c.surf.Index(modelSelector)
	opened := map[string]bool{}
	for _, model := range []string{"vibration", "algebraic", "basins", "bands", "turtle", "lorenz"} {
		if !slices.Contains(b.c.surf.Controls[models].Options, model) {
			t.Fatalf("no model %s", model)
		}
		b.c.set(models, model)
		b.draw()
		for i := range b.c.surf.Controls {
			ctl := &b.c.surf.Controls[i]
			box, shown := b.c.surf.Picture.Ctls[ctl.ID]
			if !shown || !ctl.IsSelect || ctl.Module != b.c.surf.Controls[models].Module && !strings.HasPrefix(ctl.ID, model+"-") || i == models || opened[ctl.ID] {
				continue
			}
			b.c.probePlace(ctl.ID)
			b.c.Draw(b.size, 1)
			ro := b.c.selectorReadout(i)
			if ro.Empty() {
				t.Errorf("%s: %s has no display in %v", model, ctl.ID, box)
				continue
			}
			x, y := float64(ro.Min.X+ro.Max.X)/2, float64(ro.Min.Y+ro.Max.Y)/2
			click := func() {
				b.mouse(glterm.Press, x, y)
				b.mouse(glterm.Release, x, y)
			}
			was := ctl.Value
			click()
			if b.c.list == nil || b.c.list.id != ctl.ID {
				t.Errorf("%s: a click on %s's display opened no list", model, ctl.ID)
				b.c.listClose()
				continue
			}
			b.c.Draw(b.size, 1)
			if l := b.c.list; l.drawn.value != was || len(l.rows) < len(ctl.Options) {
				t.Errorf("%s: %s's list marks %q of %d rows, want %q", model, ctl.ID, l.drawn.value, len(l.rows), was)
			}
			b.c.Key(glterm.KeyEvent{Key: glterm.KeyEscape})
			if b.c.list != nil || ctl.Value != was {
				t.Errorf("%s: Escape left %s's list, or chose", model, ctl.ID)
			}
			click()
			b.at = b.at.Add(listDeafFor * 2)
			b.c.Draw(b.size, 1)
			last := len(ctl.Options) - 1
			rx, ry := b.rowAt(last)
			b.mouse(glterm.Press, rx, ry)
			b.mouse(glterm.Release, rx, ry)
			if b.c.list != nil || ctl.Value != ctl.Options[last] {
				t.Errorf("%s: a row of %s's list left it at %s", model, ctl.ID, ctl.Value)
				b.c.listClose()
			}
			opened[ctl.ID] = true
			b.at = b.at.Add(listDeafFor * 2)
		}
	}
	if !opened["vibration-form"] {
		t.Error("vibration-form was not tried")
	}
	t.Logf("%d lists", len(opened))
}

// Every display of the panel that names a selector's option opens that
// selector's list, where two share a cell too.
func TestEveryDisplayWithANameHasItsList(t *testing.T) {
	b := fingerBenchNew(t)
	models, _ := b.c.surf.Index(modelSelector)
	displays := b.c.surf.Rack().(SelectorDisplays)
	tried := map[string]bool{}
	for i := range b.c.surf.Controls {
		ctl := &b.c.surf.Controls[i]
		if _, shown := displays.SelectorDisplay(ctl.ID); !shown || i == models {
			continue
		}
		b.c.probePlace(ctl.ID)
		b.c.Draw(b.size, 1)
		ro := b.c.selectorReadout(i)
		x, y := float64(ro.Min.X+ro.Max.X)/2, float64(ro.Min.Y+ro.Max.Y)/2
		b.mouse(glterm.Press, x, y)
		b.mouse(glterm.Release, x, y)
		if b.c.list == nil || b.c.list.id != ctl.ID {
			t.Errorf("a click on %s's display opened %+v", ctl.ID, b.c.list)
		}
		b.c.listClose()
		b.at = b.at.Add(listDeafFor * 2)
		tried[ctl.ID] = true
	}
	for _, id := range []string{"syn-body", "gen-y-out", "gen-y-wave", "bg-visual"} {
		if !tried[id] {
			t.Errorf("%s has no display of its own", id)
		}
	}
	t.Logf("%d displays", len(tried))
}

// Two controls in one cell have a knob each: the large one the first, and the
// small one over it the other.
func TestTwoControlsInACellHaveAKnobEach(t *testing.T) {
	b := fingerBenchNew(t)
	for _, cell := range [][2]string{{"tm-steps", "tm-root"}, {"syn-str", "syn-body"}, {"gen-y-lvl", ""}} {
		i, _ := b.c.surf.Index(cell[0])
		b.c.probePlace(cell[0])
		b.c.Draw(b.size, 1)
		box := b.c.surf.Picture.Ctls[cell[0]]
		var bodies [][3]float64 // left edge, middle, width
		for _, it := range b.c.surf.Picture.Items {
			if it != nil && it.Round != 0 && it.Fill != nil && !it.Pointer() && it.W >= pageWheelKnobAtLeast && itemIn(it.X+it.W/2, it.Y+it.H/2, box) {
				bodies = append(bodies, [3]float64{it.X + 1, it.Y + it.H/2, it.W})
			}
		}
		slices.SortFunc(bodies, func(p, q [3]float64) int { return int(q[2] - p[2]) })
		if len(bodies) == 0 {
			t.Fatalf("no knob in %s's cell", cell[0])
		}
		if got := b.c.pageControlAt(bodies[0][0], bodies[0][1]); got != i {
			t.Errorf("the large knob of %s's cell is %s's", cell[0], b.c.surf.Controls[got].ID)
		}
		if cell[1] == "" {
			continue
		}
		if got := b.c.pageControlAt(bodies[len(bodies)-1][0], bodies[len(bodies)-1][1]); b.c.surf.Controls[got].ID != cell[1] {
			t.Errorf("the small knob of %s's cell is %s's (%d bodies)", cell[0], b.c.surf.Controls[got].ID, len(bodies))
		}
	}
}

// A click on a dial's display types a value into it, as on the page.
func TestADialsDisplayIsTypedInto(t *testing.T) {
	b := fingerBenchNew(t)
	c := b.c
	i, _ := c.surf.Index("lorenz-b")
	models, _ := c.surf.Index(modelSelector)
	c.set(models, "lorenz")
	b.draw()
	c.probePlace("lorenz-b")
	c.Draw(b.size, 1)
	box, rack := c.surf.Picture.Ctls["lorenz-b"], c.surf.Rack().(ReadoutStepper)
	for _, it := range c.surf.Picture.Items {
		if it == nil || it.DotChars == 0 || !itemIn(it.X+it.W/2, it.Y+it.H/2, box) {
			continue
		}
		if id, _, ok := rack.ReadoutAt(it.X+it.W/2, it.Y+it.H/2); !ok || id != "lorenz-b" {
			continue
		}
		at := middleOf(c.pageToDevice(it.X, it.Y, it.W, it.H))
		b.mouse(glterm.Press, at[0], at[1])
		b.mouse(glterm.Release, at[0], at[1])
		if c.edit == nil || c.edit.control != i {
			t.Fatal("a click on lorenz-b's display opened no field")
		}
		c.edit.buf = []rune("3")
		c.Key(glterm.KeyEvent{Key: glterm.KeyEnter})
		if got := c.surf.Controls[i].Value; got != "3" {
			t.Errorf("3 typed into lorenz-b left it at %s", got)
		}
		return
	}
	t.Fatal("lorenz-b has no display")
}
