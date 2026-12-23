package attractor

// A flow in the page runs a whole Trail a frame, so one turned to HOLD would
// be on its loop from one frame to the next, all of it. TrailCatch runs it on
// slowly just then, so that the loop is seen to form in the chaos, and to
// come apart when the flow is let go.

const (
	// trailCatchFrames is how many 60 Hz frames a Trail takes to be run on by
	// one Trail while the flow is caught or let go.
	trailCatchFrames = 90
	// trailCatchMost is how many it is given to come near its loop.
	trailCatchMost = 480
)

// TrailCatch is whether a trail is being caught or let go. The zero value is
// ready.
type TrailCatch struct {
	started bool
	loop    int     // the loop asked for, 0 for none
	on      bool    // being caught or let go
	settled float64 // the points run since it was
	waited  float64 // the frames it has taken
	carry   float64
}

// Points is how many points a trail of n runs on for a frame that stands for
// frames 60 Hz frames, and whether it is being caught: when it is not, the
// trail runs on as ever (TrailPace). loop is the loop it is asked to be held
// on (dynamics.HoldAsked) and held whether it is on it.
func (c *TrailCatch) Points(n int, frames float64, loop int, held bool) (k int, catching bool) {
	if !c.started {
		c.started, c.loop = true, loop // as it was found, held or not
	}
	if loop != c.loop {
		*c = TrailCatch{started: true, loop: loop, on: true}
	}
	if !c.on {
		return 0, false
	}
	if c.waited += frames; c.settled >= float64(n) || c.waited > trailCatchMost {
		c.on = false
		return 0, false
	}
	run := float64(n)*frames/trailCatchFrames + c.carry
	k = int(run)
	c.carry = run - float64(k)
	if held || loop == 0 {
		c.settled += float64(k)
	}
	return k, true
}
