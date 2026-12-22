//go:build unix && !js

package server

import (
	"context"
	"image/color"
	"os"

	"github.com/0magnet/progterm/glterm"
	"github.com/0magnet/websh/shell"

	"github.com/0magnet/chaosrack/pkg/hostaudio"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/scenelayer"
)

// TabRack runs the rack on the tab of a progterm window the command was typed
// in (gio start, x11 start) until ctx ends, and reports false, having run
// nothing, where it was typed in any other terminal.
func TabRack(ctx context.Context) (bool, error) {
	tty := os.Stdin
	if sh := shell.FromContext(ctx); sh != nil && sh.TTY != nil {
		tty = sh.TTY
	}
	ts, err := glterm.TabSurfaceOpen(tty)
	if err != nil {
		return false, nil //nolint:nilerr // not a window's tab
	}
	servePprof()
	r, err := rackhost.New()
	if err != nil {
		ts.Close()
		return true, err
	}
	r.SetAudioSource(audioSource)
	if err := shaderStart(r); err != nil {
		ts.Close()
		return true, err
	}
	videoStop, err := videoOutStart(r)
	if err != nil {
		ts.Close()
		return true, err
	}
	defer videoStop()
	if err := cameraStart(r); err != nil {
		ts.Close()
		return true, err
	}
	if err := controlsStart(r); err != nil {
		ts.Close()
		return true, err
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	if err := remoteControlStart(ctx, r); err != nil {
		ts.Close()
		return true, err
	}
	go r.RadioLookup(ctx) //nolint:errcheck // the dial stays empty, as the page's does, if the directory does not answer
	// The rack is heard on this machine's speakers once a generator is
	// switched on, and is silent again when it stops.
	sp := hostaudio.New(r.Fill, r.SampleRate())
	defer sp.Close()
	defer r.CameraClose()
	r.SetSpeaker(speakerFor(r, sp))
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
	if SceneLayerNew != nil {
		// The window draws the model on the GPU, at the pane's full size.
		sl := scenelayer.New(ts, SceneLayerNew(), r)
		opt.Scene, opt.ScenePaneSet = sl.CanvasScene, sl.ScenePaneSet
		return true, sl.RunBeside(ctx, func() error { return rackcanvas.Run(ctx, ts, r, opt) })
	}
	return true, rackcanvas.Run(ctx, ts, r, opt)
}

// SceneLayerNew makes, when set, a GPU layer for the window to draw the model
// on in place of the CPU picture. The Gio window (chaosrack gio) sets it.
var SceneLayerNew func() scenelayer.Layer
