//go:build unix && !js

package commands

import (
	"testing"

	"github.com/spf13/pflag"

	"github.com/0magnet/chaosrack/pkg/server"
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

// Every folder of --music goes to the new window's tab.
func TestStartLineHasEachMusicFolder(t *testing.T) {
	fs := pflag.NewFlagSet("start", pflag.ContinueOnError)
	server.TabRackFlags(fs)
	if err := fs.Parse([]string{"--music", "/a, b", "--music", "/c"}); err != nil {
		t.Fatal(err)
	}
	defer server.TabRackFlags(pflag.NewFlagSet("start", pflag.ContinueOnError)) // with none again
	want := "chaosrack gio start --music='/a, b' --music='/c'"
	if got := startLine("gio", fs); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
