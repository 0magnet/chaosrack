//go:build unix && !js

package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/0magnet/progterm/glterm"
	"github.com/0magnet/websh/console"
	"mvdan.cc/sh/v3/interp"
)

// windowGreeting is written above a tab's first prompt.
const windowGreeting = "Type chaosrack to run the rack in this tab. Ctrl+C stops it and brings the prompt back.\n"

// WindowOptions are a progterm window whose tabs each run websh in this
// process with chaosrack's commands, as the page's terminals do: chaosrack
// (or rack) at the prompt takes the tab over with the rack, and Ctrl+C gives
// it back. chaosrack-gio opens it on Gio and chaosrack x11 on X11.
func WindowOptions() glterm.Options {
	return glterm.Options{
		Title: "chaosrack",
		Run: func(tty *os.File, sig <-chan os.Signal) int {
			code, err := console.Run(console.Options{
				Host: "chaosrack", Greeting: windowGreeting,
				In: tty, Out: tty, Signals: sig, Exec: windowExec,
				Env: []string{"TERM=xterm-256color", "COLORTERM=truecolor"},
			})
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
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(hc.Stderr, "chaosrack:", err) //nolint:errcheck // a closed stderr is not a reason to do anything else
		return 1, true
	}
	return 0, true
}
