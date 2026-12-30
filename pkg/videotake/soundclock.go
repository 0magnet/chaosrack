//go:build !js

package videotake

import "time"

// soundClock puts the picture on the sound's time. The speakers count samples by a clock
// of their own, which is never quite the computer's: the sound is written as it was made,
// and a frame at the sample the speakers had been given when it was drawn.
type soundClock struct {
	rate  int
	start time.Time
	made  int // samples written, silence with them
	fills int // stretches the speakers were given
	// ahead is how far the samples made are ahead of the time gone by, in seconds,
	// evened out over the speakers' stretches.
	ahead float64
}

const (
	// silentAfter is how far the sound may be behind the picture, in seconds, before the
	// speakers are taken to have stopped, and silence is written in its place.
	silentAfter = 0.5
	// fillsEvened is how many of the speakers' stretches ahead is evened out over.
	fillsEvened = 50
)

func (c *soundClock) seconds(at time.Time) float64 { return at.Sub(c.start).Seconds() }

// at is where on the sound's time a picture drawn at t goes, in seconds.
func (c *soundClock) at(t time.Time) float64 { return max(c.seconds(t)+c.ahead, 0) }

// silence is how many samples of it are to be written before a picture drawn at t, for
// speakers that give nothing.
func (c *soundClock) silence(t time.Time) int { return c.silenceOver(t, silentAfter) }

func (c *soundClock) silenceOver(t time.Time, late float64) int {
	n := c.at(t)*float64(c.rate) - float64(c.made)
	if n <= late*float64(c.rate) {
		return 0
	}
	c.made += int(n)
	return int(n)
}

// fill counts n samples given to the speakers at t, and answers how many of silence are
// to be written before them: the first stretch comes some time into the take.
func (c *soundClock) fill(n int, t time.Time) (silence int) {
	if c.fills == 0 {
		silence = max(int(c.seconds(t)*float64(c.rate))-n-c.made, 0)
	}
	c.made += silence + n
	c.fills++
	now := float64(c.made)/float64(c.rate) - c.seconds(t)
	c.ahead += (now - c.ahead) / float64(min(c.fills, fillsEvened))
	return silence
}
