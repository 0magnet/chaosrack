//go:build gio

// Command chaosrack-gio is chaosrack in a native window drawn with Gio:
// progterm's terminal (gioterm) with websh in each tab and chaosrack's
// commands in it, as in the page's terminals. Type chaosrack at the prompt
// and the rack takes the tab over: the rack engine itself (pkg/rackhost),
// heard on this machine's speakers, every module laid out in its bay and
// every control drawn on the CPU from the panel's atlas (pkg/rackcanvas),
// with the model in a pane over it. Ctrl+C stops the rack and brings the
// prompt back.
//
// `chaosrack-gio preview` opens the older knob-grid preview instead, whose
// dials sweep on their own.
//
// It builds only with the gio tag so that chaosrack's default build stays pure
// Go: Gio's window needs cgo on Linux. `chaosrack x11` is the same window
// over the X protocol in Go, with no cgo.
//
// Built for js/wasm (make gio-wasm) it is the same window in a browser, on
// Gio's WebGL canvas, with the rack heard through Web Audio. See
// docs/gio-wasm.md.
package main
