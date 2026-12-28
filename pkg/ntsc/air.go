package ntsc

// Air is when the frames of a broadcast go by. They come at their own rate, whatever
// the picture that is sent does, and stand still for no still one.
type Air struct {
	// Frame is the number of the last.
	Frame uint64

	began bool
	last  float64 // when it was looked at with a frame due, in seconds
	due   float64 // when the next frame is
}

// Due reports whether a frame goes by at now, in seconds.
func (a *Air) Due(now float64) bool { return !a.began || now < a.last || now >= a.due }

// Next reports whether a frame goes by at now, in seconds, and how long it is after the
// one before. A rack too slow for all of them leaves some out.
func (a *Air) Next(now float64) (since float64, another bool) {
	if !a.began || now < a.last {
		*a = Air{Frame: a.Frame + 1, began: true, last: now, due: now + FrameSeconds}
		return FrameSeconds, true
	}
	if !a.Due(now) {
		return 0, false
	}
	since = now - a.last
	a.Frame++
	a.last = now
	if a.due += FrameSeconds; a.due <= now {
		a.due = now + FrameSeconds
	}
	return since, true
}

// Rest has no frame go by for so many seconds more.
func (a *Air) Rest(seconds float64) { a.due = max(a.due, a.last+seconds) }
