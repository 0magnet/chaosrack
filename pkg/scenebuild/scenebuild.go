// Package scenebuild builds a scene (docs/scenes.md) from the Go source of
// its main package with the Go toolchain on this machine, offline: the
// scenekit it imports is the copy this program carries (scenekit.Source),
// put beside it in a Go workspace. It answers the compiler's errors by
// line, so whoever wrote the source can mend it.
package scenebuild

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// Problem is one thing wrong with a scene's source, at a line and column
// of it (0 where the problem is the whole file's).
type Problem struct {
	Line    int    `json:"line"`
	Column  int    `json:"column,omitempty"`
	Message string `json:"message"`
}

// The build's files and limits.
const (
	// SourceFile is the scene's source, and WasmFile what it builds to, in
	// its directory.
	SourceFile = "main.go"
	WasmFile   = "scene.wasm"
	kitDir     = ".scenekit"
	buildWait  = 3 * time.Minute
	// SourceMax is the longest source taken.
	SourceMax = 256 << 10
)

// kitImport is the import path a scene uses.
const kitImport = "github.com/0magnet/chaosrack/pkg/scenekit"

// nameValid matches a scene's name: lower case letters,
// digits and dashes, starting with a letter or digit, so it is a directory
// of its own and nothing else.
var nameValid = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,47}$`)

// NameCheck says what is wrong with name as a scene's, or nil.
func NameCheck(name string) error {
	if !nameValid.MatchString(name) {
		return fmt.Errorf("%q is not a scene name: lower case letters, digits and dashes, up to 48", name)
	}
	return nil
}

// Check reads src as a scene's source: Go that parses, a main package that
// imports scenekit and registers itself with scenekit.Use. It answers what
// is wrong, by line.
func Check(src string) []Problem {
	if len(src) > SourceMax {
		return []Problem{{Message: fmt.Sprintf("the source is %d bytes; at most %d", len(src), SourceMax)}}
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, SourceFile, src, parser.AllErrors)
	if err != nil {
		return parseProblems(err)
	}
	var out []Problem
	if f.Name.Name != "main" {
		out = append(out, Problem{Line: fset.Position(f.Name.Pos()).Line, Message: "a scene is package main"})
	}
	kit := ""
	for _, im := range f.Imports {
		if p, _ := strconv.Unquote(im.Path.Value); p == kitImport { //nolint:errcheck // a parsed import is quoted
			kit = "scenekit"
			if im.Name != nil {
				kit = im.Name.Name
			}
		}
	}
	if kit == "" {
		return append(out, Problem{Line: 1, Message: "a scene imports " + kitImport})
	}
	used := false
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Use" {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == kit {
				used = true
			}
		}
		return !used
	})
	if !used {
		out = append(out, Problem{Line: 1, Message: "a scene registers itself from a package variable: var _ = scenekit.Use(scenekit.Scene{Init: ..., Frame: ...})"})
	}
	return out
}

// parseProblems are a parse's errors by line.
func parseProblems(err error) []Problem {
	var list scanner.ErrorList
	if errors.As(err, &list) {
		var out []Problem
		for _, e := range list {
			out = append(out, Problem{Line: e.Pos.Line, Column: e.Pos.Column, Message: e.Msg})
		}
		return out
	}
	return []Problem{{Message: err.Error()}}
}

// Build writes src into dir as the scene's source and builds it there into
// WasmFile with the go command, offline. A source that does not build
// answers its problems and no error.
func Build(ctx context.Context, dir, src string) ([]byte, []Problem, error) {
	if ps := Check(src); len(ps) > 0 {
		return nil, ps, nil
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		return nil, nil, errors.New("building a scene needs the Go toolchain (go) on this machine's PATH")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // the user's scenes
		return nil, nil, err
	}
	ver, err := goVersion(ctx, gobin)
	if err != nil {
		return nil, nil, err
	}
	if err := kitWrite(filepath.Join(dir, kitDir), ver); err != nil {
		return nil, nil, err
	}
	files := map[string]string{
		SourceFile: src,
		"go.mod":   "module chaosrack-scene\n\ngo " + ver + "\n",
		"go.work":  "go " + ver + "\n\nuse (\n\t.\n\t./" + kitDir + "\n)\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil { //nolint:gosec // the user's scene
			return nil, nil, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, buildWait)
	defer cancel()
	out := filepath.Join(dir, WasmFile)
	cmd := exec.CommandContext(ctx, gobin, "build", "-buildmode=c-shared", "-o", out, ".") //nolint:gosec // the toolchain on PATH, on the scene's own directory
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0", "GOFLAGS=", "GOWORK="+filepath.Join(dir, "go.work"),
		"GOPROXY=off", "GOTOOLCHAIN=local")
	msg, err := cmd.CombinedOutput()
	if err != nil {
		if ps := buildProblems(msg); len(ps) > 0 {
			_ = os.Remove(out) //nolint:errcheck // there may be none
			return nil, ps, nil
		}
		return nil, nil, fmt.Errorf("go build: %w: %s", err, bytes.TrimSpace(msg))
	}
	wasm, err := os.ReadFile(out) //nolint:gosec // what was just built
	return wasm, nil, err
}

// goVersion is the toolchain's language version, such as 1.27.5.
func goVersion(ctx context.Context, gobin string) (string, error) {
	b, err := exec.CommandContext(ctx, gobin, "env", "GOVERSION").Output() //nolint:gosec // the toolchain on PATH
	if err != nil {
		return "", fmt.Errorf("go env GOVERSION: %w", err)
	}
	v := strings.TrimPrefix(strings.TrimSpace(string(b)), "go")
	if i := strings.IndexFunc(v, func(r rune) bool { return r != '.' && (r < '0' || r > '9') }); i >= 0 {
		v = v[:i]
	}
	if v == "" {
		return "", fmt.Errorf("go env GOVERSION said %q", b)
	}
	return v, nil
}

// kitWrite puts the carried scenekit at dir as the module it comes from.
func kitWrite(dir, ver string) error {
	pkg := filepath.Join(dir, "pkg", "scenekit")
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	err := fs.WalkDir(scenekit.Source, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := scenekit.Source.ReadFile(p)
		if err != nil {
			return err
		}
		to := filepath.Join(pkg, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil { //nolint:gosec // the user's scenes
			return err
		}
		return os.WriteFile(to, b, 0o644) //nolint:gosec // source
	})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/0magnet/chaosrack\n\ngo "+ver+"\n"), 0o644) //nolint:gosec // source
}

// buildLine is a compiler error: file:line:col: message.
var buildLine = regexp.MustCompile(`^(?:\./)?([^:\s]+\.go):(\d+):(?:(\d+):)?\s*(.*)$`)

// buildProblems are the compiler's errors in the scene's source, by line.
func buildProblems(out []byte) []Problem {
	var ps []Problem
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		m := buildLine.FindStringSubmatch(strings.TrimSpace(sc.Text()))
		if len(m) < 5 || filepath.Base(m[1]) != SourceFile {
			continue
		}
		line, _ := strconv.Atoi(m[2]) //nolint:errcheck // the pattern has digits there
		col, _ := strconv.Atoi(m[3])  //nolint:errcheck // and there, or nothing
		ps = append(ps, Problem{Line: line, Column: col, Message: m[4]})
	}
	return ps
}
