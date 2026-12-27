//go:build !js

package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/assets/canvaswasm"
	"github.com/0magnet/chaosrack/assets/gowasm"
	"github.com/0magnet/chaosrack/assets/hybridwasm"
	"github.com/0magnet/chaosrack/pkg/wasmfile"
	"github.com/0magnet/chaosrack/pkg/wasmfile/wasmfiletest"
)

// wasmFile writes a stand-in for main package program, compiled by a Go that
// is not on this machine, and gives its path.
func wasmFile(t *testing.T, program string, functions ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(p, wasmfiletest.Program("go1.99.0", program, "", functions...), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// pageNone takes this binary's own builds away for the test, and leaves a
// wasm_exec.js, as every checkout has.
func pageNone(t *testing.T) {
	t.Helper()
	gw, ge, cw, hw := gowasm.Wasm, gowasm.WasmExec, canvaswasm.Wasm, hybridwasm.Wasm
	t.Cleanup(func() { gowasm.Wasm, gowasm.WasmExec, canvaswasm.Wasm, hybridwasm.Wasm = gw, ge, cw, hw })
	gowasm.Wasm, gowasm.WasmExec, canvaswasm.Wasm, hybridwasm.Wasm = nil, []byte(`gojs: "runtime.wasmExit"`), nil, nil
}

// --wasm serves the file as the page and downloads nothing: what was not
// given is absent, and said to be.
func TestAGivenPageIsServedAloneAndOffline(t *testing.T) {
	pageNone(t)
	p := wasmFile(t, programPage, "runtime.wasmExit")
	b, err := pageBuildsOf([]string{p}, wasmfile.Toolchains{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !b.offline || !b.page.present() || len(b.page.stamp) != 16 {
		t.Errorf("the page's build is wrong: offline %v, stamp %q", b.offline, b.page.stamp)
	}
	if b.tiny.present() || b.meters.present() || b.canvas.present() || b.hybrid.present() {
		t.Error("a build nobody gave is served")
	}
	if !strings.Contains(b.from, p) || !strings.Contains(b.from, "go1.99.0") {
		t.Errorf("the start-up line is %q", b.from)
	}
	if a := b.absent(); !strings.Contains(a, "TinyGo") || !strings.Contains(a, "meters") || !strings.Contains(a, canvasURL) || !strings.Contains(a, hybridURL) {
		t.Errorf("what is absent is said as %q", a)
	}
	if _, err := canvasSourceOf(b).load(); err == nil || !strings.Contains(err.Error(), "downloads nothing") {
		t.Errorf("/canvas/ gave %v, want a refusal to download", err)
	}

	b, err = pageBuildsOf([]string{p, wasmFile(t, programMeters, "runtime.wasmExit"), wasmFile(t, programCanvas, "runtime.wasmExit"), wasmFile(t, programHybrid, "runtime.wasmExit")}, wasmfile.Toolchains{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !b.meters.present() || !b.canvas.present() || !b.hybrid.present() || b.absent() != "the TinyGo build" {
		t.Errorf("with all four given, absent is %q", b.absent())
	}
}

// A file that would not run as the page is refused at the start.
func TestAFileThatIsNoPageIsRefused(t *testing.T) {
	pageNone(t)
	page := wasmFile(t, programPage, "runtime.wasmExit")
	for want, files := range map[string][]string{
		"example.org/other": {wasmFile(t, "example.org/other", "runtime.wasmExit")},
		"runtime.newer":     {wasmFile(t, programPage, "runtime.wasmExit", "runtime.newer")},
		"with one Go":       {page, wasmFile(t, programMeters, "runtime.newer")},
		"none of the files": {wasmFile(t, programCanvas, "runtime.wasmExit")},
		"no such file":      {filepath.Join(t.TempDir(), "absent")},
	} {
		if _, err := pageBuildsOf(files, wasmfile.Toolchains{}, ""); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("gave %v, want one naming %q", err, want)
		}
	}
}

func answered(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+path, http.NoBody))
	return w
}

// The canvas-only rack's build is fetched when its page asks for it, once,
// and not to open the page or to serve anything else.
func TestCanvasIsFetchedOnlyWhenItsPageAsks(t *testing.T) {
	fetched := 0
	down := true
	s := &wasmSource{fetch: func() ([]byte, []byte, error) {
		fetched++
		if down {
			return nil, nil, errors.New("no network")
		}
		return []byte("\x00asm canvas"), []byte("// shim"), nil
	}}
	r := gin.New()
	mountCanvas(r, s)

	if w := answered(t, r, "/canvas/"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "chaosrack-canvas.wasm") {
		t.Fatalf("the page answered %d", w.Code)
	}
	if w := answered(t, r, "/canvas"); w.Code != http.StatusMovedPermanently {
		t.Errorf("/canvas answered %d, want a redirect", w.Code)
	}
	if fetched != 0 {
		t.Fatalf("opening the page fetched the build %d times", fetched)
	}
	if w := answered(t, r, "/canvas/wasm_exec.js"); w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "no network") {
		t.Errorf("a failed fetch answered %d %q", w.Code, w.Body)
	}
	down = false
	for path, want := range map[string]string{"/canvas/wasm_exec.js": "// shim", "/canvas/chaosrack-canvas.wasm": "\x00asm canvas"} {
		if w := answered(t, r, path); w.Code != http.StatusOK || w.Body.String() != want {
			t.Errorf("%s answered %d %q", path, w.Code, w.Body)
		}
	}
	if fetched != 2 {
		t.Errorf("the build was fetched %d times, want the failure and one more", fetched)
	}
}

// The page takes the computer's sound only from a server that captures it,
// at the rate it asks for.
func TestCanvasPageIsToldOfTheSound(t *testing.T) {
	const told = `window.__crAudio="ws"`
	if strings.Contains(string(canvasPage(false)), told) || strings.Count(string(canvasPage(true)), told) != 1 {
		t.Error("the page is told of a sound wrongly")
	}
	for asked, want := range map[string]int{"": 24000, "44100": 44100, "x": 24000, "-1": 24000, "9999999": 24000} {
		if got := audioRateAsked(asked, 24000); got != want {
			t.Errorf("?rate=%s records at %d, want %d", asked, got, want)
		}
	}
}
