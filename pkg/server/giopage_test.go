//go:build !js

package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/assets/gowasm"
	"github.com/0magnet/chaosrack/assets/metersworker"
	"github.com/0magnet/chaosrack/assets/tinywasm"
)

func TestGioPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	for name, text := range map[string]string{"index.html": "the window", "chaosrack-gio.wasm": "\x00asm", "secret": "no"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	get := func(dir, path string) *httptest.ResponseRecorder {
		r := gin.New()
		mountGioPage(r, dir, map[string]gioPageFile{"index.html": {}, "wasm_exec.js": {}, "chaosrack-gio.wasm": {contentType: "application/wasm"}}, false)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		return w
	}
	if w := get(dir, "/gio/"); w.Code != http.StatusOK || w.Body.String() != "the window" {
		t.Errorf("/gio/: %d %q", w.Code, w.Body)
	}
	if w := get(dir, "/gio/chaosrack-gio.wasm"); w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/wasm" {
		t.Errorf("the wasm: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if w := get(dir, "/gio/secret"); w.Code != http.StatusNotFound {
		t.Errorf("another file of the folder: %d", w.Code)
	}
	if w := get(dir, "/gio/wasm_exec.js"); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "There is no wasm_exec.js") {
		t.Errorf("a file missing: %d %q", w.Code, w.Body)
	}
	if w := get("", "/gio/"); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "make gio-wasm") {
		t.Errorf("no folder: %d %q", w.Code, w.Body)
	}
}

// TestGioPageCarried has the window at / and the wasm as this program holds it.
func TestGioPageCarried(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var gz bytes.Buffer
	z := gzip.NewWriter(&gz)
	z.Write([]byte("\x00asm")) //nolint:errcheck,gosec // a buffer
	z.Close()                  //nolint:errcheck,gosec // a buffer
	r := gin.New()
	mountGioPage(r, "", map[string]gioPageFile{
		"index.html":         {"text/html; charset=utf-8", []byte("the window"), false},
		"wasm_exec.js":       {"application/javascript", []byte("shim"), false},
		"chaosrack-gio.wasm": {"application/wasm", gz.Bytes(), true},
	}, true)
	for _, at := range []string{"/", "/gio/"} {
		for name, want := range map[string]string{"": "the window", "index.html": "the window", "wasm_exec.js": "shim", "chaosrack-gio.wasm": "\x00asm"} {
			for _, accept := range []string{"", "gzip, br"} {
				q := httptest.NewRequest(http.MethodGet, at+name, http.NoBody)
				q.Header.Set("Accept-Encoding", accept)
				w := httptest.NewRecorder()
				r.ServeHTTP(w, q)
				got := w.Body.String()
				packed := w.Header().Get("Content-Encoding") == "gzip"
				if packed {
					got = want
					if !bytes.Equal(w.Body.Bytes(), gz.Bytes()) {
						t.Errorf("%s%s: not the bytes this program holds", at, name)
					}
				}
				if w.Code != http.StatusOK || got != want || packed != (accept != "" && name == "chaosrack-gio.wasm") {
					t.Errorf("%s%s for %q: %d %q, packed %v", at, name, accept, w.Code, got, packed)
				}
				if name == "chaosrack-gio.wasm" && w.Header().Get("Content-Type") != "application/wasm" {
					t.Errorf("the wasm's type: %q", w.Header().Get("Content-Type"))
				}
			}
		}
	}
}

// TestGioServe is chaosrack gio serve: the window at / and the standard page at
// /go/, with serve's own flags.
func TestGioServe(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("the window"), 0o600); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	// A test downloads nothing, so it has every build of the page.
	for _, build := range []*[]byte{&gowasm.Wasm, &gowasm.WasmExec, &tinywasm.Wasm, &tinywasm.WasmExec, &metersworker.Wasm} {
		if was := *build; len(was) == 0 {
			*build = []byte("\x00asm\x01\x00\x00\x00")
			defer func() { *build = was }()
		}
	}
	defer func() { gioPageDir = "" }()
	cmd := GioServe()
	cmd.SetArgs([]string{"--gio-page", dir, "--port", strconv.Itoa(port)})
	done := make(chan error, 1)
	go func() { done <- cmd.ExecuteContext(ctx) }()
	get := func(path string) string {
		for range 100 {
			resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d%s", port, path)) //nolint:noctx // this test's own server
			if err != nil {
				time.Sleep(50 * time.Millisecond)
				continue
			}
			b, err := io.ReadAll(resp.Body)
			resp.Body.Close() //nolint:errcheck,gosec // read
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
		t.Fatalf("no answer for %s", path)
		return ""
	}
	if s := get("/"); s != "the window" {
		t.Errorf("/ is not the window: %.80q", s)
	}
	if s := get("/go/"); !strings.Contains(s, goWasmURL) {
		t.Errorf("/go/ is not the standard page: %.80q", s)
	}
	stop()
	if err := <-done; err != nil {
		t.Error(err)
	}
}
