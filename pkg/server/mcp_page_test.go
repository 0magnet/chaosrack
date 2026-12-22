//go:build !js

package server

import (
	"context"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

// A server that is restarted is found again by the link mcp --page plays
// its page over, and calls say in between that the rack is not connected.
func TestTheRackLinkFindsARestartedServer(t *testing.T) {
	on, bind, port, wtPort := rackLinkOn, bindAddr, webPort, audioWTPort
	t.Cleanup(func() { rackLinkOn, bindAddr, webPort, audioWTPort = on, bind, port, wtPort })
	rackLinkOn, audioWTPort = true, 0
	addr := "127.0.0.1:0"
	start := func() (stop func()) {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		addr = ln.Addr().String()
		bindAddr = addr
		r := gin.New()
		mountRackLink(r, nil)
		srv := &http.Server{Handler: r, ReadHeaderTimeout: time.Minute}
		go func() { _ = srv.Serve(ln) }() //nolint:errcheck // until Close
		return func() {
			_ = srv.Close() //nolint:errcheck // stopping
			serveStopped()
		}
	}
	stop := start()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cl, err := racklink.DialKeeping(ctx, addr, racklink.ViaWT)
	if err != nil {
		t.Fatal(err)
	}
	defer cl.Close() //nolint:errcheck // test cleanup
	// No page is open, so what the server's end answers is ErrNoPage.
	wait := func(when, want string) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			_, err := cl.Controls()
			if err != nil && strings.Contains(err.Error(), want) {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s: a call still answers %v", when, err)
			}
		}
	}
	wait("before the restart", racklink.ErrNoPage.Error())
	stop()
	wait("with the server gone", "not connected")
	stop = start()
	defer stop()
	wait("after the restart", racklink.ErrNoPage.Error())
}
