package videomusic

// The part of the raster a television shows, measured in the recording: 178
// clocks and 222 lines, about the middle of a single picture.
const (
	ClockMiddle = 128
	ClocksShown = 178
	LineMiddle  = 128
	LinesShown  = 222

	clockFrom = ClockMiddle - ClocksShown/2
	lineFrom  = LineMiddle - LinesShown/2
)

// Run is a lit part of a line, from its clock From up to To.
type Run struct {
	Line, From, To int
	Channel        int // whose color it has, 0 left and 1 right
}

// Field is one field of the picture.
type Field struct {
	Runs         []Run
	Across, Down int
	Shape        Shape
	Tap          [2]int                 // each channel's color
	Energy       [2][FieldLines]float64 // at each line, in the ramps' steps
}

// ringClocks is how long a ring's one-shots stay on (patent, FIG. 7).
const ringClocks = 7

// scan draws the field that u has just been through.
func (f *Field) scan(u *Unit) {
	f.Across, f.Down, f.Shape = min(max(u.Across, 0), 3), min(max(u.Down, 0), 3), u.Shape
	if u.Shape == ShapeAuto {
		f.Across, f.Down, f.Shape = u.auto.across, u.auto.down, u.auto.shape
		if u.AutoScan != AutoAll {
			f.Shape = u.AutoScan
		}
	}
	f.Energy = u.energies
	for c := range f.Tap {
		f.Tap[c] = ColorTap(u.channels[c].count)
	}
	f.Runs = f.Runs[:0]
	if f.Shape == ShapeOff {
		return
	}
	var across [LineClocks]float64
	for clock := range across {
		across[clock] = float64(rampAcross(clock, f.Across))
	}
	var beam objectLogic
	for line := lineFrom; line < lineFrom+LinesShown; line++ {
		down := float64(rampDown(line, f.Down))
		left, right := f.Energy[0][line]-down, f.Energy[1][line]-down
		beam.lineBegin()
		var run Run
		lit := false
		for clock := range LineClocks {
			on := beam.clock(left > across[clock], right > across[clock], f.Shape)
			on = on && clock >= clockFrom && clock < clockFrom+ClocksShown
			if lit && (!on || beam.channel != run.Channel) {
				run.To = clock
				f.Runs, lit = append(f.Runs, run), false
			}
			if on && !lit {
				run, lit = Run{Line: line, From: clock, Channel: beam.channel}, true
			}
		}
	}
}

// objectLogic is FIG. 7, which has the light, and FIG. 9, which has the color.
type objectLogic struct {
	left, right, apart bool
	rising, falling    int // clocks the counters 47 and 48 have still to run
	channel            int // the flip-flop 61
}

// lineBegin has the beam blanked before a line. The flip-flop stays as it was.
func (o *objectLogic) lineBegin() {
	o.left, o.right, o.apart, o.rising, o.falling = false, false, false, 0, 0
}

// clock is one clock with the channels on or off, and reports whether the beam
// is lit in it.
func (o *objectLogic) clock(left, right bool, shape Shape) bool {
	// FIG. 9: a channel alone sets its color, and where both come on it toggles,
	// so that the last one to turn on has it.
	switch {
	case left && right:
		if !o.left || !o.right {
			o.channel ^= 1
		}
	case left:
		o.channel = 0
	case right:
		o.channel = 1
	}
	o.left, o.right = left, right

	apart := left != right
	switch {
	case apart && !o.apart:
		o.rising = ringClocks
	case !apart && o.apart:
		o.falling = ringClocks
	}
	o.apart = apart
	ring := o.rising > 0 || o.falling > 0
	o.rising, o.falling = max(o.rising-1, 0), max(o.falling-1, 0)
	switch shape {
	case ShapeSolid:
		return left || right
	case ShapeHole:
		return apart
	case ShapeRing:
		return ring
	}
	return false
}
