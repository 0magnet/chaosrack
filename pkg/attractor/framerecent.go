package attractor

// FrameRecent keeps the intervals of the last frameRecentLen frames, for
// the measures a program following the rack reads (frame/ms_mean,
// frame/ms_max and frame/dropped). The zero value is ready.
type FrameRecent struct {
	ms   [frameRecentLen]float32
	n, i int
}

// frameRecentLen is two seconds of frames at 60 a second.
const frameRecentLen = 120

// Add records one frame interval in milliseconds. A zero or negative one is
// a clock that did not move, and is not a frame.
func (f *FrameRecent) Add(ms float64) {
	if ms <= 0 {
		return
	}
	f.ms[f.i] = float32(ms)
	f.i = (f.i + 1) % frameRecentLen
	f.n = min(f.n+1, frameRecentLen)
}

// Stats is the mean and the longest interval kept, and how many vsyncs the
// frames kept missed. The shortest interval kept is taken as the display's
// own, as the Timing module takes it (frameStats).
func (f *FrameRecent) Stats() (mean, longest float64, dropped int) {
	if f.n == 0 {
		return 0, 0, 0
	}
	vsync := f.ms[0]
	sum := 0.0
	for _, v := range f.ms[:f.n] {
		vsync = min(vsync, v)
		longest = max(longest, float64(v))
		sum += float64(v)
	}
	for _, v := range f.ms[:f.n] {
		if v > vsync*lateFactor {
			dropped += int(v/vsync+0.5) - 1
		}
	}
	return sum / float64(f.n), longest, dropped
}

// MeasuresAdd puts the frame measures into out: frame/ms_mean,
// frame/ms_max and frame/dropped over the frames kept, and frame/count, how
// many that is. Nothing while no frame has been kept.
func (f *FrameRecent) MeasuresAdd(out map[string]float64) {
	if f.n == 0 {
		return
	}
	mean, longest, dropped := f.Stats()
	out["frame/ms_mean"] = mean
	out["frame/ms_max"] = longest
	out["frame/dropped"] = float64(dropped)
	out["frame/count"] = float64(f.n)
}

// Vsync is the display's interval in milliseconds, the shortest kept, or
// 60 a second before a frame has been.
func (f *FrameRecent) Vsync() float64 {
	if f.n == 0 {
		return 1000.0 / 60
	}
	v := f.ms[0]
	for _, m := range f.ms[:f.n] {
		v = min(v, m)
	}
	return float64(v)
}
