//go:build cgo && !js

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/0magnet/chaosrack/gio/controlsurface"
	"github.com/0magnet/chaosrack/gio/giopanel"
	"github.com/0magnet/chaosrack/gio/giosurface"
	"github.com/0magnet/chaosrack/pkg/hostaudio"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "preview" {
		previewRun(os.Args[2:])
		return
	}
	var (
		bench       float64
		audioSource string
		mute        bool
		noScene     bool
		logSets     bool
	)
	flag.Float64Var(&bench, "bench", 0, "draw every frame for this many seconds after a 1 s warmup, then print frame statistics as JSON and quit")
	flag.StringVar(&audioSource, "audio-source", "monitor", "what the rack's capture records: monitor (what is playing), default (the input), or a source ID")
	flag.BoolVar(&mute, "mute", false, "do not play the rack on this machine's speakers")
	flag.BoolVar(&noScene, "no-scene", false, "leave out the pane that draws the model")
	flag.BoolVar(&logSets, "log-sets", false, "write every change made on the panel to stdout, with the value the rack reads back")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: chaosrack-gio [flags]\n       chaosrack-gio preview [--bench s]")
		flag.PrintDefaults()
	}
	flag.Parse()
	r, err := rackhost.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack-gio:", err)
		os.Exit(1)
	}
	r.SetAudioSource(audioSource)
	if !mute {
		// Heard once a generator is switched on and pinned to a speaker,
		// as with the terminal panel. Run exits the process, which closes
		// the stream.
		r.SetSpeaker(hostaudio.New(r.Fill, r.SampleRate()))
	}
	opt := giosurface.Options{BenchSeconds: bench, BenchOutput: os.Stdout, RefreshEvery: r.RefreshEvery(), Title: "chaosrack"}
	if !noScene {
		opt.Scene = func(w, h int) (*rackpic.Image, error) { return r.Scene(w, h, 1) }
	}
	var rack controlsurface.Rack = r
	if logSets {
		rack = rackLogged{rack: r, out: os.Stdout}
	}
	giosurface.Run(rack, opt)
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
