//go:build unix && !js

package commands

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync/atomic"

	"github.com/0magnet/progterm/glterm"
	"github.com/0magnet/websh/console"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"mvdan.cc/sh/v3/interp"

	"github.com/0magnet/chaosrack/pkg/buildstamp"
	"github.com/0magnet/chaosrack/pkg/server"
)

// WindowOptions are a progterm window whose tabs each run websh in this
// process with chaosrack's commands, as the page's terminals do: start (gio
// start or x11 start) at the prompt takes the tab over with the rack, and
// Ctrl+C gives it back. The first tab runs first as if typed, when it is set.
func WindowOptions(start, first string) glterm.Options {
	greeting := "Type chaosrack " + start + " to run the rack in this tab, or chaosrack tui for its text panel.\n" +
		"Ctrl+C stops it and brings the prompt back.\n"
	var opened atomic.Bool
	return glterm.Options{
		Title: buildstamp.FrontEnd(),
		Run: func(tty *os.File, sig <-chan os.Signal) int {
			opt := console.Options{
				Host: "chaosrack", Greeting: greeting,
				In: tty, Out: tty, Signals: sig, Exec: windowExec,
				Env: []string{"TERM=xterm-256color", "COLORTERM=truecolor"},
			}
			if !opened.Swap(true) {
				opt.Run = first
			}
			code, err := console.Run(opt)
			if err != nil {
				fmt.Fprintln(tty, "chaosrack:", err) //nolint:errcheck // the tab shows it or nothing can
			}
			return code
		},
	}
}

// windowExec is the window's websh's hook for commands that are not its
// own: chaosrack, and rack, its older name in the page.
func windowExec(ctx context.Context, args []string) (int, bool) {
	if len(args) == 0 || (args[0] != "chaosrack" && args[0] != "rack") {
		return 0, false
	}
	hc := interp.HandlerCtx(ctx)
	root := New()
	root.SetArgs(args[1:])
	root.SetIn(hc.Stdin)
	root.SetOut(hc.Stdout)
	root.SetErr(hc.Stderr)
	root.SilenceErrors = true
	contextSetAll(ctx, root)
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(hc.Stderr, "chaosrack:", err) //nolint:errcheck // a closed stderr is not a reason to do anything else
		return 1, true
	}
	return 0, true
}

// windowCommand is chaosrack x11 or chaosrack gio: term opens the window at
// a prompt, and start opens it with the rack running in its first tab, or
// runs the rack in the tab it was typed in. open opens the window.
func windowCommand(name, short, long string, open func(opt glterm.Options) error) *cobra.Command {
	var font string
	cmd := &cobra.Command{
		Use:   name,
		Short: short,
		Long:  long,
		Args:  cobra.NoArgs,
	}
	term := &cobra.Command{
		Use:   "term",
		Short: "open the window at a websh prompt with chaosrack's commands",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			buildstamp.FrontEndSet("chaosrack-" + name)
			opt := WindowOptions(name+" start", "")
			opt.Font = font
			err := open(opt)
			server.RacksStop()
			return err
		},
	}
	start := &cobra.Command{
		Use:   "start",
		Short: "open the window with the rack running in its first tab, or run it in this window's tab",
		Long: "start opens the window and runs the rack in its first tab. Ctrl+C stops the rack and\n" +
			"brings the prompt back in that tab. Typed in a tab of a chaosrack window, it runs the\n" +
			"rack in that tab instead of opening another window.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if inTab, err := server.TabRack(cmd.Context()); inTab {
				return err
			}
			buildstamp.FrontEndSet("chaosrack-" + name)
			opt := WindowOptions(name+" start", startLine(name, cmd.Flags()))
			opt.Font = font
			err := open(opt)
			server.RacksStop()
			return err
		},
	}
	for _, c := range []*cobra.Command{term, start} {
		c.Flags().StringVar(&font, "font", "", `the terminal's font, "Family Size" (default the desktop terminal's)`)
	}
	server.TabRackFlags(start.Flags())
	cmd.AddCommand(term, start)
	return cmd
}

// startLine is chaosrack NAME start with the flags set on this one, for the
// new window's first tab to run; the font is the window's.
func startLine(name string, fs *pflag.FlagSet) string {
	line := "chaosrack " + name + " start"
	fs.Visit(func(f *pflag.Flag) {
		if f.Name == "font" {
			return
		}
		values := []string{f.Value.String()}
		if s, ok := f.Value.(pflag.SliceValue); ok {
			values = s.GetSlice() // a repeated flag, such as --set, again for each
		}
		for _, v := range values {
			line += " --" + f.Name + "=" + shellQuote(v)
		}
	})
	return line
}

// shellQuote quotes s for the window's shell.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
