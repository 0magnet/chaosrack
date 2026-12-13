//go:build unix && !android && !ios

package commands

import (
	"github.com/0magnet/progterm/x11term"
	"github.com/spf13/cobra"
)

// x11CommandAdd adds chaosrack x11, the window on X11 with websh and the rack
// in its tabs. It needs no cgo.
func x11CommandAdd(root *cobra.Command) {
	root.AddCommand(windowCommand("x11",
		"a native window on X11: websh with chaosrack's commands, and the rack in its tab",
		"x11 opens a window on $DISPLAY (an X server or XWayland), speaking the X protocol in Go,\n"+
			"with websh in its tabs as in the page's terminals. x11 start runs the rack in its first\n"+
			"tab, heard on this machine's speakers; Ctrl+C stops it and brings the prompt back.\n"+
			"Ctrl+Shift+T opens another tab.",
		x11term.Run))
}
