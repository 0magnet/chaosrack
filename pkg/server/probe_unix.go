//go:build unix && !js

package server

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"

	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// probeEnv names a Unix socket for `chaosrack uitool hands` to ask the rack in
// a window on, a question a line (rackcanvas.ProbeRequest). Not for a hand.
const probeEnv = "CHAOSRACK_PROBE"

// probeServe answers on the socket probeEnv names until ctx ends, or is nil.
func probeServe(ctx context.Context) <-chan rackcanvas.ProbeRequest {
	path := os.Getenv(probeEnv)
	if path == "" {
		return nil
	}
	l, err := (&net.ListenConfig{}).Listen(ctx, "unix", path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "chaosrack: %s: %v\n", probeEnv, err)
		return nil
	}
	context.AfterFunc(ctx, func() { _ = l.Close() }) //nolint:errcheck // the rack stops
	asked := make(chan rackcanvas.ProbeRequest)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			lines := bufio.NewScanner(conn)
			for lines.Scan() {
				answer := make(chan string, 1)
				select {
				case asked <- rackcanvas.ProbeRequest{Line: lines.Text(), Answer: answer}:
				case <-ctx.Done():
					return
				}
				if _, err := fmt.Fprintln(conn, <-answer); err != nil {
					break
				}
			}
			_ = conn.Close() //nolint:errcheck // the other end went
		}
	}()
	return asked
}
