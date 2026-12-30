//go:build !js

package audiocap

import (
	"slices"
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
// with the page. Where that does not tell, a print of what the page plays does
// (heard).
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

	met           time.Time // when its streams were first seen
	starts, stops []ownEvent
	// changes are of streams that played before and after: something else of
	// them, or a stop and a start too short to be seen.
	changes     []ownEvent
	playing     map[uint32]bool
	start, stop ownWindow
	silentSince time.Time // when the page's audio stopped, or was first said to be
	rested      bool      // it had for ownRest as it was started
	// stopped is the stream that stopped with the page, alone.
	stopped      uint32
	stoppedKnown bool
	stopSeen     bool   // any did
	print        uint32 // the stream the last print was found in
	printKnown   bool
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
	// ownRest is how long the page's audio must have been stopped for its
	// stream to have stopped for certain.
	ownRest = 200 * time.Millisecond
	// ownNear is how long before a start a stream may have moved and still
	// have been the page's, seen early or told of late.
	ownNear = 2 * time.Second
	// A print is found in a stream that is ownAlike to it, if no other is
	// ownUnlike's worth.
	ownAlike  = 0.97
	ownUnlike = 0.9
)

// moved takes stream index starting or stopping.
func (o *ownStream) moved(index uint32, started bool, at time.Time) {
	if o.playing == nil {
		o.playing = map[uint32]bool{}
	}
	if o.index == index {
		o.still = !started
	}
	if started {
		o.playing[index] = true
		o.absent = false
		o.starts = append(o.starts, ownEvent{index, at})
		if o.known && o.index == index && !o.start.holds(at) {
			// Another page may have it now. The page says so if it is its own.
			o.known = false
		}
		return
	}
	delete(o.playing, index)
	o.stops = append(o.stops, ownEvent{index, at})
}

// found takes stream index, which played when the streams were first seen.
// When it started is not known, so not that it did with the page.
func (o *ownStream) found(index uint32) {
	o.moved(index, true, time.Time{})
}

// changed takes something else about stream index, which plays as it did.
func (o *ownStream) changed(index uint32, at time.Time) {
	o.changes = append(o.changes, ownEvent{index, at})
}

// hear takes a word of the page's.
func (o *ownStream) hear(w audiosrc.OwnWord, at time.Time) {
	switch w {
	case audiosrc.OwnIdle:
		o.stoppedAt(at)
	case audiosrc.OwnPlaying:
		o.plays = true
	case audiosrc.OwnStarting:
		o.startedAt(at)
		o.start = ownWindow{open: true, from: at.Add(-ownBefore), to: at.Add(ownWait)}
	case audiosrc.OwnStarted:
		o.startedAt(at)
		if !o.start.open {
			o.start = ownWindow{open: true, from: at.Add(-ownBefore)}
		}
		o.start.to = at.Add(ownAfter)
	case audiosrc.OwnSounding:
		// One that never stopped is still it: what started now is another's.
		if !o.start.open && (!o.known || o.still) {
			o.rested = false // a silence may not have stopped it
			o.start = ownWindow{open: true, from: at.Add(-ownSilent), to: at.Add(ownAfter)}
		}
	case audiosrc.OwnStopping:
		o.stoppedKnown, o.stopSeen = false, false
		o.stop = ownWindow{open: true, from: at.Add(-ownBefore), to: at.Add(ownWait)}
	case audiosrc.OwnStopped:
		o.stoppedAt(at)
		if !o.stop.open {
			o.stop = ownWindow{open: true, from: at.Add(-ownBefore)}
		}
		o.stop.to = at.Add(ownAfter)
	}
}

func (o *ownStream) stoppedAt(at time.Time) {
	if o.plays || o.silentSince.IsZero() {
		o.silentSince = at
	}
	o.plays, o.printKnown = false, false
}

