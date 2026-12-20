// Package sceneplayer holds the standalone scene player's wasm build
// (cmd/chaosrack-player) with the wasm_exec.js it runs with, and the page
// `chaosrack scene export` writes around them (docs/scenes.md "Standalone
// pages").
//
// The build is not in the repository. `make sceneplayer` writes it here, and
// CI publishes it with the page's wasm builds, which every release binary
// embeds. A binary built without it has an empty Wasm, and scene export
// says how to build it.
package sceneplayer

import _ "embed"

// IndexTemplate is the html/template source of the page, given an
// IndexData.
//
//go:embed index.tmpl.html
var IndexTemplate string

func read(name string) []byte {
	b, _ := files.ReadFile(name) //nolint:errcheck // absent is empty, which is what callers test for
	return b
}

// Wasm is the player's build, or empty in a binary built without one.
var Wasm = read("player.wasm")

// WasmExec is the wasm_exec.js of the toolchain Wasm was built with.
var WasmExec = read("wasm_exec.js")

// Has reports whether the player's build is in this binary.
func Has() bool { return len(Wasm) > 0 && len(WasmExec) > 0 }

// TinyWasm is the player built with TinyGo (`make tinysceneplayer`), or
// empty in a binary built without one, and TinyWasmExec the wasm_exec.js it
// runs with.
var (
	TinyWasm     = read("player-tiny.wasm")
	TinyWasmExec = read("tinygo_wasm_exec.js")
)

// TinyHas reports whether the TinyGo build of the player is in this binary.
func TinyHas() bool { return len(TinyWasm) > 0 && len(TinyWasmExec) > 0 }
