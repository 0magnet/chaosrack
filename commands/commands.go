// Package commands assembles the one chaosrack command, the same command on
// every target: on a host it is this binary, and in the page it is what the
// page's terminals run when chaosrack is typed there.
//
// chaosrack tui is the rack's text panel. Where it finds the rack is the only
// thing that differs: in the page the rack is the process the command runs
// in, and on a host it runs here or in a page reached over a cable (host.go).
// The subcommands that need a host — serve, audiows, uitool, x11 — are only
// in the host build, and gio only in the build with the gio tag.
package commands

import (
	"context"
	"fmt"

	"github.com/0magnet/calvin/clihelp"
	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/stlgen"
	"github.com/0magnet/chaosrack/pkg/subcmds"
)

// RackRunners are how a build runs the rack for the commands that run it,
// where they differ from the build's own.
type RackRunners struct {
	// TUI draws the text panel for chaosrack tui. Nil is the build's own.
	TUI func(cmd *cobra.Command) error
	// TabRack runs the rack on the tab for chaosrack gio start, in a build
	// whose tabs are not ptys (the Gio window in a browser).
	TabRack func(cmd *cobra.Command) error
}

// New is the chaosrack command, built fresh: in the page it runs once per
// time it is typed, and flags must not carry over from the last time.
func New() *cobra.Command { return NewWithRunners(RackRunners{}) }

// NewWithRunners is New with the rack run as r says in place of this
// target's own way.
func NewWithRunners(r RackRunners) *cobra.Command {
	if r.TUI == nil {
		r.TUI = panel
	}
	root := &cobra.Command{
		Use:          "chaosrack",
		Short:        "an analog computer: a rack of instruments for dynamical systems and audio signals",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
	}
	root.AddCommand(tuiCommand(r.TUI))
	root.AddCommand(subcmds.Commands(rackDialer())...)
	root.AddCommand(stlgen.Command())
	platform(root)
	gioCommandAdd(root, r.TabRack)
	clihelp.Init(root, "chaosrack")
	return root
}

// tuiCommand is chaosrack tui, the rack's text panel in this terminal.
func tuiCommand(draw func(cmd *cobra.Command) error) *cobra.Command {
	var (
		look  string
		plain bool
	)
	cmd := &cobra.Command{
		Use:   "tui",
		Short: "the rack's text panel, in this terminal",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			l, ok := racktui.ParseLook(look)
			if !ok {
				return fmt.Errorf("--look %q: want page, dial or punit", look)
			}
			racktui.SetLook(l)
			racktui.SetPlain(plain)
			return draw(cmd)
		},
	}
	cmd.Flags().StringVar(&look, "look", "page", "how the panel is drawn: page (as the page draws it, at a fixed scale), dial, or punit")
	cmd.Flags().BoolVar(&plain, "plain", false, "cells only: lay none of the page's own parts over them (w switches it while the panel runs)")
	platformTUI(cmd)
	return cmd
}

// contextSetAll gives every command under root ctx, before root runs again
// in the same process. Cobra hands the context down only to a command that
// has none, and a package-level command such as serve keeps the one from its
// first run, already canceled, so the next run in a tab stopped at once.
func contextSetAll(ctx context.Context, root *cobra.Command) {
	root.SetContext(ctx)
	for _, c := range root.Commands() {
		contextSetAll(ctx, c)
	}
}
