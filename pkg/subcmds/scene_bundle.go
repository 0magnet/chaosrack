//go:build !js

package subcmds

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// sceneBundleMainName is what a bundled scene's own main is renamed to: the
// player's main takes its place.
const sceneBundleMainName = "chaosrackSceneMain"

// sceneBundleMain is the player's main, added to the scene's package.
const sceneBundleMain = `//go:build js && wasm

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/0magnet/chaosrack/pkg/sceneplayerweb"
)

func main() {
	%s
	if err := sceneplayerweb.RunLinked(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack-player:", err)
		os.Exit(1)
	}
}
`

// sceneBundleTags are the player's build tags with the scene compiled in:
// canvasonly and sceneplayer as for cmd/chaosrack-player, and scenelinked,
// which leaves the scene's wasip1 exports out (pkg/scenekit).
const sceneBundleTags = "canvasonly,sceneplayer,scenelinked"

// sceneBundle is a player built with its scene in it.
type sceneBundle struct {
	// player is the player's wasm, and wasmExec the wasm_exec.js of the Go
	// that built it.
	player, wasmExec []byte
	// scene is the same scene as a module, for its plan.
	scene []byte
	// name is the scene's folder's name.
	name string
}

// sceneBundleBuild builds the standalone player with the scene whose Go
// source is in dir compiled into it: one wasm, one Go runtime and no
// module between the two. The scene's package is built as it is, with an
// overlay that renames its main and adds the player's.
func sceneBundleBuild(ctx context.Context, dir string) (sceneBundle, error) {
	var b sceneBundle
	gobin, err := exec.LookPath("go")
	if err != nil {
		return b, errors.New("--bundle compiles the scene's Go source into the player, and there is no go command on PATH: install Go (https://go.dev/dl) or export the scene's .wasm without --bundle")
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return b, err
	}
	b.name = filepath.Base(dir)
	tmp, err := os.MkdirTemp("", "chaosrack-bundle")
	if err != nil {
		return b, err
	}
	defer os.RemoveAll(tmp) //nolint:errcheck // a temporary folder
	overlay, hadMain, err := sceneBundleOverlay(dir, tmp)
	if err != nil {
		return b, err
	}
	call := ""
	if hadMain {
		call = sceneBundleMainName + "()"
	}
	mainFile := filepath.Join(tmp, "player_main.go")
	if err := os.WriteFile(mainFile, fmt.Appendf(nil, sceneBundleMain, call), 0o600); err != nil {
		return b, err
	}
	overlay[filepath.Join(dir, "zz_chaosrack_player_main.go")] = mainFile
	overlayFile := filepath.Join(tmp, "overlay.json")
	ob, err := json.Marshal(struct{ Replace map[string]string }{overlay})
	if err != nil {
		return b, err
	}
	if err := os.WriteFile(overlayFile, ob, 0o600); err != nil {
		return b, err
	}

	goBuild := func(what string, env []string, args ...string) error {
		cmd := exec.CommandContext(ctx, gobin, append([]string{"build"}, args...)...) //nolint:gosec // the go on PATH building the user's own scene
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.CombinedOutput()
		if err == nil {
			return nil
		}
		hint := ""
		if bytes.Contains(out, []byte("github.com/0magnet/chaosrack/pkg/sceneplayerweb")) {
			hint = "\nthe scene's module must require github.com/0magnet/chaosrack, whose player is compiled in"
		}
		return fmt.Errorf("building %s from %s: %w\n%s%s", what, dir, err, bytes.TrimSpace(out), hint)
	}
	sceneFile := filepath.Join(tmp, "scene.wasm")
	if err := goBuild("the scene", []string{"GOOS=wasip1", "GOARCH=wasm"}, "-buildmode=c-shared", "-o", sceneFile, "."); err != nil {
		return b, err
	}
	playerFile := filepath.Join(tmp, "player.wasm")
	if err := goBuild("the player", []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"},
		"-overlay", overlayFile, "-trimpath", "-ldflags=-s -w", "-tags", sceneBundleTags, "-o", playerFile, "."); err != nil {
		return b, err
	}
	if b.scene, err = os.ReadFile(sceneFile); err != nil { //nolint:gosec // written just above
		return b, err
	}
	if b.player, err = os.ReadFile(playerFile); err != nil { //nolint:gosec // written just above
		return b, err
	}
	b.wasmExec, err = sceneBundleWasmExec(ctx, gobin)
	return b, err
}

// sceneBundleOverlay writes, into tmp, each file of the scene in dir that
// declares main with main renamed, and gives the overlay that puts them in
// place. hadMain says whether one did.
func sceneBundleOverlay(dir, tmp string) (overlay map[string]string, hadMain bool, err error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, false, err
	}
	overlay = map[string]string{}
	sources := 0
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
		if err != nil {
			return nil, false, err
		}
		if f.Name.Name != "main" {
			return nil, false, fmt.Errorf("%s is package %s: a scene is package main", file, f.Name.Name)
		}
		sources++
		renamed := false
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "main" {
				fn.Name.Name = sceneBundleMainName
				renamed = true
			}
		}
		if !renamed {
			continue
		}
		hadMain = true
		var src bytes.Buffer
		if err := format.Node(&src, fset, f); err != nil {
			return nil, false, err
		}
		out := filepath.Join(tmp, fmt.Sprintf("scene-%d.go", len(overlay)))
		if err := os.WriteFile(out, src.Bytes(), 0o600); err != nil {
			return nil, false, err
		}
		overlay[file] = out
	}
	if sources == 0 {
		return nil, false, fmt.Errorf("%s has no Go source: --bundle takes the folder of a scene's source, as go build does", dir)
	}
	return overlay, hadMain, nil
}

// sceneBundleWasmExec is the wasm_exec.js of the Go at gobin.
func sceneBundleWasmExec(ctx context.Context, gobin string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, gobin, "env", "GOROOT").Output() //nolint:gosec // the go on PATH
	if err != nil {
		return nil, fmt.Errorf("go env GOROOT: %w", err)
	}
	root := strings.TrimSpace(string(out))
	for _, p := range []string{"lib/wasm/wasm_exec.js", "misc/wasm/wasm_exec.js"} {
		if b, err := os.ReadFile(filepath.Join(root, p)); err == nil { //nolint:gosec // the toolchain's own file
			return b, nil
		}
	}
	return nil, fmt.Errorf("no wasm_exec.js in %s", root)
}
