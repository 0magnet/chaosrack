//go:build !js

package uitool

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// partsLetters are 270 in dots, which reads another way on each side.
var partsLetters = []string{
	"11100111100111",
	"00100000100101",
	"11100000100101",
	"10000000100101",
	"11100000100111",
}

// partsPanel is a dark panel with that label at x, y in a gray of light, turned a
// quarter to the right with turned.
func partsPanel(x, y int, light uint8, turned bool) *parityPanel {
	p := parityPanelNew(80)
	for py := range 80 {
		p.rows[py] = true
		for px := range parityW {
			p.img.SetRGBA(px, py, color.RGBA{16, 20, 24, 255})
		}
	}
	for r, row := range partsLetters {
		for c, dot := range row {
			px, py := x+c, y+r
			if turned {
				px, py = x+6-r, y-4+c
			}
			if dot == '1' && light > 0 {
				p.img.SetRGBA(px, py, color.RGBA{light, light, light, 255})
			}
		}
	}
	return p
}

// A label that is turned, gone or in another place is over the limit, and one that is
// lighter or a pixel off is not.
func TestParityPartsSeeALabel(t *testing.T) {
	page := partsPanel(40, 40, 200, false)
	boxes := map[string]image.Rectangle{"knob": image.Rect(0, 0, 80, 80)}
	words := []parityPart{{Kind: "word", Text: "270", Box: image.Rect(38, 38, 56, 47)}}
	still := make([]bool, parityW*80)
	for _, c := range []struct {
		says   string
		native *parityPanel
		fails  bool
	}{
		{"the same", partsPanel(40, 40, 200, false), false},
		{"a pixel off", partsPanel(41, 40, 200, false), false},
		{"lighter", partsPanel(40, 40, 255, false), false},
		{"turned", partsPanel(40, 40, 200, true), true},
		{"gone", partsPanel(40, 40, 0, false), true},
		{"four pixels lower", partsPanel(40, 44, 200, false), true},
	} {
		parts := parityParts(page, c.native, still, words, boxes)
		failed := parityPartsJudge(parts, nil)
		if c.fails != (failed > 0) {
			t.Errorf("%s: %d parts over the limit, worst %+v", c.says, failed, parts[0])
		}
		if c.fails && parts[0].Control != "knob" {
			t.Errorf("%s: the worst is of %q", c.says, parts[0].Control)
		}
		if failed := parityPartsJudge(parts, map[string]parityBaselineEntry{`knob word "270"`: {Limit: 1, Note: "so"}, "knob tile": {Limit: 1, Note: "so"}}); failed != 0 {
			t.Errorf("%s: %d over a limit of 1", c.says, failed)
		}
	}
}

// A turned word's box is as it stands on the panel.
func TestParityWordsTurned(t *testing.T) {
	ink, turn := 1, 90.0
	words := parityWords([]*rackpic.Item{{X: 100, Y: 50, W: 20, H: 8, Text: "90", Ink: &ink, TextTurn: &turn}, nil, {Text: " ", Ink: &ink}}, 2, 1)
	if len(words) != 1 || words[0].Box != image.Rect(107, 43, 117, 65) {
		t.Errorf("the words are %+v", words)
	}
}

func TestParityRuleSeen(t *testing.T) {
	p := partsPanel(0, 0, 0, false)
	for y := range 80 {
		p.img.SetRGBA(30, y, color.RGBA{30, 36, 42, 255})
	}
	items := []*rackpic.Item{{X: 0, Y: 2, W: 90, H: 70, Stripes: []float64{40, 30, 31, 0, 39, 40, 0}}}
	rules := parityRules(items, 0, 1)
	if len(rules) != 4 {
		t.Fatalf("%d rules, want 30, 39, 70 and 79: %v", len(rules), rules)
	}
	if gone := parityRulesMissing(p, p, rules); len(gone) != 3 {
		t.Errorf("missing %v, want all but the first", gone)
	}
	// One that shows on half its rows on one panel only is missing too.
	half := partsPanel(0, 0, 0, false)
	for y := range 40 {
		half.img.SetRGBA(30, y, color.RGBA{30, 36, 42, 255})
	}
	if gone := parityRulesMissing(p, half, rules[:1]); len(gone) != 1 {
		t.Errorf("missing %v, want the rule that is cut short", gone)
	}
}

func TestParityPartsBaselineIsRead(t *testing.T) {
	base, err := parityPartsRead(filepath.Join("testdata", "parity-parts.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for part, e := range base {
		if e.Limit <= parityPartLimit || e.Limit > 1 {
			t.Errorf("%s has a limit of %v, want over %v and up to 1", part, e.Limit, parityPartLimit)
		}
	}
}
