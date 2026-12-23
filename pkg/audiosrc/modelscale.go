package audiosrc

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// ModelScale centers Model Out's three signals and scales each to its own
// swing, since a model's coordinates are arbitrary in offset and size (the
// Lorenz z lives around 25). It follows them sample by sample, so after the
// first stretch how they are split into buffers changes nothing: a gain
// set once a buffer stepped at every buffer's start, and the step was heard
// as a click.
type ModelScale struct {
	center, swing [3]float64
	primed        [3]bool
	// The stretch since the last check: its lowest and highest sample, and
	// how many samples it holds (modelScaleCheckSeconds).
	lo, hi [3]float64
	seen   [3]int
	// level is the level asked for, as it is followed: a jump would click.
	level [3]keysynth.LevelGlide
}

// The time constants of the center and of the swing, in seconds. The swing
// grows with the signal at once, so a larger orbit is not clipped, and it
// shrinks over seconds, so a quiet stretch is not pumped up.
const (
	modelScaleCenterSeconds  = 1
	modelScaleReleaseSeconds = 1.5
	// modelScaleHuge is past any model's own coordinates: a sample beyond it, or
	// not a number, is an orbit escaping, heard as silence and not followed.
	modelScaleHuge = 1e4
	// Every modelScaleCheckSeconds the stretch just heard is compared with the
	// scale: a signal modelScaleFar times (30 dB) smaller than the swing, or
	// that far off its center, starts the scale again from that stretch, as an orbit
	// that escaped and came back would otherwise stay quiet for seconds.
	modelScaleCheckSeconds = 0.25
	modelScaleFar          = 32
)

// Reset forgets the signals' center and swing, as for a new model.
func (m *ModelScale) Reset() { *m = ModelScale{} }

// Scale centers and scales out[c][:n] in place to level (0 to 1) of full
// scale, at rate samples a second.
func (m *ModelScale) Scale(out *[3][]float32, n int, level, rate float64) {
	kc := 1 - math.Exp(-1/(modelScaleCenterSeconds*rate))
	kr := math.Exp(-1 / (modelScaleReleaseSeconds * rate))
	kl := keysynth.LevelGlideShare(rate, keysynth.LevelGlideSeconds)
	for c := range out {
		s := out[c][:n]
		if !m.primed[c] {
			// The first stretch sets where to start, so the opening samples are
			// not scaled by nothing.
			lo, hi := math.Inf(1), math.Inf(-1)
			for _, v := range s {
				if !modelScaleSane(v) {
					continue
				}
				lo, hi = math.Min(lo, float64(v)), math.Max(hi, float64(v))
			}
			if !(hi > lo) {
				clear(s)
				continue
			}
			m.center[c], m.swing[c], m.primed[c] = (hi+lo)/2, (hi-lo)/2, true
		}
		center, swing := m.center[c], m.swing[c]
		check := int(modelScaleCheckSeconds * rate)
		for i, v := range s {
			if !modelScaleSane(v) {
				s[i] = 0
				continue
			}
			x := float64(v)
			if m.seen[c] == 0 {
				m.lo[c], m.hi[c] = x, x
			}
			m.lo[c], m.hi[c] = math.Min(m.lo[c], x), math.Max(m.hi[c], x)
			m.seen[c]++
			if m.seen[c] >= check {
				m.seen[c] = 0
				if half := (m.hi[c] - m.lo[c]) / 2; half > 0 && (half*modelScaleFar < swing || math.Abs(center-(m.hi[c]+m.lo[c])/2) > modelScaleFar*half) {
					center, swing = (m.hi[c]+m.lo[c])/2, half
				}
			}
			center += (x - center) * kc
			if d := math.Abs(x - center); d > swing {
				swing = d
			} else {
				swing *= kr
			}
			s[i] = float32(math.Max(-1, math.Min(1, (x-center)*m.level[c].Next(level, kl)/math.Max(swing, 1e-6))))
		}
		m.center[c], m.swing[c] = center, swing
	}
}

// modelScaleSane reports whether v is a model's coordinate and not an
// escaping orbit's.
func modelScaleSane(v float32) bool {
	return math.Abs(float64(v)) < modelScaleHuge // false for NaN too
}
