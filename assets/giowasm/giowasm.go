// Package giowasm holds Gio's window built for a browser (gio/chaosrack-gio,
// docs/gio-wasm.md): its page, its wasm build and the wasm_exec.js that starts
// it.
//
// Only a build with the gio tag carries them, and only when `make
// gio-wasm-embed` wrote them here first; they are not in the repository.
package giowasm

func read(name string) []byte {
	b, _ := files.ReadFile(name) //nolint:errcheck // absent is empty, which is what callers test for
	return b
}

// WasmGz is the build, gzipped, or empty in a program without it.
var WasmGz = read("chaosrack-gio.wasm.gz")

// WasmExec is the wasm_exec.js of the toolchain the wasm was built with.
var WasmExec = read("wasm_exec.js")

// Index is the page that opens the window.
var Index = read("index.html")
