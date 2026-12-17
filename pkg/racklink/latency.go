package racklink

import (
	"encoding/json"
	"fmt"
)

// The calls that measure how far the page's displays trail its sound
// (pkg/rackmcp's latency_probe): start keeps a record for some seconds of
// frames, and read answers it once it is done.
const (
	OpLatencyStart = "latencystart"
	OpLatencyRead  = "latencyread"
)

// LatencyFrames is what a page saw over a latency probe. Gen 1 plays the
// polarity pulse; its peaks reach the speakers at ClickStart plus whole
// ClickPeriods on the audio clock.
type LatencyFrames struct {
	// Done is false while the probe still runs.
	Done        bool    `json:"done"`
	ClickStart  float64 `json:"click_start"`
	ClickPeriod float64 `json:"click_period"`
	// OutputLatency and BaseLatency are the audio context's, in seconds.
	OutputLatency float64        `json:"output_latency"`
	BaseLatency   float64        `json:"base_latency"`
	Frames        []LatencyFrame `json:"frames"`
}

// LatencyFrame is one frame: the audio clock time of the sound heard as the
// frame shows, and for each display that drew audio in it, its newest
// pulse.
type LatencyFrame struct {
	At float64 `json:"at"`
	// Now is the audio clock when the frame began, and MS the frame's
	// interval in milliseconds.
	Now  float64                `json:"now"`
	MS   float64                `json:"ms"`
	Seen map[string]LatencySeen `json:"seen,omitempty"`
}

// LatencySeen is where a display's newest pulse peaked in what it drew: Back
// samples before the newest sample it drew, at Rate samples a second.
type LatencySeen struct {
	Back int `json:"back"`
	Rate int `json:"rate"`
}

// PageLatencyProber is what a page offers to be probed. A page built before
// it was added answers "no operation".
type PageLatencyProber interface {
	LatencyStart(seconds float64) error
	LatencyRead() (LatencyFrames, error)
}

type latencyArgs struct {
	Seconds float64 `json:"seconds"`
}

// answerLatencyProber answers the probe's calls, and reports false for any
// other op.
func answerLatencyProber(rack PageRack, r Request) (json.RawMessage, bool, error) {
	switch r.Op {
	case OpLatencyStart, OpLatencyRead:
	default:
		return nil, false, nil
	}
	p, ok := rack.(PageLatencyProber)
	if !ok {
		return nil, true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	if r.Op == OpLatencyStart {
		var a latencyArgs
		if err := json.Unmarshal(r.Args, &a); err != nil {
			return nil, true, err
		}
		return nil, true, p.LatencyStart(a.Seconds)
	}
	f, err := p.LatencyRead()
	if err != nil {
		return nil, true, err
	}
	b, err := json.Marshal(f)
	return b, true, err
}

// LatencyStart starts a probe of seconds on the page.
func (cl *Client) LatencyStart(seconds float64) error {
	return cl.play(OpLatencyStart, latencyArgs{Seconds: seconds}, nil)
}

// LatencyRead is the probe's record, Done once it is over.
func (cl *Client) LatencyRead() (LatencyFrames, error) {
	var f LatencyFrames
	err := cl.playWaiting(OpLatencyRead, nil, &f, observeWait)
	return f, err
}
