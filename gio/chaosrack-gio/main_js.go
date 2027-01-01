//go:build gio && js

package main

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"os"
	"strings"
	"sync"

	"github.com/0magnet/progterm/gioterm"
	"github.com/0magnet/progterm/glterm"
	"github.com/0magnet/progterm/tabshell"
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/commands"
	"github.com/0magnet/chaosrack/gio/giochrome"
	"github.com/0magnet/chaosrack/gio/scenegl"
	"github.com/0magnet/chaosrack/pkg/buildstamp"
	"github.com/0magnet/chaosrack/pkg/hostaudio"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/scenelayer"
)

// windowGreeting is written above a tab's first prompt.
const windowGreeting = "Type chaosrack gio start to run the rack in this tab, or chaosrack tui for its text panel.\n" +
	"Ctrl+C stops it and brings the prompt back.\n"

// main is the window in a browser: Gio draws it on a WebGL canvas, and each
// tab runs websh in this process with no pty (tabshell). The first tab starts
// the rack, as chaosrack gio start does on a desktop.
func main() {
	// The rack's panel, Info and equations in windows, as the page has them.
	rackcanvas.ChromeOpenerSet(scenelayer.ChromeOpener(giochrome.Open))
	keyboardFollowsMouse()
	buildstamp.FrontEndSet("chaosrack-gio-wasm")
	var opened sync.Once
	err := gioterm.Run(glterm.Options{
		Title: buildstamp.FrontEnd(),
		RunStream: func(t *glterm.TabStream, sig <-chan os.Signal) int {
			opt := tabshell.Options{
				Host:     "chaosrack",
				Greeting: windowGreeting,
				Env:      []string{"TERM=xterm-256color", "COLORTERM=truecolor"},
				Exec: func(ctx context.Context, args []string) (int, bool) {
					if len(args) == 0 || (args[0] != "chaosrack" && args[0] != "rack") {
						return 0, false
					}
					return commands.ShellWithRunners(ctx, args, commands.RackRunners{
						TUI: func(cmd *cobra.Command) error { return tuiInTab(cmd.Context()) },
						TabRack: func(cmd *cobra.Command) error {
							sets, _ := cmd.Flags().GetStringArray("set") //nolint:errcheck // gio start always has --set
							return rackInTab(cmd.Context(), t, sets)
						},
					}), true
				},
			}
			opened.Do(func() { opt.Run = "chaosrack gio start" })
			return tabshell.Run(t, sig, opt)
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "chaosrack:", err)
	}
}

// rackStart is the rack with its sound, heard through Web Audio until stop.
func rackStart(ctx context.Context) (r *rackhost.Rack, stop func(), err error) {
	r, err = rackhost.New()
	if err != nil {
		return nil, nil, err
	}
	go r.RadioLookup(ctx) //nolint:errcheck // the dial stays empty, as the page's does, if the directory does not answer
	sp := hostaudio.New(r.Fill, r.SampleRate())
	r.SetSpeaker(sp)
	return r, sp.Close, nil
}

// rackInTab runs the rack on the tab t until ctx ends (Ctrl+C at the shell),
// as the native window runs it (server.TabRack), its controls first set as
// sets say (id=value).
func rackInTab(ctx context.Context, t *glterm.TabStream, sets []string) error {
	r, stop, err := rackStart(ctx)
	if err != nil {
		return err
	}
	defer stop()
	for _, s := range sets {
		id, value, ok := strings.Cut(s, "=")
		if !ok {
			return fmt.Errorf("--set %s: want id=value", s)
		}
		if err := r.Set(id, value); err != nil {
			return fmt.Errorf("--set %s: %w", s, err)
		}
	}
	ts, err := t.SurfaceOpen()
	if err != nil {
		return err
	}
	// The page draws its model on black, as the native window does.
	rackhost.SceneBackgroundSet(color.RGBA{A: 255})
	// The model is drawn on the GPU over the pane, at its full size.
	sl := scenelayer.New(ts, scenegl.New(), r)
	return sl.RunBeside(ctx, func() error {
		return rackcanvas.Run(ctx, ts, r, rackcanvas.Options{
			Scene:        sl.CanvasScene,
			ScenePaneSet: sl.ScenePaneSet, SceneCoversSet: sl.SceneCoversSet,
			RefreshEvery: r.RefreshEvery(),
			Probe:        probeServe(),
		})
	})
}

// tuiInTab runs the rack's text panel on the shell's own stdio until it is
// quit.
func tuiInTab(ctx context.Context) error {
	tctx, ok := racktui.WithShellScreen(ctx)
	if !ok {
		return errors.New("no terminal")
	}
	r, stop, err := rackStart(ctx)
	if err != nil {
		return err
	}
	defer stop()
	return racktui.Run(tctx, r)
}
