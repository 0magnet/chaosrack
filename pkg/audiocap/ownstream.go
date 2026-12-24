//go:build !js

package audiocap

import (
	"time"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// ownStream finds which of the sound server's streams is a page's own.
//
// A browser gives every page's audio a stream, and all of them carry the
// browser's name and process. But it stops the stream when the page suspends
// its audio and starts it when the page resumes, within some 15 ms, and the
// page says so as it does (audiosrc.OwnWord). The one stream that started
// between the page's "starting" and a little after its "started" is the
// page's. Two that did leave it unclear, unless one of them had stopped, alone,
// with the page.
//
// A browser hands a stopped stream to whichever of its pages starts next, so
// what was found holds only until the stream stops.
type ownStream struct {
	index uint32 // the page's stream
	known bool
	still bool // that stream has stopped
	plays bool // the page's audio runs, as it says
	// absent is that the page's audio started and no stream did: it is not
	// heard here, as from a muted tab. The next stream to start may be it.
	absent bool

	starts, stops []ownEvent
	start, stop   ownWindow
	stopped       uint32 // the stream that stopped with the page, alone
	stoppedKnown  bool
	stopSeen      bool // any did
}

// ownEvent is a stream starting or stopping.
type ownEvent struct {
	index uint32
	at    time.Time
}

// ownWindow is the time in which the page's stream does what the page says.
type ownWindow struct {
	open     bool
	from, to time.Time
}

const (
	// ownBefore and ownAfter are how long before the page's word and after
	// its last one its stream may move. A busy page speaks late.
	ownBefore = 60 * time.Millisecond
	ownAfter  = 350 * time.Millisecond
	// ownSilent is ownBefore for a sound after a silence: the page notices
	// it when it next draws.
	ownSilent = 400 * time.Millisecond
	// ownWait is how long a start may take that was asked for, a new stream
	// under load, before the words are given up on.
	ownWait = 5 * time.Second
	// ownKept is how long what the streams did is remembered.
	ownKept = 10 * time.Second
)

// moved takes stream index starting or stopping.
func (o *ownStream) moved(index uint32, started bool, at time.Time) {
	if o.index == index {
		o.still = !started
	}
	if started {
		o.absent = false
		o.starts = append(o.starts, ownEvent{index, at})
		if o.known && o.index == index && !o.start.holds(at) {
			// Another page may have it now. The page says so if it is its own.
			o.known = false
		}
		return
	}
	o.stops = append(o.stops, ownEvent{index, at})
}

// hear takes a word of the page's.
func (o *ownStream) hear(w audiosrc.OwnWord, at time.Time) {
	switch w {
	case audiosrc.OwnIdle:
		o.plays = false
	case audiosrc.OwnPlaying:
		o.plays = true
	case audiosrc.OwnStarting:
		o.plays = true
		o.start = ownWindow{open: true, from: at.Add(-ownBefore), to: at.Add(ownWait)}
	case audiosrc.OwnStarted:
		o.plays = true
		if !o.start.open {
			o.start = ownWindow{open: true, from: at.Add(-ownBefore)}
		}
		o.start.to = at.Add(ownAfter)
	case audiosrc.OwnSounding:
		// One that never stopped is still it: what started now is another's.
		if !o.start.open && (!o.known || o.still) {
			o.start = ownWindow{open: true, from: at.Add(-ownSilent), to: at.Add(ownAfter)}
		}
	case audiosrc.OwnStopping:
		o.stoppedKnown, o.stopSeen = false, false
		o.stop = ownWindow{open: true, from: at.Add(-ownBefore), to: at.Add(ownWait)}
	case audiosrc.OwnStopped:
		o.plays = false
		if !o.stop.open {
			o.stop = ownWindow{open: true, from: at.Add(-ownBefore)}
		}
		o.stop.to = at.Add(ownAfter)
	}
}

// step takes the time and decides what can be decided.
func (o *ownStream) step(now time.Time) {
	if o.stop.open {
		in := o.stop.streams(o.stops)
		o.stopped, o.stoppedKnown = 0, len(in) == 1
		o.stopSeen = len(in) > 0
		if len(in) == 1 {
			o.stopped = in[0]
		}
		o.stop.open = now.Before(o.stop.to)
	}
	if o.start.open {
		in := o.start.streams(o.starts)
		over := !now.Before(o.start.to)
		switch {
		case len(in) == 1:
			// Left out at once, before the window ends: a page's first sound
			// often starts it. A second start takes it back.
			o.index, o.known, o.still = in[0], true, false
		case len(in) > 1:
			o.known = o.stoppedKnown && contains(in, o.stopped)
			o.index, o.still = o.stopped, false
		case over && !o.known && !o.stopSeen:
			o.absent = true
		}
		o.start.open = !over
	}
	o.starts, o.stops = lately(o.starts, now), lately(o.stops, now)
}

// waiting reports whether step has something to decide.
func (o *ownStream) waiting() bool { return o.start.open || o.stop.open }

// leftOut is the stream to leave out, if there is one.
func (o *ownStream) leftOut() (uint32, bool) { return o.index, o.known && o.plays }

// clear reports whether it is known what is the page's: its stream, or that
// it has none because it does not play or is not heard here.
func (o *ownStream) clear() bool { return o.known || !o.plays || o.absent }

// gone takes stream index away.
func (o *ownStream) gone(index uint32) {
	if o.known && o.index == index {
		o.known = false
	}
}

func (w ownWindow) holds(at time.Time) bool {
	return w.open && !at.Before(w.from) && !at.After(w.to)
}

// streams is each stream with an event in the window, once.
func (w ownWindow) streams(events []ownEvent) []uint32 {
	var in []uint32
	for _, e := range events {
		if w.holds(e.at) && !contains(in, e.index) {
			in = append(in, e.index)
		}
	}
	return in
}

func contains(in []uint32, index uint32) bool {
	for _, i := range in {
		if i == index {
			return true
		}
	}
	return false
}

func lately(events []ownEvent, now time.Time) []ownEvent {
	k := 0
	for k < len(events) && now.Sub(events[k].at) > ownKept {
		k++
	}
	return events[k:]
}
