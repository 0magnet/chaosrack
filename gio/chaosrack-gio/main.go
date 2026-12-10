//go:build cgo && !js

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/0magnet/chaosrack/gio/giopanel"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
)

func main() {
	opt := giopanel.Options{BenchOutput: os.Stdout}
	flag.Float64Var(&opt.BenchSeconds, "bench", 0, "draw for this many seconds after a 1 s warmup, then print frame statistics as JSON and quit")
	flag.Parse()
	controls, err := panelatlas.ControlsFromCatalog()
	if err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack-gio:", err)
		os.Exit(1)
	}
	giopanel.Run(giopanel.PanelNew(panelatlas.PanelNew(controls)), opt)
}
