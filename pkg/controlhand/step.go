package controlhand

import (
	"math"
	"strconv"
)

// A quantity's step knob, the small knob under its knob: a notch of the
// wheel, or StepDragPx of a drag, makes the step ten times coarser (up) or
// finer, between StepRange's ends, and the knob points along that range on
// a log scale.

// StepDragPx is how far a drag on a step knob goes for a decade, in CSS
// pixels.
const StepDragPx = 12

// StepRange is how far the step of a quantity over lo..hi can go: from the
// whole range in one step down to a ten-millionth of it.
func StepRange(lo, hi float64) (least, most float64) {
	span := hi - lo
	if !(span > 0) {
		return 1e-7, 1
	}
	return span * 1e-7, span
}

// StepHeld is step v held to StepRange and written to three figures, as the
// step's field takes it.
func StepHeld(v, lo, hi float64) float64 {
	least, most := StepRange(lo, hi)
	v = Clamp(v, least, most)
	v, _ = strconv.ParseFloat(strconv.FormatFloat(v, 'g', 3, 64), 64) //nolint:errcheck // it was just formatted
	return v
}

// StepDecade is step v a decade coarser (up) or finer, held.
func StepDecade(v float64, up bool, lo, hi float64) float64 {
	if up {
		return StepHeld(v*10, lo, hi)
	}
	return StepHeld(v/10, lo, hi)
}

// StepKnobDeg is where the step knob points for step v, clockwise from the
// top.
func StepKnobDeg(v, lo, hi float64) float64 {
	least, most := StepRange(lo, hi)
	t := (math.Log10(v) - math.Log10(least)) / (math.Log10(most) - math.Log10(least))
	return -135 + 270*Clamp(t, 0, 1)
}

// StopDeg is where a small knob points at stop i of n, spread over the same
// travel as a step's.
func StopDeg(i, n int) float64 {
	if n < 2 {
		return -135
	}
	return -135 + 270*Clamp(float64(i)/float64(n-1), 0, 1)
}
