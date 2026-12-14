//go:build gio && js

package commands

import (
	"errors"

	"github.com/spf13/cobra"
)

// gioCommandAdd adds chaosrack gio start, the rack on this tab of the Gio
// window in a browser, run by tabRack.
func gioCommandAdd(root *cobra.Command, tabRack func(cmd *cobra.Command) error) {
	cmd := &cobra.Command{
		Use:   "gio",
		Short: "the rack in this tab of the Gio window",
		Args:  cobra.NoArgs,
	}
	start := &cobra.Command{
		Use:   "start",
		Short: "run the rack in this tab; Ctrl+C stops it and brings the prompt back",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if tabRack == nil {
				return errors.New("no Gio window here")
			}
			return tabRack(cmd)
		},
	}
	start.Flags().StringArray("set", nil, "a control to start on, id=value, as chaosrack ctl sets one in a page; again for more")
	cmd.AddCommand(start)
	root.AddCommand(cmd)
}
