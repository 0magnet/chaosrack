//go:build !js && !(unix && !android && !ios)

package commands

import "github.com/spf13/cobra"

// x11CommandAdd adds nothing: there is no X11 window on this system.
func x11CommandAdd(*cobra.Command) {}
