//go:build !js

package wasmfile

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/wasmfile/wasmfiletest"
)

const commit = "d4e28b5a5fa8aaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// A file says which Go compiled it, from what, and what it needs.
func TestReadSaysWhatAFileIs(t *testing.T) {
	b, err := Read(wasmfiletest.Program("go1.27.3-X:nodwarf5", "example.org/page", commit, "runtime.wasmExit", "syscall/js.valueGet"))
	if err != nil {
		t.Fatal(err)
	}
	if b.Go != "go1.27.3" || b.Program != "example.org/page" || b.Commit != commit || len(b.Imports) != 2 {
		t.Errorf("read as %+v", b)
	}
	if s := b.String(); s != "go1.27.3, commit d4e28b5a5fa8" {
		t.Errorf("shown as %q", s)
	}
}

// Whatever is no Go build for the browser is refused, and says why.
func TestReadRefusesWhatIsNoGoPage(t *testing.T) {
	good := wasmfiletest.Program("go1.27.3", "example.org/page", "", "runtime.wasmExit")
	for name, c := range map[string]struct {
		b    []byte
		want string
	}{
		"html":    {[]byte("<html>Not Found</html>"), "not a WebAssembly file"},
		"empty":   {nil, "not a WebAssembly file"},
		"cut":     {good[:len(good)-5], "cut short"},
		"tinygo":  {[]byte("\x00asm\x01\x00\x00\x00"), "not built by the Go toolchain"},
		"nothing": {wasmfiletest.Program("go1.27.3", "example.org/page", ""), "GOOS=js"},
	} {
		if _, err := Read(c.b); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// toolchain is a GOROOT holding a wasm_exec.js with body.
func toolchain(t *testing.T, root, body string) {
	t.Helper()
	dir := filepath.Join(root, "lib", "wasm")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, shimName), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A file is started by the wasm_exec.js of the Go that compiled it, found in
// that Go or among the ones go downloaded. With neither here, the built in
// one is used with a warning, and never where it lacks what the file needs.
func TestShimIsOfTheGoThatCompiledTheFile(t *testing.T) {
	const needs = `gojs: { "runtime.wasmExit": 1 }`
	root, cache := t.TempDir(), t.TempDir()
	toolchain(t, root, "installed "+needs)
	toolchain(t, filepath.Join(cache, "golang.org", "toolchain@v0.0.1-go1.27.4."+runtime.GOOS+"-"+runtime.GOARCH), "downloaded "+needs)
	here := Toolchains{Go: "go1.27.3", Root: root, ModCache: cache}
	for release, want := range map[string]string{"go1.27.3": "installed", "go1.27.4": "downloaded", "go1.27.5": "builtin"} {
		b, err := Read(wasmfiletest.Program(release, "example.org/page", "", "runtime.wasmExit"))
		if err != nil {
			t.Fatal(err)
		}
		shim, from, warning, err := b.Shim(here, []byte("builtin "+needs))
		if err != nil || !strings.HasPrefix(string(shim), want) {
			t.Errorf("%s: started by %q, %v, want the %s one", release, shim, err, want)
		}
		if (warning != "") != (want == "builtin") {
			t.Errorf("%s: warned %q with the shim from %s", release, warning, from)
		}
	}

	b, err := Read(wasmfiletest.Program("go1.99.0", "example.org/page", "", "runtime.wasmExit", "runtime.newInGo199"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := b.Shim(here, []byte(needs)); !errors.Is(err, ErrShimWrong) || !strings.Contains(err.Error(), "runtime.newInGo199") {
		t.Errorf("a file the shim cannot start gave %v", err)
	}
}

// The commit a go install build is asked for by is the one in its version.
func TestAPseudoVersionNamesItsCommit(t *testing.T) {
	for v, want := range map[string]string{
		"v0.0.0-20261111125654-d4e28b5a5fa8":       "d4e28b5a5fa8",
		"v0.0.3-0.20261111125654-d4e28b5a5fa8":     "d4e28b5a5fa8",
		"v0.0.0-20261111125654-d4e28b5a5fa8+dirty": "d4e28b5a5fa8",
		"(devel)":           "",
		"v1.2.3":            "",
		"v1.2.3-rc1":        "",
		"v1.2.3-notacommit": "",
		"":                  "",
	} {
		if got := PseudoCommit(v); got != want {
			t.Errorf("%q names commit %q, want %q", v, got, want)
		}
	}
	if CommitsDiffer(commit, commit[:12]) || CommitsDiffer("", commit) || !CommitsDiffer("abc", commit) {
		t.Error("commits compared wrongly")
	}
}

// What this toolchain really writes is read, and its own wasm_exec.js has
// what the file needs.
func TestAFileOfThisToolchainIsReadAndStarted(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	dir := t.TempDir()
	for name, body := range map[string]string{
		"go.mod":  "module example.org/page\n",
		"main.go": "package main\n\nimport \"syscall/js\"\n\nfunc main() { js.Global().Set(\"started\", true) }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "build", "-o", "page.wasm", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0", "GOFLAGS=", "GOTOOLCHAIN=local")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	wasm, err := os.ReadFile(filepath.Join(dir, "page.wasm")) //nolint:gosec // just built
	if err != nil {
		t.Fatal(err)
	}
	b, err := Read(wasm)
	if err != nil {
		t.Fatal(err)
	}
	here := ToolchainsFind()
	if b.Go != here.Go || b.Program != "example.org/page" || len(b.Imports) < 5 {
		t.Errorf("read as %+v, built by %s", b, here.Go)
	}
	if _, from, warning, err := b.Shim(here, nil); err != nil || warning != "" {
		t.Errorf("the shim is from %q: warning %q, error %v", from, warning, err)
	}
}
