package sceneplayer

import (
	"math"
	"time"
)

// clock is the player's time in samples: the sound the front end has
// pulled, less what it keeps queued, or the wall clock where nothing pulls
// the sound.
type clock struct {
	started bool
	audio   bool
	since   time.Time // when Start was called
	pulls   int64     // frames pulled through AudioOut
	pullAt  time.Time // when they were last pulled
	last    int64     // the last time heard gave, which it never goes back from
	peak    float32   // the loudest sample pulled
}

// start starts the clock at now, kept by the sound pulled with audio.
func (c *clock) start(now time.Time, audio bool) {
	c.started, c.audio, c.since = true, audio, now
}

// pulled counts n frames pulled at now.
func (c *clock) pulled(n int64, now time.Time) {
	c.pulls += n
	c.pullAt = now
}

// heard is the sample heard at now, at rate samples a second. Between
// pulls it moves on by the wall clock, never further than the sound
// pulled allows, and never back.
func (c *clock) heard(now time.Time, rate int) int64 {
	if !c.started {
		return 0
	}
	if c.audio && c.pulls == 0 && now.Sub(c.since) > audioWait {
		// Nothing plays the sound: keep time by the wall instead.
		c.audio = false
	}
	r := float64(rate)
	var h int64
	if c.audio {
		lat := int64(math.Round(outputLatency * r))
		h = c.pulls - lat + int64(now.Sub(c.pullAt).Seconds()*r)
		h = min(h, c.pulls-lat+int64(0.03*r))
	} else {
		h = int64(now.Sub(c.since).Seconds() * r)
	}
	h = max(h, c.last)
	c.last = h
	return h
}

// ahead is the sample sound and moments are made up to at now: a little
// past what the front end has pulled, or past what is heard on the wall
// clock.
func (c *clock) ahead(now time.Time, rate int) int64 {
	r := float64(rate)
	if c.audio {
		return c.pulls + int64(produceAhead*r)
	}
	return c.heard(now, rate) + int64((produceAhead+outputLatency)*r)
}
