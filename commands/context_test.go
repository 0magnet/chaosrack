package commands

import (
	"context"
	"testing"

	"github.com/spf13/cobra"
)

// A second run in the same process gives every command its own context, not
// the canceled one a package-level command kept from the first.
func TestEveryCommandTakesTheRunsContext(t *testing.T) {
	first, cancel := context.WithCancel(context.Background())
	contextSetAll(first, New())
	cancel()

	type key struct{}
	second := context.WithValue(context.Background(), key{}, "second")
	root := New()
	contextSetAll(second, root)
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Context() != second {
			t.Errorf("%s has another run's context", c.CommandPath())
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
}
