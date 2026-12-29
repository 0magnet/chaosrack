package rackhost

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// cellLooks is how what tells c's value looks now: its display's text, its lit
// LEDs and lit name, and where its pointer stands.
type cellLooks struct {
	text, leds, name string
	angle            float64
	shown            bool // that anything of it does
}

func (r *Rack) cellLooks(c *racktui.Control) (l cellLooks) {
	if ro, ok := r.reads[c.ID]; ok {
		l.text, l.shown = strings.TrimSpace(r.pic.Items[ro.item].Text), true
	}
	if rg, ok := r.rings[c.ID]; ok {
		l.shown = true
		for _, item := range rg.leds {
			if item >= 0 && r.pic.Items[item].Glow != nil {
				l.leds += "*"
			} else {
				l.leds += "."
			}
		}
	}
	if or, ok := r.optRings[c.ID]; ok {
		l.shown = true
		for k, item := range or.items {
			if ink := r.pic.Items[item].Ink; ink != nil && *ink == or.lit {
				l.name = labelOf(c, c.Options[k])
			}
		}
	}
	if p, ok := r.ptrs[c.ID]; ok {
		l.angle, l.shown = *r.pic.Items[p.item].Angle, true
	}
	return l
}

// Every selector on the panel shows what it is turned to, on every model: its
// display reads the option, its ring lights that one place and its name.
func TestEverySelectorShowsItsChoice(t *testing.T) {
	r := newRack(t)
	for _, id := range []string{"sect-sw", "phys-sw"} {
		if err := r.Set(id, "1"); err != nil {
			t.Fatal(err)
		}
	}
	checked := map[string]bool{}
	check := func(model string, ids []string) {
		for _, id := range ids {
			i, ok := r.byID[id]
			if !ok || !r.ctls[i].IsSelect || id == r.selector || isFamily(id) || id == "lattice-src" || len(r.ctls[i].Options) < 2 {
				continue
			}
			c := &r.ctls[i]
			was := c.Value
			looks := map[cellLooks]string{}
			for _, o := range slices.Clone(c.Options) {
				if err := r.set(id, o); err != nil || c.Value != o {
					continue // the rack has a say in some
				}
				l := r.cellLooks(c)
				if !l.shown {
					break // no part of the panel says it
				}
				if ro, ok := r.reads[id]; ok {
					if want := strings.TrimSpace(dotsName(r.pic.Items[ro.item], r.displayed(c, o))); !strings.EqualFold(strings.TrimSpace(r.pic.Items[ro.item].Text), want) {
						if light, _ := r.cellLight(id); light == 1 {
							t.Errorf("%s: %s at %s reads %q, want %q", model, id, o, l.text, want)
						}
					}
				}
				if n := strings.Count(l.leds, "*"); l.leds != "" && n > 1 {
					t.Errorf("%s: %s at %s lights %s", model, id, o, l.leds)
				}
				if as, twice := looks[l]; twice {
					if light, _ := r.cellLight(id); light == 1 {
						t.Errorf("%s: %s looks the same at %q and %q: %+v", model, id, as, o, l)
					}
				}
				looks[l] = o
			}
			if err := r.set(id, was); err != nil {
				t.Errorf("%s: %v", id, err)
			}
			checked[id] = true
		}
	}
	check("panel", slices.Sorted(maps.Keys(r.outsideBox)))
	for _, model := range slices.Sorted(maps.Keys(r.cat.Banks)) {
		r.useBank(model)
		check(model, slices.Sorted(maps.Keys(r.inBank)))
	}
	t.Logf("%d selectors", len(checked))
}

