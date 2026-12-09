//go:build cgo && !js

package commands

import (
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/giopanel"
)

// gioCommandAdd adds chaosrack gio, the native panel preview. Gio's window
// needs cgo on Linux, so a build without cgo has no gio command.
func gioCommandAdd(root *cobra.Command) {
	root.AddCommand(&cobra.Command{
		Use:   "gio",
		Short: "an experimental native Gio panel preview: the rack's dials, sweeping on their own",
		Long: "gio opens a window on an experimental preview of the panel drawn natively with Gio:\n" +
			"the rack's dials from the committed catalog, each with its legend, LED ring and readout,\n" +
			"every value sweeping on its own. Nothing is wired to a rack, and no sound server is used.\n" +
			"Close the window or press Q to quit.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			controls, err := giopanel.ControlsFromCatalog()
			if err != nil {
				return err
			}
			giopanel.Run(giopanel.PanelNew(controls))
			return nil
		},
	})
}
