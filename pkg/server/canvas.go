//go:build !js

package server

import (
	"bytes"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/assets/canvaswasm"
	"github.com/0magnet/chaosrack/pkg/wasmfetch"
)

// canvasURL is where the canvas-only rack is served, here and on the site.
const canvasURL = "/canvas/"

// canvasSourceOf is where b's serve gets the canvas-only rack.
func canvasSourceOf(b pageBuilds) *wasmSource {
	return wasmSourceOf(b.canvas, wasmfetch.CanvasEnsure, b.errOffline(canvasURL, "cmd/chaosrack-canvas", "canvas-only.md"))
}

// mountCanvas serves the canvas-only rack (docs/canvas-only.md). Its build is
// asked for by its own page only.
func mountCanvas(r *gin.Engine, s *wasmSource) {
	page := func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html;charset=utf-8", canvasPage(pageAudioFeed(c.Request) != ""))
	}
	r.GET(canvasURL, page)
	r.GET(canvasURL+"index.html", page)
	r.GET(canvasURL+"wasm_exec.js", s.file("application/javascript", func(b wasmBuild) []byte { return b.exec }))
	r.GET(canvasURL+"chaosrack-canvas.wasm", s.file("application/wasm", func(b wasmBuild) []byte { return b.wasm }))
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
