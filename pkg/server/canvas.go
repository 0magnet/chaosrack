//go:build !js

package server

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/assets/canvaswasm"
	"github.com/0magnet/chaosrack/pkg/wasmfetch"
)

// canvasURL is where the canvas-only rack is served, here and on the site.
const canvasURL = "/canvas/"

// errCanvasOffline is /canvas/ on a serve that may download nothing.
var errCanvasOffline = errors.New("this server was started with --wasm, which downloads nothing. " +
	"Compile the canvas-only rack too and give it with a second --wasm (docs/canvas-only.md)")

// canvasSource gives the canvas-only rack's build, which this binary may have
// to download when it is first asked for.
type canvasSource struct {
	mu    sync.Mutex
	build wasmBuild
	fetch func() (wasm, wasmExec []byte, err error)
}

// load is the build. Requests during a download wait for that one, and one
// that failed is tried again by the next request.
func (s *canvasSource) load() (wasmBuild, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.build.present() {
		return s.build, nil
	}
	wasm, exec, err := s.fetch()
	if err != nil {
		return wasmBuild{}, err
	}
	s.build = wasmBuild{wasm: wasm, exec: exec}
	return s.build, nil
}

// canvasSourceOf is where b's serve gets the canvas-only rack.
func canvasSourceOf(b pageBuilds) *canvasSource {
	s := &canvasSource{build: b.canvas, fetch: func() ([]byte, []byte, error) { return wasmfetch.CanvasEnsure(log.Printf) }}
	if b.offline {
		s.fetch = func() ([]byte, []byte, error) { return nil, nil, errCanvasOffline }
	}
	return s
}

// mountCanvas serves the canvas-only rack (docs/canvas-only.md). Its build is
// asked for by its own page only.
func mountCanvas(r *gin.Engine, s *canvasSource) {
	page := func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html;charset=utf-8", canvasPage(pageAudioFeed(c.Request) != ""))
	}
	r.GET(canvasURL, page)
	r.GET(canvasURL+"index.html", page)
	file := func(contentType string, of func(wasmBuild) []byte) gin.HandlerFunc {
		return func(c *gin.Context) {
			b, err := s.load()
			if err != nil {
				log.Printf("canvas: %v", err)
				c.String(http.StatusServiceUnavailable, "%s", err.Error())
				return
			}
			serveAsset(c, contentType, of(b))
		}
	}
	r.GET(canvasURL+"wasm_exec.js", file("application/javascript", func(b wasmBuild) []byte { return b.exec }))
	r.GET(canvasURL+"chaosrack-canvas.wasm", file("application/wasm", func(b wasmBuild) []byte { return b.wasm }))
}

// canvasPage is the page, told to take this computer's sound from /ws when
// the server captures it.
func canvasPage(audio bool) []byte {
	if !audio {
		return canvaswasm.Index
	}
	return bytes.Replace(canvaswasm.Index, []byte("</head>"), []byte("<script>window.__crAudio=\"ws\";</script>\n</head>"), 1)
}

// The rates a /ws client may ask for with ?rate=.
const audioRateMin, audioRateMax = 8000, 192000

// audioRateAsked is the rate in ?rate=, or serve's own for none and for one
// out of range.
func audioRateAsked(rate string, own int) int {
	n, err := strconv.Atoi(rate)
	if err != nil || n < audioRateMin || n > audioRateMax {
		return own
	}
	return n
}
