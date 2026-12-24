package attractor

import (
	"math"
	"sync/atomic"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/meters"
)

const (
	// cycleLoudest is the most a waveform is let have at full level, in LUFS:
	// what Lu has, the loudest flow. A waveform reaches full scale every round,
	// which a flow seldom does.
	cycleLoudest = -8.8
	// cycleSpeed is SPD's default, which a waveform is measured at.
	cycleSpeed = 0.25
	// cycleRate is the samples a second it is measured at, cycleHeard and
	// cycleHeardMost for how many: a round, within what the meter needs and a
	// second.
	cycleRate      = 16000
	cycleHeard     = cycleRate * 2 / 5
	cycleHeardMost = cycleRate
)

// cycleMeasured is the waveform measured last: its first place, which is that of
// no other while it is kept here, and the level.
type cycleMeasured struct {
	first  *beampath.Point
	places int
	level  float64
}

var cycleLast atomic.Pointer[cycleMeasured]

// cycleLevel is how much of full scale c is played at: 1, or less for one that
// is louder than cycleLoudest.
func cycleLevel(c beampath.Cycle) float64 {
	if len(c.Places) == 0 || !(c.Hz > 0) {
		return 1
	}
	if m := cycleLast.Load(); m != nil && m.first == &c.Places[0] && m.places == len(c.Places) {
		return m.level
	}
	level := math.Min(math.Pow(10, (cycleLoudest-cycleLoudness(c))/20), 1)
	cycleLast.Store(&cycleMeasured{first: &c.Places[0], places: len(c.Places), level: level})
	return level
}

// cycleLoudness is the loudness in LUFS of c's X and Y at full scale, low for
// silence.
func cycleLoudness(c beampath.Cycle) float64 {
	round := cycleRate / (c.Hz * cycleSpeed)
	var out [3][]float32
	for k := range out {
		out[k] = make([]float32, int(min(max(round, cycleHeard), cycleHeardMost)))
	}
	cycleRun(&out, c, 0, cycleSpeed, 1, cycleRate)
	m := meters.NewLoudnessMeter(cycleRate)
	m.Add(out[0], out[1])
	if r := m.Result(); r.OK {
		return r.Integrated
	}
	return -100
}

// CyclePlay fills out with c, a figure's own waveform, going on from phase,
// which it returns: speed is SPD's, 1 at 0, and level LVL's, to 1.
func CyclePlay(out *[3][]float32, c beampath.Cycle, phase, speed, level, rate float64) float64 {
	return cycleRun(out, c, phase, speed, level*cycleLevel(c), rate)
}

func cycleRun(out *[3][]float32, c beampath.Cycle, phase, speed, level, rate float64) float64 {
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
