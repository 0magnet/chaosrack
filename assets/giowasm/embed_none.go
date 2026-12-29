//go:build !gio || js || android

package giowasm

import "embed"

// Empty in the default build, in the app, and in the window's own wasm.
var files embed.FS
