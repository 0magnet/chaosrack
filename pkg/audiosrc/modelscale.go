package audiosrc

import "math"

// ModelScale centers Model Out's three signals and scales each to its own
// swing, since a model's coordinates are arbitrary in offset and size (the
// Lorenz z lives around 25). It follows them sample by sample, so after the
// first stretch how they are split into buffers changes nothing: a gain
// set once a buffer stepped at every buffer's start, and the step was heard
// as a click.
type ModelScale struct {
	center, swing [3]float64
	primed        [3]bool
}

// The time constants of the center and of the swing, in seconds. The swing
// grows with the signal at once, so a larger orbit is not clipped, and it
// shrinks over seconds, so a quiet stretch is not pumped up.
const (
	modelScaleCenterSeconds  = 1
	modelScaleReleaseSeconds = 4
)

// Reset forgets the signals' center and swing, as for a new model.
func (m *ModelScale) Reset() { *m = ModelScale{} }

// Scale centers and scales out[c][:n] in place to level (0 to 1) of full
// scale, at rate samples a second.
func (m *ModelScale) Scale(out *[3][]float32, n int, level, rate float64) {
	kc := 1 - math.Exp(-1/(modelScaleCenterSeconds*rate))
	kr := math.Exp(-1 / (modelScaleReleaseSeconds * rate))
	for c := range out {
		s := out[c][:n]
		if !m.primed[c] {
			// The first stretch sets where to start, so the opening samples are
			// not scaled by nothing.
			lo, hi := math.Inf(1), math.Inf(-1)
			for _, v := range s {
				lo, hi = math.Min(lo, float64(v)), math.Max(hi, float64(v))
			}
			if !(hi > lo) {
				clear(s)
				continue
			}
			m.center[c], m.swing[c], m.primed[c] = (hi+lo)/2, (hi-lo)/2, true
		}
		center, swing := m.center[c], m.swing[c]
		for i, v := range s {
			x := float64(v)
			center += (x - center) * kc
			if d := math.Abs(x - center); d > swing {
				swing = d
			} else {
				swing *= kr
			}
			s[i] = float32(math.Max(-1, math.Min(1, (x-center)*level/math.Max(swing, 1e-6))))
		}
		m.center[c], m.swing[c] = center, swing
	}
}
