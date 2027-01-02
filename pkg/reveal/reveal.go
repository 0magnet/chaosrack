// Package reveal is what a model's lines open on the pictures behind them: a wipe from one
// picture to another, a film on each half, older pictures in the depth, paint that dries.
//
// Clock says what a frame is to do. The page does it with Shaders, and Raster without a GPU.
package reveal

import "math"

// Effect is one of them.
type Effect int

// The effects.
const (
	Off   Effect = iota
	Iris         // the lines wipe from the first picture to the second
	Films        // the near half has the first, and the far half the second
	Depth        // the farther, the older the picture
	Burn         // opens where the picture is bright
	Sound        // the loudness keeps it open, and a beat opens it wide
	Glass        // the surface bends the picture
	Brush        // the lines paint the picture as it is then, and it dries
)

// Settings are the knobs.
type Settings struct {
	Effect Effect
	// Amount and Width are from 0 to 1. What Amount is, the effect says.
	Amount, Width float64
	Seconds       float64
	// Kept is that what was opened stays, and Life how long the rack keeps lines as it is.
	Kept bool
	Life float64
	// Negative has the far half inverted.
	Negative bool
}

// Light is how much of 255 is lit, or goes, in a frame.
type Light = int

const lit = 255

// Step is what a frame does to what there is, and how it is shown.
type Step struct {
	Effect   Effect
	Clear    bool  // nothing is left of the frame before
	Fade     Light // goes of what was open
	Rise     Light // comes of the second picture where the wipe has been
	Width    int   // how far a line opens beside itself, in cells
	Grow     int   // how far all that is open grows, in cells
	Full     bool  // all is open
	Cut      float64
	Gate     float64 // the brightness that it opens at, below 0 for any
	Bend     float64
	Dry      Light   // goes of the paint
	Hold     float64 // the part of its time that paint is as it was painted
	Negative bool
	// Resting is that the wipe is not going, and the first picture is all there is.
	Resting bool
	// Keep has the picture of this frame be kept, Since is how long ago the last one was,
	// and Every how far apart they are, in seconds. Blend is how they go over.
	Keep         bool
	Since, Every float64
	Blend        float64
}

// Pictured is how many pictures the effect has: the second is for two of them.
func (e Effect) Pictured() int {
	switch e {
	case Off:
		return 0
	case Iris, Films:
		return 2
	}
	return 1
}

// Coarse reports whether what is open beside the lines is shown.
func (s *Step) Coarse() bool {
	return s.Width > 0 || s.Effect == Iris || s.Effect == Sound || s.Effect == Glass
}

// Gathers reports whether the lines go into it: in silence they are as thin as they are.
func (s *Step) Gathers() bool { return s.Width > 0 || s.Grow > 0 || s.Effect != Sound }

// The cells that the hole grows by, and the pictures that Depth keeps.
const (
	cellsHigh = 240
	// WidthMost is how many cells a line opens to each side at most, and GrowMost how many
	// all that is open grows in one go.
	WidthMost = 8
	GrowMost  = 4

	KeptCount = 24
	KeptWide  = 480
	KeptHigh  = 270
)

// Cell is how many pixels across a cell is in a picture high pixels high.
func Cell(high int) int { return max((high+cellsHigh/2)/cellsHigh, 1) }

// Cells is how many there are each way.
func Cells(wide, high int) (across, up int) {
	k := Cell(high)
	return (wide + k - 1) / k, (high + k - 1) / k
}

// Clock runs the effects.
type Clock struct {
	Ear     Ear
	effect  Effect
	running bool
	at      float64 // of the wipe, 0 to 1
	grown   float64
	fade    carried
	rise    carried
	dry     carried
	since   float64
	kept    bool
}

// carried is light that goes at any rate, with what is less than a whole step left for later.
type carried struct{ left float64 }

func (c *carried) next(seconds, life float64) Light {
	if life <= 0 || seconds >= life {
		return lit
	}
	c.left += float64(lit) * seconds / life
	out := math.Floor(c.left)
	c.left -= out
	return Light(out)
}

// Start has the wipe begin, or begin anew.
func (c *Clock) Start() { c.running, c.at, c.grown = true, 0, 0 }

// Stop ends it where it began.
func (c *Clock) Stop() { c.running = false }

// Running reports whether it goes.
func (c *Clock) Running() bool { return c.running }

