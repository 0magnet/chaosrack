package subcmds

import (
	"regexp"
	"testing"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// Every model that a help text's command names is one there is.
func TestHelpModelsExist(t *testing.T) {
	named := regexp.MustCompile(`(?:--model[ =]|mode-select=)([a-z0-9][a-z0-9-]*)`)
	n := 0
	var look func(c *cobra.Command)
	look = func(c *cobra.Command) {
		for _, m := range named.FindAllStringSubmatch(c.Long+"\n"+c.Example, -1) {
			n++
			if attractor.ModelOf(m[1]).Key == "" {
				t.Errorf("%s: the help names a model %q, and there is none", c.CommandPath(), m[1])
			}
		}
		for _, sub := range c.Commands() {
			look(sub)
		}
	}
	for _, c := range Commands(Dialer{}) {
		look(c)
	}
	if n < 20 {
		t.Errorf("only %d models named in the help texts", n)
	}
}
