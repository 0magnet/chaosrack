package rackmcp

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/frametrace"
)

// FrameProber is a rack that can record its frames and what happened
// between them. *rackhost.Rack and PageRack are.
type FrameProber interface {
	FrameProbeStart() error
	FrameProbeStop() (frametrace.Timeline, error)
}

// smoothnessTools adds smoothness_probe.
func smoothnessTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "smoothness_probe", Description: "Record every frame the rack draws for seconds (10 unless given, up to 60), with what happened between frames: " +
		"a model switched (model), a scene's layer changed its model or shader (layer), a control set to a new value (control) and a shader loaded or compiled (shader), each with how long its own work took. " +
		"Answers how smooth it was: the frame times (mean, median, 95th percentile, longest) and how many frames took over 2 and over 4 of the display's intervals; " +
		"the same counted in the " + fmt.Sprint(frametrace.AfterMS) + " ms after each kind of event, after each event but a control set, and after each control; " +
		"the quiet frames away from any of them; and the longest frames, each with the event before it. " +
		"Time the page was hidden or in the background is left out of every count, and said. detail: full adds every frame and event."}, p.smoothnessProbe)
}

// SmoothnessArgs is smoothness_probe's input.
type SmoothnessArgs struct {
	Seconds float64 `json:"seconds,omitempty" jsonschema:"how long to record, 10 unless given, up to 60"`
	Detail  string  `json:"detail,omitempty" jsonschema:"summary (the default) or full: every frame and event as well"`
}

// SmoothnessReport is smoothness_probe's answer: the report, and with full
// detail the timeline it was read from.
type SmoothnessReport struct {
	frametrace.Report
	Timeline *frametrace.Timeline `json:"timeline,omitempty"`
}

// How long smoothness_probe may record.
const (
	smoothSecDef = 10.0
	smoothSecMax = 60.0
)

func (p player) smoothnessProbe(ctx context.Context, _ *mcp.CallToolRequest, in SmoothnessArgs) (*mcp.CallToolResult, any, error) {
	fp, ok := p.r.(FrameProber)
	if !ok {
		return nil, nil, errors.New("this rack cannot record its frames")
	}
	detail, err := detailOf(in.Detail)
	if err != nil {
		return nil, nil, err
	}
	sec := in.Seconds
	if sec == 0 {
		sec = smoothSecDef
	}
	if sec < 0 || sec > smoothSecMax {
		return nil, nil, fmt.Errorf("seconds %g is not more than 0 and at most %g", sec, smoothSecMax)
	}
	if err := fp.FrameProbeStart(); err != nil {
		return nil, nil, err
	}
	select {
	case <-ctx.Done():
		_, _ = fp.FrameProbeStop() //nolint:errcheck // the context's error is the one said
		return nil, nil, ctx.Err()
	case <-time.After(time.Duration(sec * float64(time.Second))):
	}
	tl, err := fp.FrameProbeStop()
	if err != nil {
		return nil, nil, err
	}
	rep := SmoothnessReport{Report: tl.Report()}
	if detail == detailFull {
		rep.Timeline = &tl
	}
	res, err := reportResult(rep)
	return res, nil, err
}
