package attractor

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The boot preview has words for each boot mark the program reaches, and for no
// other (SAYS in assets/bootpreview.js).
func TestBootSteps(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var marks, said []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f) //nolint:gosec // a source file of this package
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`\tbootMark\("([^"]+)"\)`).FindAllSubmatch(b, -1) {
			marks = append(marks, string(m[1]))
		}
	}
	js, err := os.ReadFile("../../assets/bootpreview.js")
	if err != nil {
		t.Fatal(err)
	}
	says := regexp.MustCompile(`(?s)var SAYS = \{(.*?)\n  \};`).FindSubmatch(js)
	if says == nil {
		t.Fatal("assets/bootpreview.js has no SAYS")
	}
	for _, m := range regexp.MustCompile(`(?m)^    '([^']+)': `).FindAllSubmatch(says[1], -1) {
		said = append(said, string(m[1]))
	}
	slices.Sort(marks)
	slices.Sort(said)
	if len(marks) == 0 || !slices.Equal(marks, said) {
		t.Errorf("the program marks %v, assets/bootpreview.js has words for %v", marks, said)
	}
}
