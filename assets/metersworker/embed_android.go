package metersworker

import "embed"

// Empty on Android. The APK holds the build once for all its architectures
// and pkg/wasmfetch reads it from there, instead of every native library
// carrying its own copy.
var files embed.FS