// No cell of the bank has a selector's ring and a control with nothing to choose
// from: its display and list would have no names.
func TestEverySelectorRingHasNames(t *testing.T) {
	r := newRack(t)
	for model, b := range r.cat.Banks {
		for id, box := range b.Ctls {
			i, ok := r.byID[id]
			if !ok || r.ctls[i].IsSelect || r.ctls[i].IsSwitch {
				continue
			}
			if slices.ContainsFunc(b.Items, func(it *rackpic.Item) bool {
				return it != nil && strings.HasPrefix(it.Mark, "ring ") && strings.HasSuffix(it.Mark, " sel") && inside(it, box)
			}) {
				t.Errorf("%s: %s is a selector on the page and a number here", model, id)
			}
		}
	}
}

// The section's cells say what they are at dimmed, with their rings dark, until it
// is switched on.
func TestASwitchedCellLightsUp(t *testing.T) {
	r := newRack(t)
	if err := r.Set(r.selector, "lorenz"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"sect-axis", "sect-pos", "sect-dir"} {
		c := &r.ctls[r.byID[id]]
		if l := r.cellLooks(c); l.text == "" || strings.Contains(l.leds, "*") || r.pic.Items[r.reads[id].item].TextGlow != nil {
			t.Errorf("%s shows %+v with the section off", id, l)
		}
	}
	if err := r.Set("sect-sw", "1"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"sect-axis", "sect-pos", "sect-dir"} {
		c := &r.ctls[r.byID[id]]
		l := r.cellLooks(c)
		if l.text == "" || !strings.Contains(l.leds, "*") || r.pic.Items[r.reads[id].item].TextGlow == nil {
			t.Errorf("%s shows %+v with the section on", id, l)
		}
		t.Logf("%s reads %q", id, l.text)
		if it := r.pic.Items[r.reads[id].item]; it.FontFace == "" || it.Ink == nil {
			t.Errorf("%s has no type to be written in", id)
		}
	}
}

// Every dial with a display or a ring shows a new value on them, on every model.
func TestEveryDialShowsItsValue(t *testing.T) {
	r := newRack(t)
	for _, id := range []string{"sect-sw", "phys-sw"} {
		if err := r.Set(id, "1"); err != nil {
			t.Fatal(err)
		}
	}
	checked := map[string]bool{}
	var bare []string
	check := func(model string, ids []string) {
		for _, id := range ids {
			i, ok := r.byID[id]
			if !ok || checked[id] {
				continue
			}
			c := &r.ctls[i]
			if c.IsSelect || c.IsSwitch || c.IsText || c.Max <= c.Min {
				continue
			}
			checked[id] = true
			if light, _ := r.cellLight(id); light < 1 {
				continue
			}
			was, looks, values := c.Value, []cellLooks(nil), []string(nil)
			for _, share := range []float64{0.2, 0.8} {
				if err := r.set(id, strconv.FormatFloat(c.Min+share*(c.Max-c.Min), 'f', -1, 64)); err != nil {
					t.Errorf("%s: %s: %v", model, id, err)
				}
				looks, values = append(looks, r.cellLooks(c)), append(values, c.Value)
			}
			if err := r.set(id, was); err != nil {
				t.Errorf("%s: %v", id, err)
			}
			if v, err := strconv.ParseFloat(values[1], 64); err == nil && v > 0 && c.Min < 0 && r.inBank[id] && looks[1].text != "" && !strings.HasPrefix(looks[1].text, "+") {
				t.Errorf("%s: %s reads %q at %s, with no plus", model, id, looks[1].text, values[1])
			}
			switch a, b := looks[0], looks[1]; {
			case values[0] == values[1]: // the rack has a say in some
			case !a.shown:
				bare = append(bare, id)
			case a == b:
				t.Errorf("%s: %s looks the same at %s and %s: %+v", model, id, values[0], values[1], a)
			case a.text != "" && a.text == b.text:
				t.Errorf("%s: %s reads %q at %s and at %s", model, id, a.text, values[0], values[1])
			case a.leds != "" && a.leds == b.leds && strings.Contains(a.leds, "."): // FREQ, turned past its laps, has it full
				t.Errorf("%s: %s's ring stays at %s", model, id, a.leds)
			}
		}
	}
	check("panel", slices.Sorted(maps.Keys(r.outsideBox)))
	for _, model := range slices.Sorted(maps.Keys(r.cat.Banks)) {
		if model != "" { // no model: its cells are out of play
			r.useBank(model)
			check(model, slices.Sorted(maps.Keys(r.inBank)))
		}
	}
	t.Logf("%d dials; with nothing that shows a value: %v", len(checked), bare)
}

