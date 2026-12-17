package rackmcp

import (
	"context"
	"errors"
	"math"
	"sort"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

// LatencyProber is a rack whose displays can be timed against its sound:
// PageRack is one.
type LatencyProber interface {
	LatencyProbe(ctx context.Context, seconds float64) (racklink.LatencyFrames, error)
}

// latencyTools adds latency_probe.
func latencyTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "latency_probe", Description: "Time the page's displays against its sound: Gen 1 plays the polarity pulse (8 a second) on both speakers and RACK L and R for seconds (2 unless given, up to 10), " +
		"and every display drawing the rack's audio (scope1 to scope4, takens, stereo, polar, xy) says where the newest pulse is in what it drew each frame. " +
		"Answers, for each display, how many ms its picture trails the sound heard as the frame shows (median, 10th and 90th percentile), how far apart the displays are, " +
		"the frame times, and the audio context's output latency. A display not on screen draws nothing and is left out. Gen 1's wave and OUT are put back after unless keep is set."}, p.latencyProbe)
}

// LatencyArgs is latency_probe's input.
type LatencyArgs struct {
	Seconds float64 `json:"seconds,omitempty" jsonschema:"how long to watch, 2 unless given, up to 10"`
	Keep    bool    `json:"keep,omitempty" jsonschema:"leave Gen 1 on the pulse afterwards"`
}

// LatencyReport is latency_probe's answer. Times are in milliseconds; a
// positive lag is a picture showing sound from before what is heard.
type LatencyReport struct {
	Frames        int     `json:"frames"`
	FrameMS       float64 `json:"frame_ms"`
	FrameMSMax    float64 `json:"frame_ms_max"`
	ClickPeriodMS float64 `json:"click_period_ms"`
	OutputLatency float64 `json:"output_latency_ms"`
	BaseLatency   float64 `json:"base_latency_ms"`
	// Displays is each display that drew a pulse, in name order.
	Displays []DisplayLag `json:"displays"`
	// SpreadMS is, over the frames in which two displays or more drew a
	// pulse, how far apart the furthest two were: the median and the worst.
	SpreadMS    float64 `json:"spread_ms"`
	SpreadMSMax float64 `json:"spread_ms_max"`
	Note        string  `json:"note"`
}

// DisplayLag is how far one display's picture trails the sound.
type DisplayLag struct {
	Name   string  `json:"name"`
	Frames int     `json:"frames"`
	LagMS  float64 `json:"lag_ms"`
	LowMS  float64 `json:"lag_ms_p10"`
	HighMS float64 `json:"lag_ms_p90"`
}

// The controls the probe sets: Gen 1's wave on the pulse, and its OUT at C,
// both speakers and RACK L and R.
const (
	probeWaveID    = "gen-x-wave"
	probeWavePulse = "8"
	probeOutID     = "gen-x-out"
	probeOutBoth   = "2"
	probeSettle    = 600 * time.Millisecond
	probeSecDef    = 2.0
	probeSecMax    = 10.0
)

func (p player) latencyProbe(ctx context.Context, _ *mcp.CallToolRequest, in LatencyArgs) (*mcp.CallToolResult, LatencyReport, error) {
	lp, ok := p.r.(LatencyProber)
	if !ok {
		return nil, LatencyReport{}, errors.New("latency_probe times a page's displays against its audio clock; a native rack draws every display from one window of the samples it makes")
	}
	sec := in.Seconds
	if sec <= 0 {
		sec = probeSecDef
	}
	sec = min(sec, probeSecMax)
	if !in.Keep {
		for _, id := range []string{probeWaveID, probeOutID} {
			c, err := p.control(id)
			if err != nil {
				return nil, LatencyReport{}, err
			}
			defer p.r.Set(id, c.Value) //nolint:errcheck // put back as it was; an error is the page gone
		}
	}
	for _, s := range [][2]string{{probeWaveID, probeWavePulse}, {probeOutID, probeOutBoth}} {
		if err := p.r.Set(s[0], s[1]); err != nil {
			return nil, LatencyReport{}, err
		}
	}
	select {
	case <-ctx.Done():
		return nil, LatencyReport{}, ctx.Err()
	case <-time.After(probeSettle):
	}
	rec, err := lp.LatencyProbe(ctx, sec)
	if err != nil {
		return nil, LatencyReport{}, err
	}
	return nil, LatencyReportOf(rec), nil
}

// LatencyReportOf is what a probe's record says: each display's lag, the
// spread between them in a frame, and the frame times.
func LatencyReportOf(rec racklink.LatencyFrames) LatencyReport {
	per := rec.ClickPeriod
	rep := LatencyReport{
		Frames: len(rec.Frames), ClickPeriodMS: per * 1000,
		OutputLatency: rec.OutputLatency * 1000, BaseLatency: rec.BaseLatency * 1000,
		Note: "lags are on the pulse's period, so read modulo it: a display on another clock reads anywhere in ±half of it, frame to frame",
	}
	lags := map[string][]float64{}
	var spreads, frameMS []float64
	for _, f := range rec.Frames {
		if f.MS > 0 {
			frameMS = append(frameMS, f.MS)
		}
		lo, hi, n := math.Inf(1), math.Inf(-1), 0
		for name, s := range f.Seen {
			if s.Rate <= 0 || per <= 0 {
				continue
			}
			e := f.At - float64(s.Back)/float64(s.Rate) - rec.ClickStart
			e -= per * math.Round(e/per)
			lags[name] = append(lags[name], e*1000)
			lo, hi, n = min(lo, e), max(hi, e), n+1
		}
		if n > 1 {
			spreads = append(spreads, (hi-lo)*1000)
		}
	}
	for _, v := range frameMS {
		rep.FrameMS += v / float64(len(frameMS))
		rep.FrameMSMax = max(rep.FrameMSMax, v)
	}
	for _, name := range sortedKeys(lags) {
		v := lags[name]
		sort.Float64s(v)
		rep.Displays = append(rep.Displays, DisplayLag{Name: name, Frames: len(v), LagMS: quantile(v, 0.5), LowMS: quantile(v, 0.1), HighMS: quantile(v, 0.9)})
	}
	sort.Float64s(spreads)
	if len(spreads) > 0 {
		rep.SpreadMS, rep.SpreadMSMax = quantile(spreads, 0.5), spreads[len(spreads)-1]
	}
	if rep.Displays == nil {
		rep.Displays = []DisplayLag{}
	}
	return rep
}

// quantile is the q quantile of sorted v, which is not empty.
func quantile(v []float64, q float64) float64 {
	return v[min(int(q*float64(len(v))), len(v)-1)]
}
