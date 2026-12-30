package rackhost

import (
	"fmt"
	"testing"
)

// modelCellSays is what the MODEL cell shows: its small knob's angle, the lit
// places of its ring, and its two displays.
func modelCellSays(r *Rack) (angle float64, lit []int, category, name string) {
	for n, i := range r.rings[r.selector].leds {
		if i >= 0 && r.pic.Items[i].Glow != nil {
			lit = append(lit, n)
		}
	}
	m := r.modelAt[r.selector]
	return *r.pic.Items[m.pointer].Angle, lit, r.pic.Items[m.category].Text, r.pic.Items[m.name].Text
}

func TestAModelIsShownInItsCellWithoutBeingChosen(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	says := func() string { return fmt.Sprint(modelCellSays(r)) }
	was, model := says(), r.model()
	if err := r.OptionShow(r.selector, "clifford"); err != nil {
		t.Fatal(err)
	}
	if r.model() != model {
		t.Fatalf("showing Clifford chose %s", r.model())
	}
	if _, _, category, name := modelCellSays(r); category != "Maps" || name != "Clifford" {
		t.Errorf("Clifford is shown as %q, %q", category, name)
	}
	shown := says()
	if err := r.Set(r.selector, "clifford"); err != nil {
		t.Fatal(err)
	}
	if chosen := says(); shown != chosen {
		t.Errorf("shown %s, chosen %s", shown, chosen)
	}
	if err := r.OptionShow(r.selector, model); err != nil {
		t.Fatal(err)
	}
	if back := says(); back != was {
		t.Errorf("shown back it is %s, was %s", back, was)
	}
	if r.OptionShow(r.selector, "no such model") == nil {
		t.Error("a model that is not there was shown")
	}
}

// Each category's models stand together in the selector, so a heading is
// said once in its list.
func TestTheModelsStandUnderTheirHeadings(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	hs := r.OptionHeadings(r.selector)
	if len(hs) == 0 || hs[0] != "" {
		t.Fatalf("the headings begin %q", hs)
	}
	seen := map[string]bool{}
	for i, h := range hs {
		if i > 0 && h == "" {
			t.Errorf("option %d stands under no heading", i)
		}
		if i > 0 && h != hs[i-1] && seen[h] {
			t.Errorf("%s is headed twice", h)
		}
		seen[h] = true
	}
	if r.OptionHeadings("phosphor") != nil {
		t.Error("a selector of tubes has headings")
	}
}
