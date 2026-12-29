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
