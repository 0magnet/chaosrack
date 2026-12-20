//go:build js && wasm && canvasonly

// Command chaosrack-player plays a scene on one WebGL 2 canvas with no
// panel: the player.wasm of the standalone page `chaosrack scene export`
// writes (docs/scenes.md "Standalone pages"). It builds only for js/wasm
// with the canvasonly tag, which leaves the DOM page's files out, and the
// sceneplayer tag, which leaves out the models it never draws:
//
//	GOOS=js GOARCH=wasm go build -tags canvasonly,sceneplayer -o player.wasm ./cmd/chaosrack-player
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/0magnet/chaosrack/pkg/sceneplayerweb"
)

func main() {
	if err := sceneplayerweb.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack-player:", err)
		os.Exit(1)
	}
}