const (
	// irisReach is how far the hole grows in all, in diagonals: from the middle it has all
	// of the picture.
	irisReach = 0.6
	irisSoft  = 0.4 // the most of its time that the second picture takes to come
	beatReach = 0.06
)

// Next is what the frame does that is seconds after the last, of a picture wide by high.
// done is that the wipe has come to its end.
func (c *Clock) Next(s Settings, seconds float64, wide, high int) (st Step, done bool) {
	across, up := Cells(wide, high)
	st = Step{Effect: s.Effect, Cut: 0.5, Gate: -1, Width: int(s.Width*WidthMost + 0.5), Negative: s.Negative, Rise: lit}
	if st.Clear = c.effect != s.Effect; st.Clear {
		c.effect, c.since, c.kept = s.Effect, 0, false
	}
	keeps := func(life float64) Light {
		if s.Kept {
			return 0
		}
		return c.fade.next(seconds, max(life, s.Life))
	}
	switch s.Effect {
	case Iris:
		if !c.running {
			st.Resting = true
			return st, false
		}
		st.Clear = st.Clear || c.at == 0
		c.at = min(c.at+seconds/max(s.Seconds, 0.05), 1)
		soft := irisSoft * s.Amount
		opened := min(c.at/(1-soft), 1)
		to := irisReach * math.Hypot(float64(across), float64(up)) * math.Pow(opened, 2.5)
		st.Grow = int(to - c.grown)
		c.grown += float64(st.Grow)
		st.Full = opened >= 1
		st.Rise = c.rise.next(seconds, soft*s.Seconds)
		if c.at >= 1 {
			c.running, done = false, true
		}
	case Films:
		st.Fade, st.Cut = keeps(s.Seconds), 1-s.Amount
	case Depth:
		st.Fade, st.Blend = keeps(0), s.Amount
		st.Every = s.Seconds / (KeptCount - 1)
		c.since += seconds
		if !c.kept || c.since >= st.Every {
			c.kept, st.Keep, c.since = true, true, 0
		}
		st.Since = c.since
	case Burn:
		st.Fade, st.Gate = keeps(s.Seconds), s.Amount
	case Sound:
		loud, beat := c.Ear.Loud(s.Amount)
		st.Fade = keeps(s.Seconds * loud)
		if beat {
			st.Grow = max(int(beatReach*float64(up)), 1)
		}
	case Glass:
		st.Fade, st.Bend = keeps(s.Seconds), s.Amount
	case Brush:
		st.Fade, st.Dry, st.Hold = lit, lit, 0.95*s.Amount
		if s.Kept {
			st.Dry = 0
		} else {
			st.Dry = c.dry.next(seconds, max(s.Seconds, s.Life))
		}
	}
	return st, done
}

// Ear follows how loud the rack is, and hears its beats.
type Ear struct {
	level, mean float64
	rested      float64 // since the last beat, in seconds
	armed, beat bool
}

const (
	earFall   = 0.25 // seconds that a sound is heard after it
	earMean   = 1.0  // seconds of the mean that a beat is over
	earRise   = 1.35 // how far
	earLeast  = 0.01
	beatApart = 0.34 // at most three a second, for who cannot have light flash
)

// Hear takes the level of a frame, the mean power's root, seconds after the last.
func (e *Ear) Hear(level, seconds float64) {
	part := func(of float64) float64 { return 1 - math.Exp(-seconds/of) }
	if e.mean == 0 {
		e.mean = level
	}
	e.level = max(level, e.level+(level-e.level)*part(earFall))
	e.rested += seconds
	e.beat = e.armed && level > earLeast && level > earRise*e.mean && e.rested > beatApart
	if e.beat {
		e.armed, e.rested = false, 0
	} else if level < e.mean*1.1 || e.rested > 4*beatApart {
		e.armed = true
	}
	e.mean += (level - e.mean) * part(earMean)
}

// Loud is from 0 to 1 by how much it hears, and whether there is a beat.
func (e *Ear) Loud(sense float64) (loud float64, beat bool) {
	if e.level < 1e-4 {
		return 0, false
	}
	return min(8*sense*e.level, 1), e.beat && sense > 0
}

// PlacesOf is where of a picture of size pixels each of n pixels is, which has scale of it
// in sight around its middle.
func PlacesOf(n, size int, scale float32, to []int) []int {
	to = to[:0]
	for i := range n {
		u := 0.5 + ((float64(i)+0.5)/float64(n)-0.5)*float64(scale)
		to = append(to, min(max(int(u*float64(size)), 0), size-1))
	}
	return to
}
