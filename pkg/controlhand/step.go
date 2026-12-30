package controlhand

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/led"
)

// A quantity's step knob, the small knob under its knob: a notch of the
// wheel, or StepDragPx of a drag, makes the step ten times coarser (up) or
// finer, between StepRange's ends, and the knob points along that range on
// a log scale.

// StepDragPx is how far a drag on a step knob goes for a decade, in CSS
// pixels.
const StepDragPx = 12

// StepPlaces is how many digits a step's readout has, and stepLeast the finest step
// they can say, with one before the point.
const (
	StepPlaces = 7
	stepLeast  = 1e-6
)

// StepRange is how far the step of a quantity over lo..hi can go: from the
// whole range in one step down to a ten-millionth of it, or to the finest step
// that its readout can say.
func StepRange(lo, hi float64) (least, most float64) {
	span := hi - lo
	if !(span > 0) {
		return stepLeast, 1
	}
	return min(max(span*1e-7, stepLeast), span), span
}

// StepReading is step v of a quantity over lo..hi as its readout has it: always
// StepPlaces digits, with the point where the coarsest step has room before it, so
// that a decade up or down lights another place and moves nothing. The point goes
// left, as led.Floating's does, for a step too fine to be read with it there.
func StepReading(v, lo, hi float64) string {
	_, most := StepRange(lo, hi)
	read := StepHeld(v, lo, hi)
	dec := max(StepPlaces-led.IntDigits(0, most), 0)
	for ; dec < StepPlaces-1; dec++ {
		scaled := read * math.Pow(10, float64(dec))
		if math.Abs(scaled-math.Round(scaled)) < 1e-6*max(scaled, 1e-3) {
			break
		}
	}
	return led.Format(v, StepPlaces-dec, dec, false)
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
