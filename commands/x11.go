//go:build unix && !android && !ios

package commands

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/x11panel"
)

// x11CommandAdd adds chaosrack x11, the native panel preview in an X11
// window, which needs no cgo.
func x11CommandAdd(root *cobra.Command) {
	var opt x11panel.Options
	shared := true
	cmd := &cobra.Command{
		Use:   "x11",
		Short: "an experimental native X11 panel preview: the rack's dials, sweeping on their own",
		Long: "x11 opens a window on $DISPLAY (an X server or XWayland) on an experimental preview of the\n" +
			"panel drawn natively on the CPU, speaking the X protocol in Go: the rack's dials from the\n" +
			"committed catalog, each with its legend, LED ring and readout, every value sweeping on its\n" +
			"own. Nothing is wired to a rack, and no sound server is used. Close the window or press Q\n" +
			"to quit.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			controls, err := panelatlas.ControlsFromCatalog()
			if err != nil {
				return err
			}
			cmd.SilenceUsage = true
			opt.BenchOutput = os.Stdout
			opt.SharedMemoryOff = !shared
			return x11panel.Run(panelatlas.PanelNew(controls), opt)
		},
	}
	cmd.Flags().StringVar(&opt.Display, "display", "", "the X display to open (default $DISPLAY)")
	cmd.Flags().BoolVar(&shared, "shm", true, "draw from MIT-SHM shared memory where the server allows it; false sends every frame with PutImage")
	cmd.Flags().Float64Var(&opt.BenchSeconds, "bench", 0, "draw for this many seconds after a 1 s warmup, then print frame statistics as JSON and quit")
	root.AddCommand(cmd)
}
