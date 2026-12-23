package attractor

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The boot preview counts the boot marks as the program reaches them, out of
// a number written in assets/bootpreview.js.
func TestBootSteps(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	marks := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f) //nolint:gosec // a source file of this package
		if err != nil {
			t.Fatal(err)
		}
		marks += strings.Count(string(b), "\tbootMark(")
	}
	js, err := os.ReadFile("../../assets/bootpreview.js")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`var STEPS = (\d+)`).FindSubmatch(js)
	if m == nil {
		t.Fatal("assets/bootpreview.js has no STEPS")
	}
	if steps, _ := strconv.Atoi(string(m[1])); steps != marks {
		t.Errorf("assets/bootpreview.js counts %d steps, the program marks %d", steps, marks)
	}
}
