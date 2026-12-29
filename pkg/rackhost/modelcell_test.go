package rackhost

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// A family's member keeps its category on the MODEL cell, and is named there.
func TestAFamilyMemberKeepsItsCategoryLit(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "sprotta")
	_, lit, category, _ := modelCellSays(r)
	if len(lit) != 1 || category != "Sprott" {
		t.Fatalf("sprotta has %v lit and says %q", lit, category)
	}
	for _, m := range []string{"sprottb", "sprottj", "sprotts"} {
		set(t, r, "fam-sprott", m)
		if _, now, category, name := modelCellSays(r); !slices.Equal(now, lit) || category != "Sprott" || name != attractor.ModelLabel(m) {
			t.Errorf("%s: %v lit, says %q, %q", m, now, category, name)
		}
	}
}

// The buttons step the models round and round by way of OFF, and 0 goes to the
// first of the category.
func TestTheModelButtonsStepTheModels(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "clifford")
	first, last := r.ctls[r.byID[r.selector]].Options[1], ""
	if options := r.ctls[r.byID[r.selector]].Options; options[0] == "" {
		last = options[len(options)-1]
	}
	for _, step := range []struct{ press, want string }{
		{attractor.SelectNext, "dejong"},
		{attractor.SelectPrevious, "clifford"},
		{attractor.SelectFirst, "henon"},
		{first, first},
		{attractor.SelectPrevious, ""},
		{attractor.SelectPrevious, last},
		{attractor.SelectNext, ""},
		{attractor.SelectNext, first},
	} {
		if !r.press("set " + r.selector + "=" + step.press) {
			t.Fatalf("%s: no such button", step.press)
		}
		if got := r.value(r.selector); got != step.want {
			t.Fatalf("%s went to %q, want %q", step.press, got, step.want)
		}
	}
}

func TestTheModelCellSaysOff(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "")
	if _, lit, category, name := modelCellSays(r); category != "off" || name != "off" || !slices.Equal(lit, []int{0}) {
		t.Errorf("at OFF: %v lit, %q, %q", lit, category, name)
	}
}

// A link from before the flows and the maps were divided opens the model it did.
func TestEveryOldModelLinkOpensItsModel(t *testing.T) {
	listed, err := os.ReadFile("../attractor/testdata/models-one-category.tsv")
	if err != nil {
		t.Fatal(err)
	}
	r := newRack(t)
	for line := range bytes.Lines(listed) {
		key, _, _ := strings.Cut(string(line), "\t")
		if err := r.ModelSelect(key); err != nil {
			t.Errorf("%s: %v", key, err)
		} else if r.model() != key && key != "lattice" {
			t.Errorf("#%s plays %s", key, r.model())
		}
	}
}
