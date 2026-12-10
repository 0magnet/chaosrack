//go:build unix && !android && !ios

package commands

import (
	"os"

	"github.com/0magnet/progterm/x11term"
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/x11panel"
)

// x11CommandAdd adds chaosrack x11, the window on X11 with websh and the rack
// in its tabs, and x11 preview, the knob-grid preview. Neither needs cgo.
func x11CommandAdd(root *cobra.Command) {
	var font string
	cmd := &cobra.Command{
		Use:   "x11",
		Short: "a native window on X11: websh with chaosrack's commands, and the rack in its tab",
		Long: "x11 opens a window on $DISPLAY (an X server or XWayland), speaking the X protocol in Go,\n" +
			"with websh in its tabs as in the page's terminals. Type chaosrack at its prompt and the rack\n" +
			"takes the tab over, heard on this machine's speakers; Ctrl+C stops it and brings the prompt\n" +
			"back. Ctrl+Shift+T opens another tab.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			opt := WindowOptions()
			opt.Font = font
			return x11term.Run(opt)
		},
	}
	cmd.Flags().StringVar(&font, "font", "", `the terminal's font, "Family Size" (default the desktop terminal's)`)
	cmd.AddCommand(x11PreviewCommand())
	root.AddCommand(cmd)
}

// x11PreviewCommand is chaosrack x11 preview, the dials sweeping on their own.
func x11PreviewCommand() *cobra.Command {
	var opt x11panel.Options
	shared := true
	cmd := &cobra.Command{
		Use:   "preview",
		Short: "an experimental native X11 panel preview: the rack's dials, sweeping on their own",
		Long: "preview opens a window on an experimental preview of the panel drawn natively on the CPU:\n" +
			"the rack's dials from the committed catalog, each with its legend, LED ring and readout,\n" +
			"every value sweeping on its own. Nothing is wired to a rack, and no sound server is used.\n" +
			"Close the window or press Q to quit.",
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
	return cmd
}
