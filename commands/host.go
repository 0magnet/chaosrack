//go:build !js

package commands

import (
	"log"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/audiows"
	"github.com/0magnet/chaosrack/pkg/server"
	"github.com/0magnet/chaosrack/pkg/subcmds"
	"github.com/0magnet/chaosrack/pkg/uitool"
)

// platform adds what only a host has: the commands that need this machine —
// the server, its audio, a browser to drive, a window on X11.
func platform(root *cobra.Command) {
	root.AddCommand(server.Serve(), server.StreamCommand(), audiows.Command(), uitool.Command(), server.MCPCommand())
	x11CommandAdd(root)
}

// platformTUI gives chaosrack tui the flags that say where the rack is.
func platformTUI(cmd *cobra.Command) {
	cmd.Long = server.PanelHelp
	server.PanelFlags(cmd.Flags())
}

// rackDialer reaches the rack in a browser tab, for ctl and rack.
func rackDialer() subcmds.Dialer { return server.RackDialer() }

// panel runs the text panel: the rack here, or one in a page.
func panel(cmd *cobra.Command) error { return server.Panel(cmd.Context()) }

// Execute runs chaosrack. Both the repo-root main and cmd/chaosrack call it.
func Execute() {
	if err := New().Execute(); err != nil {
		log.Fatal("Failed to execute command: ", err)
	}
}
