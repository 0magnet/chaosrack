package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// CyclePlay fills out with c, a figure's own waveform, going on from phase,
// which it returns: speed is SPD's, 1 at 0, and level LVL's, to 1.
func CyclePlay(out *[3][]float32, c beampath.Cycle, phase, speed, level, rate float64) float64 {
	step := c.Hz * speed / rate
	for i := range out[0] {
		at := c.At(phase)
		for k := range out {
			out[k][i] = float32(level * at[k])
		}
		phase += step
		phase -= math.Floor(phase)
	}
	return phase
}
