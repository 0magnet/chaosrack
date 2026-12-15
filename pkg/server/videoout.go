//go:build !js

package server

import (
	"fmt"
	"os"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/videoout"
)

// rackVideoOut is --video-out, and rackVideoSize and rackVideoFPS its
// frames: the rack's scene as live video (pkg/videoout).
var (
	rackVideoOut  string
	rackVideoSize string
	rackVideoFPS  int
)

// videoOutStart writes r's scene to --video-out while the program runs.
func videoOutStart(r *rackhost.Rack) error {
	if rackVideoOut == "" {
		return nil
	}
	var w, h int
	if _, err := fmt.Sscanf(rackVideoSize, "%dx%d", &w, &h); err != nil {
		return fmt.Errorf("--video-size %q is not WIDTHxHEIGHT", rackVideoSize)
	}
	v, err := videoout.Open(rackVideoOut, w, h, rackVideoFPS)
	if err != nil {
		return fmt.Errorf("--video-out: %w", err)
	}
	w, h = v.Size()
	r.VideoOutStart(w, h, rackVideoFPS, func(rgb []byte, fw, fh int) error {
		if err := v.Frame(rgb, fw, fh); err != nil {
			fmt.Fprintf(os.Stderr, "chaosrack: --video-out stopped: %v\n", err) //nolint:errcheck // stderr
			v.Close()                                                           //nolint:errcheck,gosec // the write's error is the one said
			return err
		}
		return nil
	}, nil)
	return nil
}
