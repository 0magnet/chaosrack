package attractor

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// What links, patches and MIDI maps hold of the models: a parameter by its id
// or its place in its model's list, a sweep by its position on the dial. A
// parameter may be added at the end of a model's list. A sweep may not be
// added at all (ModelKnob.Unswept), as the colorings stand after them.
//
// testdata/modelknobs.txt is the models of December 2026. A model added since
// needs no line there.
func TestModelKnobsStayWhereLinksHoldThem(t *testing.T) {
	file, err := os.ReadFile("testdata/modelknobs.txt")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for l := range strings.Lines(string(file)) {
		f := strings.Fields(l)
		if len(f) == 0 || f[0] == "#" {
			continue
		}
		checked++
		if key, ok := strings.CutSuffix(f[0], "~"); ok {
			ids, _ := GridSweepTargets(key, false)
			if i := slices.Index(ids, SweepLoop); i >= 0 {
				if i != len(ids)-1 {
					t.Errorf("%s: the loops are not last, where they move nothing: %v", key, ids)
				}
				ids = slices.Delete(ids, i, i+1)
			}

			// The two colorings and the numeric color settings follow them.
			tail := len(ids) - len(GridColorParams)
			if ids[tail-2] != SweepSrc || ids[tail-1] != SweepMap || ids[tail] != GridColorParams[0].ID {
				t.Errorf("%s: the colorings have moved: %v", key, ids)
			}
			if got := ids[1 : tail-2]; !slices.Equal(got, f[1:]) {
				t.Errorf("%s sweeps %v, links hold %v", key, got, f[1:])
			}
			continue
		}
		key := strings.TrimSuffix(f[0], ":")
		var got []string
		for _, p := range ModelParams(key) {
			got = append(got, p.ID)
		}
		if n := len(f) - 1; len(got) < n || !slices.Equal(got[:n], f[1:]) {
			t.Errorf("%s has parameters %v, links hold %v", key, got, f[1:])
		}
	}
	if checked < 100 {
		t.Fatalf("only %d lines read", checked)
	}
}

func TestModelsAreDescribed(t *testing.T) {
	n := 0
	for _, g := range modelGroups {
		for _, m := range g.Models {
			n++
			if m.Key == "" || m.Label == "" {
				t.Errorf("%s: a model with the key %q and the label %q", g.Label, m.Key, m.Label)
			}
			for _, k := range m.Knobs {
				if k.Def < k.Min || k.Def > k.Max || k.Step <= 0 {
					t.Errorf("%s: %s starts at %v in %v..%v by %v", m.Key, k.ID, k.Def, k.Min, k.Max, k.Step)
				}
			}
		}
	}
	if n != len(modelsByKey) {
		t.Errorf("%d models listed under %d keys", n, len(modelsByKey))
	}
}
