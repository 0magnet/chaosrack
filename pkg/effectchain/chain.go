// Package effectchain is thirteen effects one after another on a stereo sound:
// the Effects bay's after the wobbulator, the tone and the room.
//
// It is written in the part of Go that internal/workletscript turns into
// JavaScript, so that the page's audio thread runs the same source as a native
// rack: numbers, arrays, structs by pointer, and no other package but math.
package effectchain

//go:generate go run ../../internal/workletscript -out ../attractor/effectchain.js chain.go knobs.go parts.go fourier.go filter.go phaser.go flanger.go crusher.go shifter.go stutter.go model.go vocoder.go strings.go pitch.go freeze.go grains.go tape.go

import "math"

// The chain works in ticks of this many samples from its start, whatever the
// size of the blocks it is given.
const tickSize = 32

const (
	chainGlideSeconds = 0.015 // how fast a knob is followed
	chainFadeSeconds  = 0.012 // how long an effect takes to come in or go out
	chainWarmSeconds  = 0.03  // how long it runs before it comes in, for its delays to fill
	chainFeedSeconds  = 0.008 // how long the sound takes to come into it then
	chainInputMost    = 4     // the loudest a sample is taken as
)

// effect is one of the chain: start has it begin from rest, and run changes
// the samples of b in place.
type effect interface {
	start(b *block)
	run(b *block)
}

// block is part of a tick on its way through the chain.
type block struct {
	rate float64
	n    int // how many samples
	from int // where in the tick they begin, 0 as a tick does
	l, r []float64
	// model and keys are the sides, silent where the chain was given none.
	model [3][]float64
	keys  [2][]float64
	chord []float64
	// was and now are the knobs as the tick begins and ends.
	was, now []float64
}

// at is knob k at the block's sample i.
func (b *block) at(k, i int) float64 {
	return b.was[k] + (b.now[k]-b.was[k])*float64(b.from+i+1)/tickSize
}

// link is one effect's place in the chain.
type link struct {
	fx     effect
	on     int // its switch among the knobs
	going  bool
	in     bool // whether it is coming in or going out
	ran    int  // samples since it started, as the tick begins
	amount float64
	loud   leveler
}

// Chain is one sound's way through the effects.
type Chain struct {
	b          block
	links      []*link
	dryL, dryR []float64
	tick       int // the sample of the tick next to come
	resting    bool
	glide      float64
	fade       float64
	warm, feed int     // chainWarmSeconds and chainFeedSeconds in samples
	loud       float64 // the loudest of the last run
}

// NewChain is a chain at rest, for rate samples a second.
func NewChain(rate float64) *Chain {
	c := &Chain{resting: true}
	c.b.rate = rate
	c.b.l = make([]float64, tickSize)
	c.b.r = make([]float64, tickSize)
	for i := range c.b.model {
		c.b.model[i] = make([]float64, tickSize)
	}
	for i := range c.b.keys {
		c.b.keys[i] = make([]float64, tickSize)
	}
	c.b.chord = make([]float64, ChordSize)
	c.b.was = make([]float64, KnobCount)
	c.b.now = make([]float64, KnobCount)
	c.dryL = make([]float64, tickSize)
	c.dryR = make([]float64, tickSize)
	c.glide = 1 - math.Exp(-tickSize/(chainGlideSeconds*rate))
	c.fade = 1 / (chainFadeSeconds * rate)
	c.warm = int(chainWarmSeconds * rate)
	c.feed = int(chainFeedSeconds * rate)
	c.links = make([]*link, 13)
	c.links[0] = newLink(rate, FilterOn, newFilter())
	c.links[1] = newLink(rate, PhaserOn, newPhaser())
	c.links[2] = newLink(rate, FlangerOn, newFlanger(rate))
	c.links[3] = newLink(rate, CrusherOn, newCrusher(rate))
	c.links[4] = newLink(rate, ShifterOn, newShifter(rate))
	c.links[5] = newLink(rate, StutterOn, newStutter(rate))
	c.links[6] = newLink(rate, ModelOn, newModel(rate))
	c.links[7] = newLink(rate, VocoderOn, newVocoder(rate))
	c.links[8] = newLink(rate, StringsOn, newStrings(rate))
	c.links[9] = newLink(rate, PitchOn, newPitch(rate))
	c.links[10] = newLink(rate, FreezeOn, newFreeze(rate))
	c.links[11] = newLink(rate, GrainsOn, newGrains(rate))
	c.links[12] = newLink(rate, TapeOn, newTape(rate))
	return c
}

func newLink(rate float64, on int, fx effect) *link {
	k := &link{on: on, fx: fx}
	k.loud.fall = math.Exp(-1 / (levelerSeconds * rate))
	k.loud.least = 1
	return k
}

