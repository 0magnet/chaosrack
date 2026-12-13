//go:build gio && js

// Command chaosrack-gio is chaosrack's Gio window built for a browser (make
// gio-wasm): progterm's terminal (gioterm) on Gio's WebGL canvas, with websh
// in each tab and chaosrack's commands in it. Its first tab runs chaosrack
// gio start, the rack taking the tab over and heard through Web Audio; Ctrl+C
// stops it and brings the prompt back. See docs/gio-wasm.md.
//
// On a desktop or a phone the same window is chaosrack gio, in the binary
// built with -tags gio.
package main
