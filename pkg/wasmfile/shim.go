package wasmfile

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// shimName is the JavaScript every Go wasm program is started by.
const shimName = "wasm_exec.js"

// ErrShimWrong is a file no wasm_exec.js to hand can start.
var ErrShimWrong = errors.New("no wasm_exec.js here can start it")

// Toolchains are the Go toolchains on this machine.
type Toolchains struct {
	Go       string // the go command's own release
	Root     string // its GOROOT
	ModCache string // where the ones go downloads for itself are kept
}

// ToolchainsFind asks the go command, which may not be there. It downloads
// nothing.
func ToolchainsFind() Toolchains {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "env", "GOVERSION", "GOROOT", "GOMODCACHE")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		return Toolchains{}
	}
	l := strings.Split(strings.ReplaceAll(string(out), "\r", ""), "\n")
	if len(l) < 3 {
		return Toolchains{}
	}
	return Toolchains{Go: goRelease(l[0]), Root: l[1], ModCache: l[2]}
}

// shim is release's wasm_exec.js and its path, where that toolchain is on
// this machine.
func (t Toolchains) shim(release string) ([]byte, string) {
	var roots []string
	if t.Root != "" && t.Go == release {
		roots = append(roots, t.Root)
	}
	if t.ModCache != "" {
		roots = append(roots, filepath.Join(t.ModCache, "golang.org",
			"toolchain@v0.0.1-"+release+"."+runtime.GOOS+"-"+runtime.GOARCH))
	}
	for _, root := range roots {
		for _, dir := range []string{"lib", "misc"} { // misc before Go 1.24
			p := filepath.Join(root, dir, "wasm", shimName)
			if b, err := os.ReadFile(p); err == nil { //nolint:gosec // a toolchain's own file
				return b, p
			}
		}
	}
	return nil, ""
}

// Shim is the wasm_exec.js to start b with and where it is from: that of the
// Go that compiled it, where that Go is on this machine, or else builtIn, the
// one in this program, with a warning that it may be of another Go. A file it
// certainly cannot start is ErrShimWrong.
func (o Build) Shim(t Toolchains, builtIn []byte) (shim []byte, from, warning string, err error) {
	shim, from = t.shim(o.Go)
	if shim == nil {
		shim, from = builtIn, "this program"
		warning = fmt.Sprintf("%s compiled it and is not on this machine, so its wasm_exec.js was not found; "+
			"using the one in this program, which has every function the file needs", o.Go)
	}
	if m := o.Missing(shim); len(m) > 0 {
		return nil, "", "", fmt.Errorf("%w: %s compiled it, and the wasm_exec.js from %s lacks %s; "+
			"install chaosrack and compile the page again, both with the same Go", ErrShimWrong, o.Go, from, strings.Join(m, ", "))
	}
	return shim, from, warning, nil
}