// Up reports whether any effect is switched on in s.
func (s *Settings) Up() bool {
	for i := range s.Knobs {
		if s.Knobs[i] > 0.5 && KnobSwitch(i) {
			return true
		}
	}
	return false
}

// KnobSwitch reports whether knob i is an effect's own switch.
func KnobSwitch(i int) bool {
	return i == FilterOn || i == PhaserOn || i == FlangerOn || i == CrusherOn || i == ShifterOn ||
		i == StutterOn || i == ModelOn || i == VocoderOn || i == StringsOn || i == PitchOn ||
		i == FreezeOn || i == GrainsOn || i == TapeOn
}

// Resting reports whether a sound through the chain comes out as it went in.
func (c *Chain) Resting(s *Settings) bool { return c.resting && !s.Up() }

// Ringing reports whether the last run left something to be heard.
func (c *Chain) Ringing() bool { return !c.resting && c.loud > 1e-4 }

// Run puts l and r, of the same length, through the chain in place.
func (c *Chain) Run(s *Settings, sides *Sides, l, r []float32) {
	c.loud = 0
	if c.Resting(s) {
		return
	}
	if c.resting {
		c.resting = false
		c.tick = 0
		copy(c.b.now, s.Knobs[:])
	}
	for at := 0; at < len(l); {
		if c.tick == 0 && !c.tickStart(s) {
			return
		}
		n := min(tickSize-c.tick, len(l)-at)
		c.part(sides, l, r, at, n)
		at += n
		c.tick = (c.tick + n) % tickSize
	}
}

// tickStart moves the knobs on, and reports whether anything is still up.
func (c *Chain) tickStart(s *Settings) bool {
	copy(c.b.was, c.b.now)
	for i := range c.b.now {
		c.b.now[i] += (s.Knobs[i] - c.b.now[i]) * c.glide
	}
	copy(c.b.chord, s.Chord[:])
	c.b.from = 0
	up := false
	for _, k := range c.links {
		// A switch is thrown, not turned.
		c.b.now[k.on] = s.Knobs[k.on]
		on := c.b.now[k.on] > 0.5
		if on && !k.going {
			k.ran = -tickSize
			k.loud.out = 0
			k.loud.in = 0
			k.fx.start(&c.b)
		}
		k.ran = min(k.ran+tickSize, c.warm)
		k.in = on && k.ran == c.warm
		k.going = on || k.amount > 0
		up = up || k.going
	}
	c.resting = !up
	return up
}

// part puts n samples from at through every effect that is up.
func (c *Chain) part(sides *Sides, l, r []float32, at, n int) {
	b := &c.b
	b.n = n
	b.from = c.tick
	take(b.l, l, at, n)
	take(b.r, r, at, n)
	for i := range b.model {
		take(b.model[i], sides.Model[i], at, n)
	}
	for i := range b.keys {
		take(b.keys[i], sides.Keys[i], at, n)
	}
	for _, k := range c.links {
		if k.going {
			c.through(k, b)
		}
	}
	for i := range n {
		l[at+i] = float32(b.l[i])
		r[at+i] = float32(b.r[i])
		c.loud = max(c.loud, math.Abs(b.l[i]), math.Abs(b.r[i]))
	}
}

// through puts b through link k, as much of it as the effect is in by.
func (c *Chain) through(k *link, b *block) {
	copy(c.dryL, b.l)
	copy(c.dryR, b.r)
	if k.ran < c.feed {
		for i := range b.n {
			g := smooth(min(1, float64(k.ran+b.from+i)/float64(c.feed)))
			b.l[i] *= g
			b.r[i] *= g
		}
	}
	k.fx.run(b)
	for i := range b.n {
		if k.in {
			k.amount = min(1, k.amount+c.fade)
		} else {
			k.amount = max(0, k.amount-c.fade)
		}
		g := k.loud.next(max(math.Abs(c.dryL[i]), math.Abs(c.dryR[i])), max(math.Abs(b.l[i]), math.Abs(b.r[i])))
		b.l[i] = c.dryL[i] + k.amount*(g*b.l[i]-c.dryL[i])
		b.r[i] = c.dryR[i] + k.amount*(g*b.r[i]-c.dryR[i])
	}
}

// take puts n samples of x from at into to, silence where x is empty, and no
// sample that is not a number or is louder than chainInputMost.
func take(to []float64, x []float32, at, n int) {
	for i := range n {
		v := 0.0
		if len(x) > 0 {
			v = float64(x[at+i])
		}
		if !(v <= chainInputMost) {
			v = 0
			if len(x) > 0 && x[at+i] > 0 {
				v = chainInputMost
			}
		}
		to[i] = max(v, -chainInputMost)
	}
}
