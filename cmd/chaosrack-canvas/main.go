//go:build js && wasm && canvasonly

// Command chaosrack-canvas is the rack on one WebGL 2 canvas and nothing
// else of the page (docs/canvas-only.md). It builds only for js/wasm with the
// canvasonly tag, which leaves the DOM page's files out of the module:
//
//	GOOS=js GOARCH=wasm go build -tags canvasonly -o chaosrack-canvas.wasm ./cmd/chaosrack-canvas
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/0magnet/chaosrack/pkg/buildstamp"
	"github.com/0magnet/chaosrack/pkg/canvasweb"
)

func main() {
	buildstamp.FrontEndSet("chaosrack-canvas-wasm")
	if err := canvasweb.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack-canvas:", err)
		os.Exit(1)
	}
}
