// Package canvaswasm holds the canvas-only rack (cmd/chaosrack-canvas,
// docs/canvas-only.md): its page, its wasm build and the wasm_exec.js that
// starts it.
//
// The build is not in the repository. `make canvas-wasm` writes it here; a
// binary built without it has an empty Wasm, which pkg/wasmfetch fetches when
// /canvas/ is first asked for.
package canvaswasm

import _ "embed" // Index

func read(name string) []byte {
	b, _ := files.ReadFile(name) //nolint:errcheck // absent is empty, which is what callers test for
	return b
}

// Index is the page. It loads its two files from beside it.
//
//go:embed index.html
var Index []byte

// Wasm is the canvas-only build, or empty in a binary built without one.
var Wasm = read("chaosrack-canvas.wasm")

// WasmExec is the wasm_exec.js of the toolchain Wasm was built with.
var WasmExec = read("wasm_exec.js")
