package rackmcp

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// A rack that is restarted is found again by the mcp --attach that played
// it, and calls say in between that it is not connected.
func TestAttachFindsARestartedRack(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	start := func(addr string) (at string, stop func()) {
		ctx, cancel := context.WithCancel(t.Context())
		ready, done := make(chan net.Addr, 1), make(chan error, 1)
		go func() { done <- HTTPServe(ctx, addr, ServerNew(r), func(a net.Addr) { ready <- a }) }()
		select {
		case a := <-ready:
			return a.String(), func() { cancel(); <-done } //nolint:errcheck // it was stopped
		case err := <-done:
			cancel()
			t.Fatal(err)
			return "", nil
		}
	}
	at, stop := start("127.0.0.1:0")
	st, ct := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _ = Proxy(ctx, AttachURL(at), st) }() //nolint:errcheck // ends with ctx
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close() //nolint:errcheck // test cleanup
	get := func() (*mcp.CallToolResult, error) {
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		return cs.CallTool(cctx, &mcp.CallToolParams{Name: "control_get", Arguments: map[string]any{"id": "camera-zoom"}})
	}
	if res, err := get(); err != nil || res.IsError {
		t.Fatalf("before the restart: %+v, %v", res, err)
	}
	stop()
	res, err := get()
	if err != nil || !res.IsError {
		t.Fatalf("with the rack gone: %+v, %v", res, err)
	}
	if text, ok := res.Content[0].(*mcp.TextContent); !ok || !strings.Contains(text.Text, "not connected") {
		t.Errorf("with the rack gone a tool said %+v", res.Content[0])
	}
	_, stop = start(at)
	defer stop()
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(200 * time.Millisecond) {
		if res, err = get(); err == nil && !res.IsError {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("20 s after the restart: %+v, %v", res, err)
		}
	}
}
