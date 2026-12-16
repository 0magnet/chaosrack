package scenebuild

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const orbit = `package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{Title: "Turn", LoopSeconds: 4}
}

func frame(in scenekit.In) scenekit.Out {
	return scenekit.Out{Layers: []scenekit.Layer{{
		Model: "lorenz",
		Set:   map[string]any{"lorenz-r": scenekit.Lerp(26, 34, scenekit.Swing(in.Phase))},
	}}}
}

func main() {}
`

func TestNamesStayInTheirDirectory(t *testing.T) {
	for _, bad := range []string{"", "../x", "a/b", "A", ".hidden", "x y", strings.Repeat("a", 49)} {
		if NameCheck(bad) == nil {
			t.Errorf("%q was taken as a name", bad)
		}
	}
	for _, good := range []string{"orbit", "dnb-1", "9"} {
		if err := NameCheck(good); err != nil {
			t.Errorf("%q: %v", good, err)
		}
	}
}

func TestCheckSaysWhereByLine(t *testing.T) {
	for _, c := range []struct {
		src  string
		line int
		want string
	}{
		{strings.Replace(orbit, "func main() {}", "func main() {", 1), 18, "expected"},
		{strings.Replace(orbit, "package main", "package orbit", 1), 1, "package main"},
		{strings.Replace(orbit, `"github.com/0magnet/chaosrack/pkg/scenekit"`, `"fmt"`, 1), 1, "imports"},
		{strings.Replace(orbit, "var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})", "", 1), 1, "scenekit.Use"},
	} {
		ps := Check(c.src)
		if len(ps) == 0 || ps[0].Line != c.line || !strings.Contains(ps[0].Message, c.want) {
			t.Errorf("problems %+v; want line %d saying %q", ps, c.line, c.want)
		}
	}
	if ps := Check(orbit); len(ps) != 0 {
		t.Errorf("a good scene: %+v", ps)
	}
}

func TestBuildMakesAScene(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go toolchain")
	}
	dir := t.TempDir()
	wasm, ps, err := Build(t.Context(), dir, orbit)
	if err != nil || len(ps) > 0 {
		t.Fatalf("build: %v %+v", err, ps)
	}
	if !bytes.HasPrefix(wasm, []byte("\x00asm")) {
		t.Fatalf("not wasm: % x", wasm[:min(len(wasm), 8)])
	}
	if b, err := os.ReadFile(filepath.Join(dir, SourceFile)); err != nil || string(b) != orbit { //nolint:gosec // the test's own directory
		t.Errorf("the source was not kept: %v", err)
	}
	// A type error is the compiler's, by line.
	bad := strings.Replace(orbit, `scenekit.Lerp(26, 34, scenekit.Swing(in.Phase))`, `scenekit.Lerp("26", 34, scenekit.Swing(in.Phase))`, 1)
	_, ps, err = Build(t.Context(), dir, bad)
	if err != nil || len(ps) == 0 || ps[0].Line != 14 {
		t.Fatalf("a type error: %v %+v", err, ps)
	}
}
