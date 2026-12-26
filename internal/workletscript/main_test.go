package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The script the page runs is that of the Go it is written from.
func TestTheEffectChainsScriptIsUpToDate(t *testing.T) {
	const source, written = "../../pkg/effectchain", "../../pkg/attractor/effectchain.js"
	chain, err := os.ReadFile(filepath.Join(source, "chain.go"))
	if err != nil {
		t.Fatal(err)
	}
	_, line, _ := strings.Cut(string(chain), "//go:generate ")
	line, _, _ = strings.Cut(line, "\n")
	var files []string
	for _, f := range strings.Fields(line) {
		if strings.HasSuffix(f, ".go") {
			files = append(files, filepath.Join(source, f))
		}
	}
	want, err := scriptOf(files)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(written)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s is not what its Go says now: run go generate ./pkg/effectchain", written)
	}
}

// What the two languages would do differently stops the writing.
func TestGoAScriptWouldChangeIsRefused(t *testing.T) {
	for name, body := range map[string]string{
		"copies in Go":        "type a struct{ x int }\nfunc f(p *a) int { b := *p; return b.x }",
		"copy in Go":          "type a struct{ x [2]int }\nfunc f(p *a) { p.x = p.x }",
		"another x":           "func f(x int) int { if true { x := x + 1; return x }; return 0 }",
		"one result":          "func f() (int, int) { return 1, 2 }",
		"method of a value":   "type a struct{ x int }\nfunc (p a) f() int { return p.x }",
		"math.Mod":            "import \"math\"\nfunc f(x float64) float64 { return math.Mod(x, 2) }",
		"has no place":        "type a struct{ s string }",
		"one assignment":      "func f(a, b []int) { x, y := a[0], b[0]; a[0] = y; b[0] = x }",
		"a *ast.DeferStmt is": "func f() { defer f() }",
	} {
		file := filepath.Join(t.TempDir(), "a.go")
		if err := os.WriteFile(file, []byte("package a\n"+body), 0o600); err != nil {
			t.Fatal(err)
		}
		script, err := scriptOf([]string{file})
		if err == nil || name != "copies in Go" && !strings.Contains(err.Error(), name) {
			t.Errorf("%q: the script is %q, and the error %v", name, script, err)
		}
	}
}
