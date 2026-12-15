//go:build !js

package server

import (
	"context"
	"fmt"
	"os"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/rackosc"
)

// rackOSC is --osc, where the rack's OSC server listens, and rackOSCOut
// --osc-out, where it sends the measures (pkg/rackosc, docs/osc.md).
var (
	rackOSC    string
	rackOSCOut string
)

// oscStart serves r over OSC while ctx lasts, when --osc or --osc-out asks.
func oscStart(ctx context.Context, r *rackhost.Rack) error {
	if rackOSC == "" && rackOSCOut == "" {
		return nil
	}
	addr := rackOSC
	if addr == "" {
		addr = "127.0.0.1:0" // only sending
	}
	s, err := rackosc.Listen(addr, r)
	if err != nil {
		return fmt.Errorf("--osc: %w", err)
	}
	if rackOSCOut != "" {
		if err := s.Follow(rackOSCOut); err != nil {
			return fmt.Errorf("--osc-out: %w", err)
		}
	}
	go func() {
		if err := s.Serve(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "chaosrack: --osc stopped: %v\n", err) //nolint:errcheck // stderr
		}
	}()
	return nil
}
