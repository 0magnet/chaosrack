//go:build !js

package server

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// The hybrid page is the page at / with a build of its own, which is fetched
// when the page asks for it and not before.
func TestHybridPageAsksForItsOwnBuild(t *testing.T) {
	fetched, down := 0, true
	s := &wasmSource{fetch: func() ([]byte, []byte, error) {
		fetched++
		if down {
			return nil, nil, errors.New("no network")
		}
		return []byte("\x00asm hybrid"), []byte("// its shim"), nil
	}}
	r := gin.New()
	mountHybrid(r, s, []byte("// the page's shim"), pageOffered)

	page := answered(t, r, hybridURL)
	if body := page.Body.String(); page.Code != http.StatusOK || !strings.Contains(body, "hybrid/chaosrack-hybrid.wasm") ||
		!strings.Contains(body, "// the page's shim") || strings.Contains(body, "gowasm/chaosrack.wasm") {
		t.Fatalf("the page answered %d, and does not ask for its own build", page.Code)
	}
	if fetched != 0 {
		t.Fatalf("opening the page fetched the build %d times", fetched)
	}
	if w := answered(t, r, hybridWasmURL); w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "no network") {
		t.Errorf("a failed fetch answered %d %q", w.Code, w.Body)
	}
	down = false
	stamp := answered(t, r, hybridURL+"built-from.txt").Body.String()
	if len(stamp) != 16 || answered(t, r, hybridWasmURL).Body.String() != "\x00asm hybrid" || fetched != 2 {
		t.Errorf("the build came with the stamp %q after %d fetches", stamp, fetched)
	}
	if !strings.Contains(answered(t, r, hybridURL).Body.String(), "// its shim") {
		t.Error("a build that is here is not started by its own shim")
	}
}
