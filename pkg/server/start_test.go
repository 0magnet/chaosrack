//go:build !js

package server

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// pactlFake puts a pactl on PATH that only writes down what it was asked,
// and gives what it wrote.
func pactlFake(t *testing.T) (asked func() string) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "asked")
	script := "#!/bin/sh\necho \"$@\" >> '" + log + "'\ncase \"$1\" in get-default-sink) echo speakers;; load-module) echo 42;; esac\n"
	if err := os.WriteFile(filepath.Join(dir, "pactl"), []byte(script), 0o700); err != nil { //nolint:gosec // it has to run
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() string {
		b, _ := os.ReadFile(log) //nolint:errcheck,gosec // nothing asked is no file
		return string(b)
	}
}

// A serve that fails after --wobbulate's routing is on puts the default
// sink back, or every app on the machine plays into the null sink.
func TestAFailedStartPutsTheSinkBack(t *testing.T) {
	wasmStandIns(t)
	asked := pactlFake(t)
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close() //nolint:errcheck // test cleanup
	on, wobb, wt, mcpAddr, link := audioOn, wobbulateOn, audioWT, rackMCP, rackLinkOn
	bind, port := bindAddr, webPort
	t.Cleanup(func() {
		audioOn, wobbulateOn, audioWT, rackMCP, rackLinkOn = on, wobb, wt, mcpAddr, link
		bindAddr, webPort = bind, port
	})
	audioOn, wobbulateOn, audioWT, rackMCP, rackLinkOn = true, true, false, busy.Addr().String(), true
	bindAddr, webPort = "127.0.0.1", 0

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := Serve()
	cmd.SetContext(ctx)
	if err := cmd.RunE(cmd, nil); err == nil {
		t.Fatal("serve started with --mcp's port taken")
	}
	s := asked()
	if !strings.Contains(s, "set-default-sink "+wobbulateSink) {
		t.Fatalf("the routing was never on: %q", s)
	}
	if !strings.HasSuffix(s, "set-default-sink speakers\nunload-module 42\n") {
		t.Errorf("the routing was left on; pactl was asked %q", s)
	}
}
