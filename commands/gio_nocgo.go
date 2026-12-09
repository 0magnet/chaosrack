//go:build !cgo && !js

package commands

import "github.com/spf13/cobra"

// gioCommandAdd adds nothing: Gio's window needs cgo on Linux.
func gioCommandAdd(*cobra.Command) {}
