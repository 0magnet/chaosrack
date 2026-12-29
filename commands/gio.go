//go:build gio && cgo && unix && !js

package commands

import (
	"os"
	"runtime"

	"github.com/0magnet/progterm/gioterm"
	"github.com/0magnet/progterm/glterm"
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/gio/giochrome"
	"github.com/0magnet/chaosrack/gio/scenegl"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/scenelayer"
	"github.com/0magnet/chaosrack/pkg/server"
)

// gioCommandAdd adds chaosrack gio, the window drawn with Gio.
func gioCommandAdd(root *cobra.Command, _ func(cmd *cobra.Command) error) {
	gio := windowCommand("gio",
		"a native window drawn with Gio: websh with chaosrack's commands, and the rack in its tab",
		"gio opens a window drawn with Gio (X11, Wayland, macOS or Android) with websh in its tabs,\n"+
			"as in the page's terminals. gio start runs the rack in its first tab, its model drawn on\n"+
			"the GPU; Ctrl+C stops it and brings the prompt back. Ctrl+Shift+T opens another tab.\n"+
			"gio serve has the same window in a browser.",
		gioOpen)
	gio.AddCommand(server.GioServe())
	root.AddCommand(gio)
}

// gioOpen opens the Gio window, with the rack's windows and its model drawn
// by Gio in its tabs.
func gioOpen(opt glterm.Options) error {
	// An Android app starts in /, where nothing can be written; websh's
	// files are in its home, the app's files directory.
	if runtime.GOOS == "android" {
		if home, err := os.UserHomeDir(); err == nil {
			_ = os.Chdir(home) //nolint:errcheck // the shell starts in / as before
		}
	}
	rackcanvas.TouchFirstSet(runtime.GOOS == "android" || runtime.GOOS == "ios")
	micPermissionAskSet()
	rackcanvas.ChromeOpenerSet(scenelayer.ChromeOpener(giochrome.Open))
	server.SceneLayerNew = func() scenelayer.Layer { return scenegl.New() }
	outputWindowSet()
	return gioterm.Run(opt)
}
