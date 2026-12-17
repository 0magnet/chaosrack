package rackmcp

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

func TestLatencyReportReadsEachDisplaysLagOnThePulsesPeriod(t *testing.T) {
	const rate, per, start = 48000, 0.125, 10.0
	rec := racklink.LatencyFrames{ClickStart: start, ClickPeriod: per, OutputLatency: 0.02}
	for f := range 60 {
		at := start + 1 + float64(f)/60
		// The newest pulse at or before t, in samples before t.
		back := func(t float64) int {
			k := math.Floor((t - start) / per)
			return int(math.Round((t - (start + k*per)) * rate))
		}
		rec.Frames = append(rec.Frames, racklink.LatencyFrame{At: at, MS: 1000.0 / 60, Seen: map[string]racklink.LatencySeen{
			"takens": {Back: back(at), Rate: rate},
			// Its newest sample is 30 ms before the instant heard.
			"scope1": {Back: back(at - 0.030), Rate: rate},
		}})
	}
	rep := LatencyReportOf(rec)
	if len(rep.Displays) != 2 || rep.Displays[0].Name != "scope1" || rep.Displays[1].Name != "takens" {
		t.Fatalf("displays %+v", rep.Displays)
	}
	if lag := rep.Displays[0].LagMS; math.Abs(lag-30) > 0.1 {
		t.Errorf("scope1 lag %g ms, want 30", lag)
	}
	if lag := rep.Displays[1].LagMS; math.Abs(lag) > 0.1 {
		t.Errorf("takens lag %g ms, want 0", lag)
	}
	if math.Abs(rep.SpreadMS-30) > 0.1 || rep.Frames != 60 || math.Abs(rep.FrameMS-1000.0/60) > 0.01 || rep.OutputLatency != 20 {
		t.Errorf("report %+v", rep)
	}
}
