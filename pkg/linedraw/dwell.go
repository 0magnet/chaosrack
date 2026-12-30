package linedraw

// A trail's dwell: a CRT's trace is bright where the beam lingers and dim where it sweeps
// fast. The page and a native rack work it out here.

// The least and most a trail's dwell is, 1 being at its mean speed.
const (
	dwellLeast = 0.25
	dwellMost  = 1.8
)

// StepDwells turns steps, how far each point is from the one before it, into each point's
// dwell, in place. The first point has none before it.
func StepDwells(steps []float32) {
	if len(steps) == 0 {
		return
	}
	steps[0] = 1
	if len(steps) == 1 {
		return
	}
	var total float32
	for _, d := range steps[1:] {
		total += d
	}
	mean := total / float32(len(steps)-1)
	if mean <= 0 {
		mean = 1e-6
	}
	for i, d := range steps[1:] {
		steps[i+1] = max(dwellLeast, min(mean/(d+mean*0.15), dwellMost)) //nolint:gosec // one of steps[1:]
	}
}
