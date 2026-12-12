//go:build unix && !js

package server

import (
	"context"
	"image/color"
	"os"

	"github.com/0magnet/progterm/glterm"
	"github.com/0magnet/websh/shell"

	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// panelInTab draws the rack on the tab of a progterm window the command was
// typed in (chaosrack-gio, chaosrack x11), and reports false, having drawn
// nothing, where it was typed in any other terminal.
func panelInTab(ctx context.Context, r *rackhost.Rack) (bool, error) {
	tty := os.Stdin
	if sh := shell.FromContext(ctx); sh != nil && sh.TTY != nil {
		tty = sh.TTY
	}
	ts, err := glterm.TabSurfaceOpen(tty)
	if err != nil {
		return false, nil //nolint:nilerr // not a window's tab: the terminal panel draws instead
	}
	// The page draws its model on black; the terminal panel's near-black
	// is for a terminal's cells.
	rackhost.SceneBackgroundSet(color.RGBA{A: 255})
	opt := rackcanvas.Options{
		Scene:        func(w, h int) (*rackpic.Image, error) { return r.Scene(w, h, 1) },
		RefreshEvery: r.RefreshEvery(),
	}
	if frameStats {
		opt.StatsOutput = os.Stderr
	}
	return true, rackcanvas.Run(ctx, ts, r, opt)
}
