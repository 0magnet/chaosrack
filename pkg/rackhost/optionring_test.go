package rackhost

import "testing"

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
