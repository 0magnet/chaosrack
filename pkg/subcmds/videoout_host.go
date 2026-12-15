//go:build !js

package subcmds

import (
	"fmt"
	"time"

	"github.com/0magnet/chaosrack/pkg/videoout"
)

// renderVideoOut is --video-out: where the frames also go as live video
// (pkg/videoout).
var renderVideoOut string

// liveVideo is --video-out while a render draws.
type liveVideo struct {
	w     *videoout.Writer
	paced bool
	start time.Time
}

// liveVideoOpen opens --video-out for w by h frames, or gives nil without
// it. With nothing but --video-out, frames go at the video's pace, for a
// reader taking them live; from a live recording they keep its pace.
func liveVideoOpen(w, h int, recording bool) (*liveVideo, error) {
	if renderVideoOut == "" {
		return nil, nil
	}
	vw, err := videoout.Open(renderVideoOut, w, h, renderFPS)
	if err != nil {
		return nil, fmt.Errorf("--video-out: %w", err)
	}
	return &liveVideo{w: vw, paced: renderOut == "" && !recording, start: time.Now()}, nil
}

// frame writes frame i, rgb w by h, and waits for its time where paced.
func (lv *liveVideo) frame(i int, rgb []byte, w, h int) error {
	if lv == nil {
		return nil
	}
	if err := lv.w.Frame(rgb, w, h); err != nil {
		return fmt.Errorf("--video-out: %w", err)
	}
	if lv.paced {
		time.Sleep(time.Until(lv.start.Add(time.Duration(i+1) * time.Second / time.Duration(renderFPS))))
	}
	return nil
}

func (lv *liveVideo) close() {
	if lv != nil {
		lv.w.Close() //nolint:errcheck,gosec // a failed write said so as it failed
	}
}
