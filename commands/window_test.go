//go:build unix && !js

package commands

import (
	"testing"

	"github.com/spf13/pflag"
)

func TestStartLineRepeatsARepeatedFlag(t *testing.T) {
	fs := pflag.NewFlagSet("start", pflag.ContinueOnError)
	fs.StringArray("set", nil, "")
	fs.String("font", "", "")
	if err := fs.Parse([]string{"--set", "a=1", "--set", "b=2", "--font", "Mono 9"}); err != nil {
		t.Fatal(err)
	}
	want := "chaosrack gio start --set='a=1' --set='b=2'"
	if got := startLine("gio", fs); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
