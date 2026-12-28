// Package lookdeck is what the rack's Looks bay works by: its pads and what they
// hold, when the next look lands, the picture of the pads, and the part of the
// scene that a projector gets. It knows nothing of the rack that it changes.
package lookdeck

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The pads of the bay: two rows, and as many banks of them.
const (
	PadColumns = 8
	PadRows    = 2
	BankPads   = PadColumns * PadRows
	Banks      = 4
	Pads       = Banks * BankPads
)

// PadNone is no pad.
const PadNone = -1

// When a pad that is pressed lands: at once, on the next beat or on the next bar.
const (
	StartNow  = "now"
	StartBeat = "beat"
	StartBar  = "bar"
)

// What comes by itself every so many bars.
const (
	ChainOff    = "off"
	ChainNext   = "next"
	ChainRandom = "random"
)

// beatLate is how many beats late a look of the chain still lands.
const beatLate = 0.5

// beatSlack is how far off a boundary a beat may be and still be on it.
const beatSlack = 1e-6

// Settings are the bay's knobs as they stand.
type Settings struct {
	Start, Chain string
	Every        int // bars
	Bank         int
}

// Moment is what a frame has the rack do: get pad Prepare ready, and have pad Land be
// the look on now. Each is PadNone on most frames.
type Moment struct{ Prepare, Land int }

// Deck is which look is on, which comes next, and when. Its time is in beats that never
// go back, on the beats and bars of the rack's clock, or of its own at the same tempo
// while the rack's stands still.
type Deck struct {
	// Filled reports whether a pad holds a look, and Dice is a whole number from 0 to
	// below n.
	Filled func(pad int) bool
	Dice   func(n int) int

	begun    bool
	on, next int
	asked    bool // next was pressed, and is not the chain's
	pressed  bool // since the last step
	prepared bool
	due      float64
	beats    float64 // where the time is
	bar      float64 // beats to a bar
	clock    float64 // the rack's own beats, last time
	running  bool
	landed   float64 // when the look on now came, for the chain to count from
	was      Settings
}

func (d *Deck) begin() {
	if !d.begun {
		d.begun, d.on, d.next, d.bar = true, PadNone, PadNone, 4
	}
}

// On is the pad whose look came last, and Next the one that comes.
func (d *Deck) On() int { d.begin(); return d.on }

// Next is the pad that comes next, PadNone while none does.
func (d *Deck) Next() int { d.begin(); return d.next }

// Press has pad come next, as set has it. A pad pressed again before it lands is not to
// come after all.
func (d *Deck) Press(pad int, set Settings) {
	d.begin()
	if d.asked && d.next == pad && !d.prepared {
		d.next, d.asked = PadNone, false
		d.chain(set)
		return
	}
	d.next, d.asked, d.pressed, d.prepared = pad, true, true, false
}

// boundary is the first moment for start at or after beats.
func (d *Deck) boundary(start string, beats float64) float64 {
	step := 0.0
	switch start {
	case StartBeat:
		step = 1
	case StartBar:
		step = d.bar
	}
	if step == 0 {
		return beats
	}
	return math.Ceil(beats/step-beatSlack) * step
}

// Forget has no look be on and none come: the rack was put back as it opens.
func (d *Deck) Forget() {
	d.begin()
	d.on, d.next, d.asked, d.prepared, d.landed = PadNone, PadNone, false, false, d.beats
	d.was = Settings{}
}

