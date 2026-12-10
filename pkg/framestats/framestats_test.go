package framestats

import (
	"strings"
	"testing"
	"time"
)

func TestReportSkipsTheWarmupAndCountsLateFrames(t *testing.T) {
	var r Recorder
	start := time.Unix(0, 0)
	now := start
	for now.Sub(start) < Warmup {
		r.Frame(now)
		now = now.Add(50 * time.Millisecond)
	}
	for i := range 100 {
		step := 16 * time.Millisecond
		if i%25 == 24 {
			step = 40 * time.Millisecond
		}
		now = now.Add(step)
		r.Frame(now)
	}
	rep := r.Report("test")
	if rep.Frames != 99 {
		t.Fatalf("%d frames, want the 99 intervals after the warmup", rep.Frames)
	}
	if rep.MedianMs != 16 || rep.MaxMs != 40 || rep.Late != 4 {
		t.Errorf("median %v max %v late %d, want 16, 40 and 4", rep.MedianMs, rep.MaxMs, rep.Late)
	}
	if !strings.Contains(rep.JSON(), `"frontend":"test"`) {
		t.Errorf("JSON %s", rep.JSON())
	}
	if !r.Done(start.Add(Warmup+time.Second), 1) || r.Done(start.Add(Warmup), 1) {
		t.Error("Done is wrong about a 1 s run")
	}
}
