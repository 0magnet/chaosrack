//go:build !js

package rackpic

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// styleListed reports whether styles.txt has style, a property as a sheet writes it.
func styleListed(styles []Style, style string) bool {
	return slices.ContainsFunc(styles, func(s Style) bool {
		name := "^" + strings.ReplaceAll(regexp.QuoteMeta(s.Style), `\*`, ".*") + "$"
		return regexp.MustCompile(name).MatchString(style)
	})
}

// Every property that the panel's stylesheet sets is on the list of what becomes of it
// in the picture, so that none is dropped without a word. The styles that the page's
// code sets are looked at in the page itself (StylesUnknownCall, uitool parity).
func TestEveryStyleOfThePanelIsListed(t *testing.T) {
	styles, err := Styles()
	if err != nil {
		t.Fatal(err)
	}
	css, err := os.ReadFile("../attractor/panel.css")
	if err != nil {
		t.Fatal(err)
	}
	sheet := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(css), "")
	missing := map[string]bool{}
	properties := regexp.MustCompile(`[{;]\s*(-?[a-z][a-z-]*)\s*:[^{}]*?[;}]`)
	for rest := sheet; ; {
		at := properties.FindStringSubmatchIndex(rest)
		if at == nil {
			break
		}
		if name := rest[at[2]:at[3]]; !styleListed(styles, name) {
			missing[name] = true
		}
		rest = rest[at[1]-1:]
	}
	for name := range missing {
		t.Errorf("panel.css sets %s, which styles.txt does not have: record it in collect.js, or say there why it is left out", name)
	}
}

// A style that is recorded only where collect.js knows its value has a check of that in
// styles.js, and is on the list as recorded.
func TestTheStylesCheckedByValueAreListed(t *testing.T) {
	styles, err := Styles()
	if err != nil {
		t.Fatal(err)
	}
	checked := regexp.MustCompile(`(?m)^    "([a-z-]+)": function`).FindAllStringSubmatch(stylesScript, -1)
	if len(checked) < 10 {
		t.Fatalf("found %d checks in styles.js", len(checked))
	}
	for _, c := range checked {
		if !styleListed(styles, c[1]) {
			t.Errorf("styles.js checks %s, which styles.txt does not have", c[1])
		}
	}
	for _, style := range []string{"transform", "writing-mode", "opacity", "box-shadow", "text-shadow", "mask-image", "filter", "clip-path"} {
		if !styleListed(styles, style) {
			t.Errorf("styles.txt does not say what becomes of %s", style)
		}
	}
	if call, err := StylesUnknownCall(); err != nil || !strings.HasPrefix(call, "(function (table)") || !strings.HasSuffix(call, "}])") {
		t.Errorf("the expression is wrong: %v, %.40s", err, call)
	}
}
