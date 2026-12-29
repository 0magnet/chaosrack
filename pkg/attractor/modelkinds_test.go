package attractor

import (
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// modelsOneCategory are the models as they stood before the flows and the maps
// were divided by kind: each key and its category, in the selector's order.
func modelsOneCategory(t *testing.T) (listed [][2]string) {
	t.Helper()
	b, err := os.ReadFile("testdata/models-one-category.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(b)) {
		key, cat, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok {
			t.Fatalf("a line with no category: %q", line)
		}
		listed = append(listed, [2]string{key, cat})
	}
	return listed
}

func TestEveryFlowAndMapIsOfOneKind(t *testing.T) {
	kinds := map[string][]string{}
	for _, g := range Catalog() {
		for _, m := range g.Models {
			kinds[m.Key] = append(kinds[m.Key], g.Label)
		}
	}
	for _, m := range modelsOfEquations {
		if len(kinds[m.Key]) != 1 {
			t.Errorf("%s stands in %d categories: %v", m.Key, len(kinds[m.Key]), kinds[m.Key])
		}
	}
}

// An old link names its model by its key and nothing else, so it opens the same
// one as long as the key is still that model's.
func TestALinkFromBeforeTheKindsOpensItsModel(t *testing.T) {
	now := map[string]bool{}
	for _, key := range CatalogKeys() {
		now[key] = true
	}
	was := modelsOneCategory(t)
	for _, m := range was {
		if key := LookModel("#" + m[0] + "&r=1"); key != m[0] || !now[key] {
			t.Errorf("#%s opens %q", m[0], key)
		}
	}
	for _, m := range was {
		if m[1] != "Attractors" && m[1] != "Maps" && m[1] != "Math" && categoryOf(m[0]) != m[1] {
			t.Errorf("%s went from %s to %s", m[0], m[1], categoryOf(m[0]))
		}
	}
}

// modelPositions are the places models take on the MODEL cell's small knob, a set
// published together taking one.
func modelPositions(models []CatalogModel) (positions []string) {
	for _, m := range models {
		at := m.Key
		if slices.Contains(modelSetKeys("sprott"), at) {
			at = "sprott's letters"
		}
		for _, f := range dynamics.NamedFlows {
			if f.Key == m.Key && f.Set != "" {
				at = "+" + f.Set
			}
		}
		for _, f := range dynamics.NamedMaps {
			if f.Key == m.Key && f.Set != "" {
				at = "+" + f.Set
			}
		}
		if !slices.Contains(positions, at) {
			positions = append(positions, at)
		}
	}
	return positions
}

// categoryMost is how many positions a category may have and still be turned
// through by hand.
const categoryMost = 30

func TestNoCategoryIsTooLongToTurnThrough(t *testing.T) {
	for _, g := range Catalog() {
		if n := len(modelPositions(g.Models)); n > categoryMost {
			t.Errorf("%s has %d positions, want %d at most", g.Label, n, categoryMost)
		}
	}
}

// The categories and OFF are the positions of one knob, with a lamp to each.
func TestEveryCategoryFitsItsDisplayAndRing(t *testing.T) {
	names := map[string]bool{}
	for _, g := range Catalog() {
		name := categoryDisplayName(g.Label)
		if n := utf8.RuneCountInString(name); n > 8 {
			t.Errorf("%q is %d characters, longer than a display", name, n)
		}
		if names[name] {
			t.Errorf("two categories read %q", name)
		}
		names[name] = true
	}
	if n := len(Catalog()) + 1; n > 21 {
		t.Errorf("%d positions on a ring of 21 lamps", n)
	}
}
