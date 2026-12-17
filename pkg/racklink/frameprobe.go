package racklink

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/0magnet/chaosrack/pkg/frametrace"
)

// The calls pkg/rackmcp's smoothness_probe records a page's frames with: a
// start, and a stop that answers the timeline.
const (
	OpFrameProbeStart = "frameprobestart"
	OpFrameProbeStop  = "frameprobestop"
)

// PageFrameProber is a page that can record its frames and what happened
// between them. A page built before it answers "no operation".
type PageFrameProber interface {
	FrameProbeStart() error
	FrameProbeStop() (frametrace.Timeline, error)
}

// frameProbeWait is how long the stop waits for a page sending a minute of
// frames.
const frameProbeWait = 30 * time.Second

// answerFrameProber answers the recording calls, and reports false for any
// other op.
func answerFrameProber(rack PageRack, r Request) (json.RawMessage, bool, error) {
	if r.Op != OpFrameProbeStart && r.Op != OpFrameProbeStop {
		return nil, false, nil
	}
	p, ok := rack.(PageFrameProber)
	if !ok {
		return nil, true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	if r.Op == OpFrameProbeStart {
		return json.RawMessage("true"), true, p.FrameProbeStart()
	}
	tl, err := p.FrameProbeStop()
	if err != nil {
		return nil, true, err
	}
	b, err := json.Marshal(tl)
	return b, true, err
}

// FrameProbeStart starts the page recording its frames.
func (cl *Client) FrameProbeStart() error {
	return cl.playWaiting(OpFrameProbeStart, nil, nil, 0)
}

// FrameProbeStop ends the page's recording and answers it.
func (cl *Client) FrameProbeStop() (frametrace.Timeline, error) {
	var tl frametrace.Timeline
	err := cl.playWaiting(OpFrameProbeStop, nil, &tl, frameProbeWait)
	return tl, err
}
