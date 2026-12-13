//go:build gio && !cgo && !js

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "chaosrack-gio: Gio's window needs cgo; build with CGO_ENABLED=1 and a C compiler, or run chaosrack x11")
	os.Exit(1)
}