// The dials that do nothing now have dark displays and rings, and light up with
// what they wait for, reading as on the page.
func TestACellInPlayLightsUp(t *testing.T) {
	r := newRack(t)
	for _, q := range []struct{ id, set, off, on, reads string }{
		{"trail-slider", r.selector, "globe", "lorenz", "20000"},
		{"sweep-hi", "sweep-p", "0", "1", ""},
		{"bif-depth", "bif-drive", "0", "1", "0.330"},
		{"grid-focus", "view-n", "0", "2", "all"},
	} {
		if q.id == "bif-depth" {
			if err := r.Set(r.selector, "bifurcation"); err != nil {
				t.Fatal(err)
			}
		}
		c := &r.ctls[r.byID[q.id]]
		if err := r.Set(q.set, q.off); err != nil {
			t.Fatal(err)
		}
		if l := r.cellLooks(c); l.text != "" || strings.Contains(l.leds, "*") {
			t.Errorf("%s shows %+v with %s at %s", q.id, l, q.set, q.off)
		}
		if err := r.Set(q.set, q.on); err != nil {
			t.Fatal(err)
		}
		if l := r.cellLooks(c); l.text == "" || q.reads != "" && l.text != q.reads || !strings.Contains(l.leds, "*") {
			t.Errorf("%s shows %+v with %s at %s, want %q", q.id, l, q.set, q.on, q.reads)
		}
		if step, ok := r.stepText(c); ok && !strings.Contains(r.pic.Looks(r.pic.Ctls[q.id]), step+`"`) {
			t.Errorf("%s's step display shows none of %s: %s", q.id, step, r.pic.Looks(r.pic.Ctls[q.id]))
		}
	}
}

// A control that turns others with it leaves none of them showing what it was
// before.
func TestNoDisplayIsLeftBehind(t *testing.T) {
	r := newRack(t)
	left := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(r.pic.Ctls)) {
		i, ok := r.byID[id]
		if !ok || r.ctls[i].IsText || id == r.selector || id == controlspec.PowerID {
			continue
		}
		c := r.ctls[i]
		to := []string{strconv.FormatFloat(c.Max, 'f', -1, 64), strconv.FormatFloat(c.Min, 'f', -1, 64)}
		if c.IsSwitch {
			to = []string{"1", "0"}
		} else if c.IsSelect {
			to = c.Options[:min(len(c.Options), 4)]
		}
		for _, v := range append(slices.Clone(to), c.Value) {
			if r.Set(id, v) != nil {
				continue
			}
			r.mu.Lock()
			for other, ro := range r.reads {
				o := &r.ctls[r.byID[other]]
				if got, want := r.pic.Items[ro.item].Text, r.reading(ro, o); got != want && !left[other] {
					left[other] = true
					t.Errorf("%s = %s: %s says %q and is at %s, which is %q", id, v, other, got, o.Value, want)
				}
			}
			r.mu.Unlock()
		}
	}
}

// Every flow's INTG is the one setting: turned from another's, it shows it.
func TestAnotherFlowsIntegratorShows(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz")
	for _, want := range []string{"euler", "rk4"} {
		set(t, r, "aizawa"+dynamics.IntegratorSuffix, strconv.Itoa(slices.Index(dynamics.IntegratorNames, want)))
		if got := r.cellLooks(&r.ctls[r.byID["lorenz"+dynamics.IntegratorSuffix]]).text; got != want {
			t.Errorf("the Lorenz's INTG says %q for %s", got, want)
		}
	}
}
