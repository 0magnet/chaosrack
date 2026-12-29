package rackhost

import (
	"strings"
	"testing"
)

// Style's KNOB ring lights the style chosen and keeps every word where it
// is, as the page does; it once wrote the new style over "std".
func TestAnOptionRingLightsTheChoice(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	rg, ok := r.optRings["knob-style"]
	if !ok {
		t.Fatal("no ring for knob-style")
	}
	if err := r.Set("knob-style", "gold"); err != nil {
		t.Fatal(err)
	}
	p, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"std", "flat", "vint", "chrm", "gold", "carb"}
	for k, item := range rg.items {
		it := p.Items[item]
		if it.Text != want[k] {
			t.Errorf("word %d says %q, want %q", k, it.Text, want[k])
		}
		if lit := *it.Ink == rg.lit; lit != (want[k] == "gold") {
			t.Errorf("%q lit %v", it.Text, lit)
		}
	}
}

// The page's lit word keeps its glow when the choice moves; the glow once
// stayed on the word captured as lit.
func TestAnOptionRingMovesTheGlowWithTheChoice(t *testing.T) {
	r := newRack(t)
	rg := r.optRings["knob-style"]
	if rg.litGlow == nil {
		t.Fatal("knob-style's lit word has no glow")
	}
	set(t, r, "knob-style", "gold")
	p, err := r.Picture()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range rg.items {
		it := p.Items[item]
		if glows := it.TextGlow != nil; glows != (it.Text == "gold") {
			t.Errorf("%q glows %v", it.Text, glows)
		}
	}
}

// A scope's range switches light the number set round the knob, and say the whole
// of it on their display.
func TestARangeSwitchLightsItsNumber(t *testing.T) {
	r := newRack(t)
	for _, id := range []string{"scope-time", "scope-volts"} {
		rg, ok := r.optRings[id]
		if !ok {
			t.Errorf("no ring for %s", id)
			continue
		}
		c := &r.ctls[r.byID[id]]
		for k, v := range c.Options {
			if err := r.Set(id, v); err != nil {
				t.Fatal(err)
			}
			for n, item := range rg.items {
				if lit := *r.pic.Items[item].Ink == rg.lit; lit != (n == k) {
					t.Errorf("%s at %s: %q lit %v", id, labelOf(c, v), r.pic.Items[item].Text, lit)
				}
			}
			if ro, ok := r.reads[id]; !ok || strings.TrimSpace(r.pic.Items[ro.item].Text) == "" {
				t.Errorf("%s at %s has nothing on its display", id, labelOf(c, v))
			}
		}
	}
}
