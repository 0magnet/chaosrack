// Package hybridwasm holds the page with its panel drawn on canvases
// (cmd/chaosrack-hybrid, docs/hybrid.md): its wasm build and the wasm_exec.js
// that starts it. Its page is the rack's own (assets.IndexTemplate).
//
// The build is not in the repository. `make hybrid-wasm` writes it here; a
// binary built without it has an empty Wasm, which pkg/wasmfetch fetches when
// /hybrid/ is first asked for.
package hybridwasm

func read(name string) []byte {
	b, _ := files.ReadFile(name) //nolint:errcheck // absent is empty, which is what callers test for
	return b
}

// Wasm is the hybrid build, or empty in a binary built without one.
var Wasm = read("chaosrack-hybrid.wasm")

// WasmExec is the wasm_exec.js of the toolchain Wasm was built with.
var WasmExec = read("wasm_exec.js")
