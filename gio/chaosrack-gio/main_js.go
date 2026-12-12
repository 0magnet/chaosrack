//go:build js

package main

import (
	"context"
	"fmt"
	"image/color"
	"os"

	"github.com/0magnet/progterm/gioterm"
	"github.com/0magnet/progterm/glterm"
	"github.com/0magnet/progterm/tabshell"
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/commands"
	"github.com/0magnet/chaosrack/gio/giochrome"
	"github.com/0magnet/chaosrack/gio/scenegl"
	"github.com/0magnet/chaosrack/pkg/hostaudio"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/scenelayer"
)

// windowGreeting is written above a tab's first prompt.
const windowGreeting = "Type chaosrack to run the rack in this tab. Ctrl+C stops it and brings the prompt back.\n"

// main is the window in a browser: Gio draws it on a WebGL canvas, and each
// tab runs websh in this process with no pty (tabshell).
func main() {
	// The rack's panel, Info and equations in windows, as the page has them.
	rackcanvas.ChromeOpenerSet(scenelayer.ChromeOpener(giochrome.Open))
	err := gioterm.Run(glterm.Options{
		Title: "chaosrack",
		RunStream: func(t *glterm.TabStream, sig <-chan os.Signal) int {
			return tabshell.Run(t, sig, tabshell.Options{
				Host:     "chaosrack",
				Greeting: windowGreeting,
				Env:      []string{"TERM=xterm-256color", "COLORTERM=truecolor"},
				Exec: func(ctx context.Context, args []string) (int, bool) {
					if len(args) == 0 || (args[0] != "chaosrack" && args[0] != "rack") {
						return 0, false
					}
					return commands.ShellWithPanel(ctx, args, func(cmd *cobra.Command) error {
						return rackInTab(cmd.Context(), t)
					}), true
				},
			})
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack-gio:", err)
	}
}

// rackInTab runs the rack on the tab t until ctx ends (Ctrl+C at the shell),
// heard through Web Audio, as the native window runs it (server.Panel).
func rackInTab(ctx context.Context, t *glterm.TabStream) error {
	r, err := rackhost.New()
	if err != nil {
		return err
	}
	sp := hostaudio.New(r.Fill, r.SampleRate())
	defer sp.Close()
	r.SetSpeaker(sp)
	ts, err := t.SurfaceOpen()
	if err != nil {
		return err
	}
	// The page draws its model on black, as the native window does.
	rackhost.SceneBackgroundSet(color.RGBA{A: 255})
	// The model is drawn on the GPU over the pane, at its full size.
	sl := scenelayer.New(ts, scenegl.New(), func(w, h int) *sceneframe.Frame {
		f, _ := r.SceneFrame(w, h) //nolint:errcheck // a model that fails is dark, as on the CPU
		return f
	})
	return sl.RunBeside(ctx, func() error {
		return rackcanvas.Run(ctx, ts, r, rackcanvas.Options{
			Scene:        sl.CanvasScene,
			RefreshEvery: r.RefreshEvery(),
		})
	})
}
