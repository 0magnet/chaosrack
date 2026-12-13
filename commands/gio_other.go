//go:build !gio || (!js && !(cgo && unix))

package commands

import "github.com/spf13/cobra"

// gioCommandAdd adds nothing: Gio's window is only in the build with the gio
// tag, and natively only with cgo.
func gioCommandAdd(*cobra.Command, func(cmd *cobra.Command) error) {}
