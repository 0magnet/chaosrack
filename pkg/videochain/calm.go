package videochain

import "math"

// Calm holds how fast the levels can swing, whatever turns them. INVERT back and forth is
// a flash of the whole picture, and more than three in a second can bring on a seizure
// (WCAG 2.3.1). It follows a hand, a fifth of a second behind after a jump.
type Calm struct {
	at, aim [6]float64
	// way is which way each goes to aim, or went: -1, 0 or 1.
	way          [6]int
	last, turned float64 // in seconds: when it was asked, and when any last changed its way
	colors       []calmColor
}

// calmColor is how bright the levels have a color: which way that goes, the farthest it
// has been that way, and when it last turned, the oldest first.
type calmColor struct {
	of       [3]float64
	way      int
	farthest float64
	when     [5]float64
}

const (
	// calmRate is how many times a second one can go from end to end.
	calmRate = 6
	// calmTurn is the least time from one turn of a knob to the next, in seconds: six of
	// them, three flashes, take more than a second.
	calmTurn = 0.18
	// calmSecond is the least time from one turn of a color to the fifth after it. That
	// leaves one more for the colors between those it watches.
	calmSecond = 1.02
	// calmLight is the least change of brightness that is a turn. A flash's is 0.1, and
	// green, on its way to magenta, goes down and 0.07 up again.
	calmLight = 0.08
)

// calmSpans are what counts as end to end.
var calmSpans = [6]float64{1, 1, 1, 2, StepsOff, 2}

// calmColors are the colors that it watches: grays, and red, green and blue in all ways.
func calmColors() (out []calmColor) {
	for i := range 33 {
		x := float64(i) / 32
		out = append(out, calmColor{of: [3]float64{x, x, x}})
	}
	for i := 1; i < 26; i++ {
		out = append(out, calmColor{of: [3]float64{float64(i%3) / 2, float64(i/3%3) / 2, float64(i/9) / 2}})
	}
	return out
}

// lightOf is how bright the levels leave the color c, by WCAG's relative luminance.
func lightOf(step *Step, c [3]float64) (light float64) {
	y := lumaR*c[0] + lumaG*c[1] + lumaB*c[2]
	of, color := [5]float32(step[stepLevels:]), float64(step[stepLevels+5])
	for i, weight := range [3]float64{0.2126, 0.7152, 0.0722} {
		x := leveledPart(&of, min(max(y+color*(c[i]-y), 0), 1))
		if x <= 0.04045 {
			x /= 12.92
		} else {
			x = math.Pow((x+0.055)/1.055, 2.4)
		}
		light += weight * x
	}
	return light
}

func calmWay(from, to [6]float64) (way [6]int) {
	for i := range way {
		switch {
		case to[i] > from[i]:
			way[i] = 1
		case to[i] < from[i]:
			way[i] = -1
		}
	}
	return way
}

// Next is s with the levels where they have got to at now, in seconds.
func (c *Calm) Next(s Settings, now float64) Settings {
	var to [6]float64
	for i, k := range levelsKnobs {
		to[i] = s.Knobs[k]
	}
	if c.colors == nil {
		c.at, c.aim, c.last, c.turned, c.colors = to, to, now, math.Inf(-1), calmColors()
		c.look(to, now, true)
	}
	if now < c.last { // another clock
		c.last, c.turned = now, now
		for i := range c.colors {
			for j := range c.colors[i].when {
				c.colors[i].when[j] = now
			}
		}
	}
	since := now - c.last
	c.last = now
	if to == c.at {
		c.aim = to
		return s
	}
	if way := calmWay(c.at, to); way == c.way {
		c.aim = to
	} else if now-c.turned >= calmTurn {
		c.aim, c.way, c.turned = to, way, now
	}
	if next := c.toward(calmRate * since); next != c.at && c.look(next, now, false) {
		c.at = next
	}
	for i, k := range levelsKnobs {
		s.Knobs[k] = c.at[i]
	}
	return s
}

// toward is far on the way to aim, a whole number of shades at once.
func (c *Calm) toward(far float64) [6]float64 {
	whole := 0.0
	for i, span := range calmSpans {
		whole = max(whole, math.Abs(c.aim[i]-c.at[i])/span)
	}
	if whole <= far {
		return c.aim
	}
	next := c.at
	for i, k := range levelsKnobs {
		if next[i] += far / whole * (c.aim[i] - c.at[i]); k == LevelsSteps {
			next[i] = c.aim[i]
		}
	}
	return next
}

// look reports whether no color flashes too often by the levels at, and then goes by them.
// Two knobs that each go one way can have a color brighter at first and darker after.
func (c *Calm) look(at [6]float64, now float64, first bool) bool {
	var s Settings
	for i, k := range levelsKnobs {
		s.Knobs[k] = at[i]
	}
	var step Step
	s.levelsPut(&step)
	next := make([]calmColor, len(c.colors))
	for i, one := range c.colors {
		light := lightOf(&step, one.of)
		by := light - one.farthest
		switch {
		case first:
			one.farthest = light
			for j := range one.when {
				one.when[j] = math.Inf(-1)
			}
		case by*float64(one.way) > 0:
			one.farthest = light
		case math.Abs(by) >= calmLight:
			if now-one.when[0] < calmSecond {
				return false
			}
			copy(one.when[:], one.when[1:])
			one.way, one.farthest, one.when[len(one.when)-1] = -1, light, now
			if by > 0 {
				one.way = 1
			}
		}
		next[i] = one
	}
	c.colors = next
	return true
}