func (o *ownStream) startedAt(at time.Time) {
	if !o.plays {
		o.rested = !o.silentSince.IsZero() && at.Sub(o.silentSince) >= ownRest
	}
	o.plays = true
}

// step decides what can be decided, with all that the streams did up to seen
// taken. A window is over once they have been looked at after its end, however
// late that is.
func (o *ownStream) step(seen time.Time) {
	if o.stop.open {
		in := o.stop.streams(o.stops)
		o.stopped, o.stoppedKnown = 0, len(in) == 1
		o.stopSeen = len(in) > 0
		if len(in) == 1 {
			o.stopped = in[0]
		}
		o.stop.open = seen.Before(o.stop.to)
	}
	if o.start.open {
		in := o.start.streams(o.starts)
		over := !seen.Before(o.start.to)
		switch {
		case len(in) == 1 && !o.start.others(o.changes, in[0]):
			// Left out at once, before the window ends: a page's first sound
			// often starts it. A second start takes it back.
			o.index, o.known, o.still = in[0], true, false
		case len(in) > 0:
			o.known = o.stoppedKnown && slices.Contains(in, o.stopped)
			o.index, o.still = o.stopped, false
		case over && !o.known && !o.stopSeen:
			o.absent = o.unheard()
		}
		o.start.open = !over
	}
	o.starts, o.stops, o.changes = lately(o.starts, seen), lately(o.stops, seen), lately(o.changes, seen)
}

// unheard reports whether no stream that plays can be the page's, which
// started its audio and none was seen to start with it: none plays, or all did
// before, while the page's audio had stopped.
func (o *ownStream) unheard() bool {
	if len(o.playing) == 0 {
		return true
	}
	if o.start.from.Add(-ownNear).Before(o.met) {
		return false // one may have started just before
	}
	near := ownWindow{open: true, from: o.start.from.Add(-ownNear), to: o.start.to.Add(ownKept)}
	return o.rested && len(near.streams(o.starts)) == 0 && len(near.streams(o.changes)) == 0
}

// heard takes how alike a print of what the page plays each stream is. The
// page's is the one that is, two prints in a row.
func (o *ownStream) heard(alike map[uint32]float64) {
	was, wasKnown := o.print, o.printKnown
	o.printKnown = false
	if o.clear() || o.start.open {
		return
	}
	for index, a := range alike {
		switch {
		case a >= ownAlike && !o.printKnown:
			o.print, o.printKnown = index, true
		case a >= ownUnlike:
			o.printKnown = false
			return
		}
	}
	if o.printKnown && wasKnown && was == o.print && o.playing[was] {
		o.index, o.known, o.still = was, true, false
	}
}

// waiting reports whether step has something to decide, and until when.
func (o *ownStream) waiting() (until time.Time, waits bool) {
	switch {
	case o.start.open && (!o.stop.open || o.start.to.Before(o.stop.to)):
		return o.start.to, true
	case o.stop.open:
		return o.stop.to, true
	}
	return time.Time{}, false
}

// leftOut is the stream to leave out, if there is one.
func (o *ownStream) leftOut() (uint32, bool) { return o.index, o.known && o.plays }

// clear reports whether it is known what is the page's: its stream, or that
// it has none because it does not play or is not heard here.
func (o *ownStream) clear() bool { return o.known || !o.plays || o.absent }

// gone takes stream index away.
func (o *ownStream) gone(index uint32) {
	delete(o.playing, index)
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
		if w.holds(e.at) && !slices.Contains(in, e.index) {
			in = append(in, e.index)
		}
	}
	return in
}

// others reports whether a stream but index has an event in the window.
func (w ownWindow) others(events []ownEvent, index uint32) bool {
	return slices.ContainsFunc(w.streams(events), func(i uint32) bool { return i != index })
}

func lately(events []ownEvent, now time.Time) []ownEvent {
	k := 0
	for k < len(events) && now.Sub(events[k].at) > ownKept {
		k++
	}
	return events[k:]
}
