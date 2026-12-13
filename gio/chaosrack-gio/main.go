//go:build gio && cgo && !js

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/0magnet/progterm/gioterm"

	"github.com/0magnet/chaosrack/commands"
	"github.com/0magnet/chaosrack/gio/giochrome"
	"github.com/0magnet/chaosrack/gio/giopanel"
	"github.com/0magnet/chaosrack/gio/scenegl"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/scenelayer"
	"github.com/0magnet/chaosrack/pkg/server"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "preview" {
		previewRun(os.Args[2:])
		return
	}
	var font string
	flag.StringVar(&font, "font", "", `the terminal's font, "Family Size" (default the desktop terminal's)`)
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: chaosrack-gio [--font f]\n       chaosrack-gio preview [--bench s]")
		flag.PrintDefaults()
	}
	flag.Parse()
	// The rack's panel, Info and equations in windows, as the page has them.
	rackcanvas.ChromeOpenerSet(scenelayer.ChromeOpener(giochrome.Open))
	// The model is drawn on the GPU, over the rack's pane.
	server.SceneLayerNew = func() scenelayer.Layer { return scenegl.New() }
	opt := commands.WindowOptions()
	opt.Font = font
	if err := gioterm.Run(opt); err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack-gio:", err)
		os.Exit(1)
	}
}

// previewRun is the knob-grid preview, its dials sweeping on their own.
func previewRun(args []string) {
	fs := flag.NewFlagSet("preview", flag.ExitOnError)
	opt := giopanel.Options{BenchOutput: os.Stdout}
	fs.Float64Var(&opt.BenchSeconds, "bench", 0, "draw for this many seconds after a 1 s warmup, then print frame statistics as JSON and quit")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	controls, err := panelatlas.ControlsFromCatalog()
	if err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack-gio:", err)
		os.Exit(1)
	}
	giopanel.Run(giopanel.PanelNew(panelatlas.PanelNew(controls)), opt)
}
