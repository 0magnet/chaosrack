package attractor

// TurtleCycle is the clock of the Turtle's CYCLE, by which the modulus goes on by one
// every so many seconds.
type TurtleCycle struct {
	on bool
	at float64 // when it next does
}

// Next is the modulus after mod, once secs seconds have gone by at now, and false until
// then. With secs at 0, as while the rack is paused, the clock is put back.
func (c *TurtleCycle) Next(mod, secs, now float64) (next int, due bool) {
	switch {
	case secs <= 0:
		c.on = false
		return 0, false
	case !c.on:
		c.on, c.at = true, now+secs
		return 0, false
	case now < c.at:
		return 0, false
	}
	c.at = now + secs
	if next = int(mod) + 1; next > TurtleModTop {
		next = 1
	}
	return next, true
}
