//go:build !js

package server

import (
	htmpl "html/template"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/wasmfetch"
)

// hybridURL is where the page with its panel on canvases is served, here and
// on the site, and hybridWasmURL its build.
const (
	hybridURL     = "/hybrid/"
	hybridWasmURL = hybridURL + "chaosrack-hybrid.wasm"
)

// hybridSourceOf is where b's serve gets the hybrid page's build.
func hybridSourceOf(b pageBuilds) *wasmSource {
	return wasmSourceOf(b.hybrid, wasmfetch.HybridEnsure, b.errOffline(hybridURL, "cmd/chaosrack-hybrid", "hybrid.md"))
}

// mountHybrid serves the hybrid page (docs/hybrid.md): the page at / with
// another build, which is asked for when it is opened. data is what this
// server has for a page, and exec starts the build where it has no shim yet.
func mountHybrid(r *gin.Engine, s *wasmSource, exec []byte, data func(*gin.Context) htmlTemplateData) {
	page := func(c *gin.Context) {
		d := data(c)
		if own := s.exec(); len(own) > 0 {
			exec = own
		}
		d.WasmExecJs = htmpl.JS(exec) //nolint:gosec // a wasm_exec.js of this binary or of a Go toolchain, not request data
		d.WasmURL, d.WasmGzB64, d.WasmSwitch = hybridWasmURL, "", ""
		serveInlineWasm(c, d)
	}
	r.GET(hybridURL, page)
	r.GET(hybridURL+"index.html", page)
	r.GET(hybridWasmURL, s.file("application/wasm", func(b wasmBuild) []byte { return b.wasm }))
}

// exec is the wasm_exec.js of a build that is here already.
func (s *wasmSource) exec() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.build.exec
}
