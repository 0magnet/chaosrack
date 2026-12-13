package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackpic"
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

// Every Sprott family member keeps "attr" lit on MODEL's category ring.
func TestAFamilyMemberKeepsItsCategoryLit(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "sprotta")
	attr := func() *rackpic.Item {
		r.mu.Lock()
		defer r.mu.Unlock()
		for _, it := range r.pic.Items[r.outside:] {
			if it != nil && it.Text == "attr" {
				return it
			}
		}
		return nil
	}
	lit := attr()
	if lit == nil || lit.TextGlow == nil {
		t.Fatal("no lit attr for sprotta")
	}
	for _, m := range []string{"sprottb", "sprottj", "sprotts"} {
		set(t, r, "fam-sprott", m)
		it := attr()
		if it == nil || *it.Ink != *lit.Ink || it.TextGlow == nil {
			t.Errorf("%s: attr is not lit", m)
		}
	}
}
