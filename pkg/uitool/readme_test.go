package uitool

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The anchors are what every link to a heading points at. If the slug rule drifts
// from GitHub's, the page still renders and every entry is a dead
// link — which is exactly the kind of breakage nobody notices in review.
func TestAnchor(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Run", "run"},
		{"What's inside", "whats-inside"},
		{"Testing & tooling", "testing--tooling"},
		{"FVF — Harmonic Wobbulator", "fvf--harmonic-wobbulator"},
		{"Related / prior art", "related--prior-art"},
		{"Rabinovich-Fabrikant", "rabinovich-fabrikant"},
		// An ASCII hyphen survives; an en dash does not, and takes no space
		// with it, so the two words run together.
		{"Sprott A (Nosé–Hoover)", "sprott-a-noséhoover"},
		{"Cube (Hexahedron)", "cube-hexahedron"},
		{"**Bold** heading", "bold-heading"},
		{"A `code` heading", "a-code-heading"},
		{"[Linked](https://example.com) heading", "linked-heading"},
	}
	for _, c := range cases {
		if got := anchor(c.in); got != c.want {
			t.Errorf("anchor(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// GitHub numbers repeated headings; the models reference has several (every
// category lists its models, and two models appear in two categories).
func TestUniqueAnchor(t *testing.T) {
	counts := map[string]int{}
	want := []string{"custom", "custom-1", "custom-2"}
	for i, w := range want {
		if got := uniqueAnchor("Custom", counts); got != w {
			t.Errorf("call %d = %q, want %q", i, got, w)
		}
	}
}

func TestHeading(t *testing.T) {
	cases := []struct {
		line  string
		level int
		text  string
	}{
		{"## Run", 2, "Run"},
		{"#### Lorenz", 4, "Lorenz"},
		{"#NoSpace", 0, ""},
		{"####### too deep", 0, ""},
		{"not a heading", 0, ""},
		{"### Trailing   ", 3, "Trailing"},
	}
	for _, c := range cases {
		l, txt := heading(c.line)
		if l != c.level || txt != c.text {
			t.Errorf("heading(%q) = (%d,%q), want (%d,%q)", c.line, l, txt, c.level, c.text)
		}
	}
}

// The equations trailing a description belong in a code block; a second
// paragraph of prose does not.
func TestSplitDescription(t *testing.T) {
	prose, eq := splitDescription("Lorenz Attractor — a thing.\n\ndx/dt = y\ndy/dt = x")
	if prose != "Lorenz Attractor — a thing." || eq != "dx/dt = y\ndy/dt = x" {
		t.Errorf("equations not split: prose=%q eq=%q", prose, eq)
	}
	prose, eq = splitDescription("First paragraph.\n\nSecond paragraph, no equals sign.")
	if eq != "" {
		t.Errorf("prose was treated as equations: %q", eq)
	}
	if !contains(prose, "Second paragraph") {
		t.Errorf("second paragraph was dropped: %q", prose)
	}
	prose, eq = splitDescription("First paragraph.\n\nSecond.\n\nx' = a·x")
	if prose != "First paragraph.\n\nSecond." || eq != "x' = a·x" {
		t.Errorf("equations after two paragraphs not split: prose=%q eq=%q", prose, eq)
	}
}

func contains(hay, needle string) bool {
	return len(needle) == 0 || len(hay) >= len(needle) && indexOf(hay, needle) >= 0
}

func indexOf(hay, needle string) int {
	for i := 0; i+len(needle) <= len(hay); i++ {
		if hay[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}

// TestReadmeCountsTheModels holds the number the README opens with to the
// catalog's.
func TestReadmeCountsTheModels(t *testing.T) {
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("**%d models**", len(attractor.CatalogKeys())); !strings.Contains(string(b), want) {
		t.Errorf("README.md does not say %s", want)
	}
}

func TestControlText(t *testing.T) {
	for _, c := range []struct{ label, title, name, text string }{
		{"freq", "5.3.1", "freq", ""},
		{"σ", "1.3.2 · Lorenz — σ — a constant", "σ", "Lorenz — σ — a constant"},
		{"000.61716.7", "4.12.1.a · Timing / fps / LED readout / Frames a second", "fps", "Frames a second"},
		{"STO12345678", "4.4.3 · Patch memories — eight snapshots", "Patch memories", "eight snapshots"},
	} {
		if name, text := controlText(panelControl{Label: c.label, Title: c.title}); name != c.name || text != c.text {
			t.Errorf("%q, %q reads %q, %q", c.label, c.title, name, text)
		}
	}
}

// TestEveryModelAndModuleHasItsPlace holds the written pages to one entry for
// each model and module, and the index to a link to each.
func TestEveryModelAndModuleHasItsPlace(t *testing.T) {
	t.Chdir("../..")
	models := modelPages()
	index := models[modelPagesDir+"/README.md"]
	told := map[string]int{}
	for _, g := range attractor.Catalog() {
		have := pageAnchors(models[modelPagesDir+"/"+modelPageName(g.Label)])
		for _, m := range g.Models {
			told[m.Key]++
			if told[m.Key] > 1 {
				continue
			}
			if !have[anchor(m.Label)] {
				t.Errorf("%s has no entry on its page", m.Label)
			}
			if !strings.Contains(index, "("+modelPlace(g.Label, m)+")") {
				t.Errorf("the index does not link %s", m.Label)
			}
		}
	}
	modules, err := modulePages()
	if err != nil {
		t.Fatal(err)
	}
	if len(modules) != len(modulePageList)+1 {
		t.Errorf("%d module pages, want %d and an index", len(modules), len(modulePageList))
	}
}
