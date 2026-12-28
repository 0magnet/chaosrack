package videomusic

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The picture in the model's units, 4 by 3 as a television's.
const (
	HalfWide = 4.0
	HalfHigh = 3.0
	depthTop = 3.0 // how far DEPTH at 1 brings out the most a line can hold
)

// The colors, in degrees of hue. Neither the patent nor the schematic gives
// them: they are fitted to 380 frames of the recording, against its own sound.
const (
	hueFirst   = 260.0 // of tap 16, the lowest sounds
	huePerTap  = 17.0
	huePerStep = 4.5 // of the ramps, from the middle of a diamond outward
)

// Reach is how far the picture goes from its middle.
func (u *Unit) Reach() float64 { return HalfWide }

// hueAt is the turn of the hue, 1 as a whole one, of a tap at a place whose ramps
// add up to steps. It goes on past 1.
func hueAt(tap, steps int) float64 {
	return (hueFirst + huePerTap*float64(16-tap) + huePerStep*float64(steps)) / 360
}

// Beam puts the last field in path: its lines from the top, the beam on where
// the box lights it.
func (u *Unit) Beam(path *beampath.Path) {
	path.Reset()
	path.Begin(beampath.Point{}, 0, 0) // for a dark screen
	f := &u.shown
	for _, r := range f.Runs {
		energy, down := f.Energy[r.Channel][r.Line], rampDown(r.Line, f.Down)
		place := func(clock int) (beampath.Point, float64) {
			steps := down + rampAcross(min(clock, r.To-1), f.Across)
			return beampath.Point{
				HalfWide * float64(clock-ClockMiddle) / (ClocksShown / 2),
				HalfHigh * float64(LineMiddle-r.Line) / (LinesShown / 2),
				depthTop * u.Depth * min(max(energy-float64(steps), 0)/RampTop, 1),
			}, hueAt(f.Tap[r.Channel], steps)
		}
		at, hue := place(r.From)
		turned := math.Floor(hue)
		path.Begin(at, hue-turned, 1)
		for clock := r.From; clock < r.To; {
			clock = min(rampTurn(clock, f.Across), r.To)
			to, next := place(clock)
			// Past a whole turn the hue goes on from its other end.
			if end := math.Floor(next); end != turned {
				seam := max(end, turned)
				part := (seam - hue) / (next - hue)
				for i := range at {
					at[i] += (to[i] - at[i]) * part
				}
				path.To(at, seam-turned, 1)
				path.To(at, seam-end, 1)
				turned = end
			}
			path.To(to, next-turned, 1)
			at, hue = to, next
		}
	}
}

// rampTurn is the first clock after clock where the ramp along a line turns.
func rampTurn(clock, i int) int {
	switch i {
	case 0, 1, 2:
		long := 16 << (3 - i)
		return (clock/long + 1) * long
	default:
		return ((clock+4)/16+1)*16 - 4
	}
}
