// Package notesched plays a list of notes against an audio clock: the
// MIDI file player's transport (play, stop, loop, tempo scale, position)
// and the scheduler that hands each front end the notes due in the next
// stretch of time, with the clock time each starts at. The page asks with
// AudioContext.currentTime and a lookahead; the native rack asks with its
// sample count and the buffer it is filling, so a note lands on its sample.
//
// It imports nothing of chaosrack's: a note is a start and a length in
// seconds of the song, a channel, a key and a velocity.
package notesched

import (
	"sort"
	"strconv"
)

// Note is one note of the song, in seconds of the song as written.
type Note struct {
	Start, Dur float64
	Channel    int // 0..15; DrumChannel is the drums
	Key        int
	Velocity   int
}

// DrumChannel is General MIDI's percussion channel, channel 10 counted from
// one.
const DrumChannel = 9

// Due is a note to start: At and Dur in the clock's seconds.
type Due struct {
	At, Dur float64
	Note
}

// Transport is a song and where it is. The zero value holds no song.
type Transport struct {
	notes  []Note
	length float64

	loop    bool
	scale   float64 // tempo scale: 2 plays twice as fast
	playing bool
	origin  float64 // clock time at the song's start, this pass
	pos     float64 // where it is stopped, in song seconds
	upTo    float64 // song seconds handed out up to, this pass
	next    int     // the next note to hand out
}

// New is a transport holding notes, which end at length seconds or with
// the last note, whichever is later. It is stopped at the start, at a
// tempo scale of one.
func New(notes []Note, length float64) *Transport {
	ns := append([]Note(nil), notes...)
	sort.SliceStable(ns, func(i, j int) bool { return ns[i].Start < ns[j].Start })
	for _, n := range ns {
		length = max(length, n.Start+n.Dur)
	}
	return &Transport{notes: ns, length: length, scale: 1}
}

// Length is the song's length in seconds as written.
func (t *Transport) Length() float64 { return t.length }

// Playing reports whether it plays.
func (t *Transport) Playing() bool { return t.playing }

// Loop reports whether it starts again at its end.
func (t *Transport) Loop() bool { return t.loop }

// LoopSet has it start again at its end, or not.
func (t *Transport) LoopSet(on bool) { t.loop = on }

// Scale is the tempo scale.
func (t *Transport) Scale() float64 { return t.scale }

// Position is where the song is at clock time now, in song seconds.
func (t *Transport) Position(now float64) float64 {
	if !t.playing {
		return t.pos
	}
	return min(max((now-t.origin)*t.scale, 0), t.length)
}

// Play starts it at clock time now from where it was stopped.
func (t *Transport) Play(now float64) {
	if t.playing {
		return
	}
	if t.pos >= t.length {
		t.pos = 0
	}
	t.playing = true
	t.cue(t.pos, now)
}

// cue sets the pass so song time pos is clock time now, and hands out
// notes from pos on.
func (t *Transport) cue(pos, now float64) {
	t.origin = now - pos/t.scale
	t.upTo = pos
	t.next = sort.Search(len(t.notes), func(i int) bool { return t.notes[i].Start >= pos })
}

// Pause stops it where it is at clock time now.
func (t *Transport) Pause(now float64) {
	if !t.playing {
		return
	}
	t.pos = t.Position(now)
	t.playing = false
}

// Stop stops it and puts it back at the start.
func (t *Transport) Stop() {
	t.playing = false
	t.pos = 0
}

// Seek moves it to song time pos at clock time now.
func (t *Transport) Seek(pos, now float64) {
	pos = min(max(pos, 0), t.length)
	t.pos = pos
	if t.playing {
		t.cue(pos, now)
	}
}

// ScaleSet sets the tempo scale at clock time now, the song carrying on from
// where it is. Notes already handed out keep their times.
func (t *Transport) ScaleSet(s, now float64) {
	if s <= 0 {
		return
	}
	if !t.playing {
		t.scale = s
		return
	}
	pos := t.Position(now)
	t.scale = s
	t.origin = now - pos/s
}

// Due is every note that starts before clock time until and was not yet
// handed out, with its clock time. Past the end it starts again if it
// loops, and otherwise stops once its last note has sounded. A note whose
// time is already past (a late ask) is still handed out, to start at once.
func (t *Transport) Due(until float64) []Due {
	var out []Due
	for range 1000 { // a pass at most each time round; a tiny loop cannot hang
		if !t.playing {
			return out
		}
		end := min((until-t.origin)*t.scale, t.length)
		for t.next < len(t.notes) && t.notes[t.next].Start < end {
			n := t.notes[t.next]
			out = append(out, Due{At: t.origin + n.Start/t.scale, Dur: n.Dur / t.scale, Note: n})
			t.next++
		}
		t.upTo = max(t.upTo, end)
		if (until-t.origin)*t.scale < t.length {
			return out
		}
		// The end of the song is before until.
		if !t.loop || t.length <= 0 {
			t.playing = false
			t.pos = t.length
			return out
		}
		t.cue(0, t.origin+t.length/t.scale)
	}
	return out
}

// Clock is a song position as the Player's display shows it: minutes and
// seconds to a tenth.
func Clock(sec float64) string {
	t := int(max(sec, 0)*10 + 0.5) // tenths
	m, s := t/600, t%600
	return strconv.Itoa(m) + ":" + strconv.Itoa(s/100) + strconv.Itoa(s/10%10) + "." + strconv.Itoa(s%10)
}