// Step runs the deck on by seconds, on clock. lead is how long before it lands a look
// has to be made ready, in seconds.
func (d *Deck) Step(clock keysynth.Clock, set Settings, seconds, lead float64) Moment {
	d.begin()
	d.follow(clock, seconds)
	if set != d.was {
		if set.Chain != d.was.Chain || set.Bank != d.was.Bank {
			if set.Chain != d.was.Chain {
				d.landed = d.beats
			}
			if !d.asked && !d.prepared {
				d.next = PadNone
			}
		}
		d.was = set
	}
	d.chain(set)
	out := Moment{PadNone, PadNone}
	if d.next == PadNone {
		return out
	}
	ahead := lead * max(clock.BPM, 1) / 60
	if !d.prepared {
		if d.pressed {
			if d.pressed, d.due = false, d.beats; set.Start != StartNow {
				d.due = d.boundary(set.Start, d.beats+ahead)
			}
		}
		if d.beats < d.due-ahead {
			return out
		}
		d.prepared, out.Prepare = true, d.next
	}
	if d.beats+beatSlack >= d.due {
		out.Land, d.on = d.next, d.next
		d.next, d.asked, d.prepared, d.landed = PadNone, false, false, d.beats
		d.chain(set)
	}
	return out
}

// follow runs the time on, and puts it back in step with a clock that has jumped.
func (d *Deck) follow(clock keysynth.Clock, seconds float64) {
	was, bar := d.beats, d.bar
	d.bar = float64(max(clock.PerBar, 1))
	free := max(seconds, 0) * max(clock.BPM, 1) / 60
	if !clock.Running {
		d.beats, d.running = d.beats+free, false
		d.dueMoved(was, bar)
		return
	}
	ran := clock.Beats - d.clock
	jumped := !d.running || d.bar != bar || ran < 0 || ran > free+d.bar
	d.clock, d.running = clock.Beats, true
	if !jumped {
		d.beats += ran
		return
	}
	in := math.Mod(clock.Beats, d.bar)
	if in < 0 {
		in += d.bar
	}
	at := math.Floor(was/d.bar)*d.bar + in
	for at < was {
		at += d.bar
	}
	d.beats = at
	d.landed += at - was
	if d.due > was && !d.prepared {
		d.due += at - was
		if step := d.bar; d.next != PadNone && d.due != at {
			if d.asked && d.was.Start == StartBeat {
				step = 1
			}
			d.due = math.Ceil(d.due/step-beatSlack) * step
		}
	}
}

// dueMoved keeps a look that is to come on a bar on one when the bars change length.
func (d *Deck) dueMoved(was, bar float64) {
	if bar != d.bar && d.next != PadNone && !d.prepared && d.due > was && (!d.asked || d.was.Start == StartBar) {
		d.due = math.Ceil(d.due/d.bar-beatSlack) * d.bar
	}
}

// chain picks what comes by itself, if CHAIN is on and nothing was pressed.
func (d *Deck) chain(set Settings) {
	if d.asked || d.prepared {
		return
	}
	if set.Chain != ChainNext && set.Chain != ChainRandom {
		d.next = PadNone
		return
	}
	if d.next == PadNone || d.Filled != nil && !d.Filled(d.next) {
		d.next = d.follower(set)
	}
	if d.next == PadNone {
		return
	}
	every := float64(max(set.Every, 1)) * d.bar
	from := math.Floor(d.landed/d.bar+beatSlack) * d.bar
	d.due = from + every
	for d.due < d.beats-beatLate { // EVERY was turned down below what has gone by
		d.due += d.bar
	}
}

// follower is the chain's next pad of the bank, PadNone when there is no other.
func (d *Deck) follower(set Settings) int {
	first := set.Bank * BankPads
	var filled []int
	for pad := first; pad < first+BankPads; pad++ {
		if pad != d.on && (d.Filled == nil || d.Filled(pad)) {
			filled = append(filled, pad)
		}
	}
	if len(filled) == 0 {
		return PadNone
	}
	if set.Chain == ChainRandom && d.Dice != nil {
		return filled[d.Dice(len(filled))]
	}
	for _, pad := range filled {
		if pad > d.on {
			return pad
		}
	}
	return filled[0]
}

// Arrived has pad be on without its coming: the rack was stored on it.
func (d *Deck) Arrived(pad int) {
	d.begin()
	d.on, d.landed = pad, d.beats
	if d.next == pad {
		d.next, d.asked, d.prepared = PadNone, false, false
	}
}
