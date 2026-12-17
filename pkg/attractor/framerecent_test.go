package attractor

import "testing"

func TestFrameRecentCountsTheVsyncsALongFrameMissed(t *testing.T) {
	var f FrameRecent
	for range 10 {
		f.Add(16.7)
	}
	f.Add(50) // missed two
	f.Add(0)  // not a frame
	f.Add(-3) // not a frame
	f.Add(20) // jitter, not a miss
	mean, longest, dropped := f.Stats()
	if dropped != 2 {
		t.Errorf("dropped %d, want 2", dropped)
	}
	if longest != 50 {
		t.Errorf("longest %g, want 50", longest)
	}
	if want := (10*16.7 + 50 + 20) / 12; mean < want-0.01 || mean > want+0.01 {
		t.Errorf("mean %g, want %g", mean, want)
	}
	out := map[string]float64{}
	f.MeasuresAdd(out)
	if out["frame/count"] != 12 || out["frame/dropped"] != 2 {
		t.Errorf("measures %v", out)
	}
}

func TestFrameRecentKeepsOnlyTheLastFrames(t *testing.T) {
	var f FrameRecent
	f.Add(500)
	for range frameRecentLen {
		f.Add(16)
	}
	if _, longest, dropped := f.Stats(); longest != 16 || dropped != 0 {
		t.Errorf("longest %g dropped %d, want the old long frame gone", longest, dropped)
	}
	var empty FrameRecent
	out := map[string]float64{}
	empty.MeasuresAdd(out)
	if len(out) != 0 {
		t.Errorf("no frames gave %v", out)
	}
}
