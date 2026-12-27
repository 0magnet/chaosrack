package rackhost

import (
	"slices"
	"testing"
)

// modelCellSays is what the MODEL cell shows: its two pointers, the lit
// category and the readout.
func modelCellSays(r *Rack) (angles []float64, lit, name string) {
	box := r.pic.Ctls[r.selector]
	for _, it := range r.pic.Items {
		if it == nil || !inside(it, box) {
			continue
		}
		if it.Pointer() {
			angles = append(angles, *it.Angle)
		}
		if it.Text != "" && it.TextStroke != 0 {
			lit = it.Text
		}
	}
	return angles, lit, r.pic.Items[r.reads[r.selector].item].Text
}

func TestAModelIsShownInItsCellWithoutBeingChosen(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	was, litWas, nameWas := modelCellSays(r)
	model := r.model()
	if err := r.OptionShow(r.selector, "lorenz"); err != nil {
		t.Fatal(err)
	}
	if r.model() != model {
		t.Fatalf("showing Lorenz chose %s", r.model())
	}
	shown, lit, name := modelCellSays(r)
	if lit != "attr" || name != "Lorenz" || slices.Equal(shown, was) {
		t.Errorf("Lorenz is shown as %q, %q at %v", lit, name, shown)
	}
	if err := r.Set(r.selector, "lorenz"); err != nil {
		t.Fatal(err)
	}
	chosen, lit2, name2 := modelCellSays(r)
	if !slices.Equal(shown, chosen) || lit != lit2 || name != name2 {
		t.Errorf("shown %v %s %s, chosen %v %s %s", shown, lit, name, chosen, lit2, name2)
	}
	if err := r.OptionShow(r.selector, model); err != nil {
		t.Fatal(err)
	}
	if back, lit, name := modelCellSays(r); !slices.Equal(back, was) || lit != litWas || name != nameWas {
		t.Errorf("shown back it is %v %s %s, was %v %s %s", back, lit, name, was, litWas, nameWas)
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
