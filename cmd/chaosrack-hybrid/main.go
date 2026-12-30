//go:build js && wasm && hybrid

// Command chaosrack-hybrid is the page with its panel drawn on canvases
// (docs/hybrid.md). It builds only for js/wasm with the hybrid tag, so the
// painter is no part of the page at /:
//
//	GOOS=js GOARCH=wasm go build -tags hybrid -o chaosrack-hybrid.wasm ./cmd/chaosrack-hybrid
package main

import (
	"github.com/0magnet/chaosrack/commands"
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/buildstamp"
)

func main() {
	buildstamp.FrontEndSet("chaosrack-hybrid-wasm")
	attractor.Command = commands.Shell
	attractor.Run()
}
