//go:build !js

package server

import (
	"errors"
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

// wasmSource gives a build which this binary may have to download when a page
// first asks for it.
type wasmSource struct {
	mu    sync.Mutex
	build wasmBuild
	fetch func() (wasm, wasmExec []byte, err error)
}

// wasmSourceOf is where a serve gets have, a build it may hold: from ensure
// (pkg/wasmfetch) if not, unless offline is why it may not download it.
func wasmSourceOf(have wasmBuild, ensure func(logf func(string, ...any)) ([]byte, []byte, error), offline error) *wasmSource {
	return &wasmSource{build: have, fetch: func() ([]byte, []byte, error) {
		if offline != nil {
			return nil, nil, offline
		}
		return ensure(log.Printf)
	}}
}

// errOffline is the page at url on a serve that may download nothing, or nil
// for one that may.
func (b pageBuilds) errOffline(url, what, doc string) error {
	if !b.offline {
		return nil
	}
	return errors.New("this server was started with --wasm, which downloads nothing. Compile " + what +
		" too and give it with a second --wasm, to have " + url + " (docs/" + doc + ")")
}

// load is the build. Requests during a download wait for that one, and one
// that failed is tried again by the next request.
func (s *wasmSource) load() (wasmBuild, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.build.present() {
		return s.build, nil
	}
	wasm, exec, err := s.fetch()
	if err != nil {
		return wasmBuild{}, err
	}
	s.build = wasmBuild{wasm: wasm, exec: exec, stamp: wasmStamp(wasm)}
	return s.build, nil
}

// file serves one file of the build, or says why there is none.
func (s *wasmSource) file(contentType string, of func(wasmBuild) []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		b, err := s.load()
		if err != nil {
			log.Printf("wasm: %s: %v", c.Request.URL.Path, err)
			c.String(http.StatusServiceUnavailable, "%s", err.Error())
			return
		}
		serveAsset(c, contentType, of(b))
	}
}
