package smf

import (
	"sort"
)

// Note is a note of the song, in seconds from its start.
type Note struct {
	Start, Dur float64
	Channel    int // 0..15; 9 is General MIDI's percussion
	Key        int
	Velocity   int
}

// ProgramChange is an instrument chosen on a channel.
type ProgramChange struct {
	Time    float64
	Channel int
	Program int
}

// Text is a meta event's text: a track's name, a marker, a lyric.
type Text struct {
	Time  float64
	Track int
	Type  uint8
	Text  string
}

// Song is a file as it sounds: its notes, sorted by when they start, and
// what else it says.
type Song struct {
	Notes    []Note
	Programs []ProgramChange
	Texts    []Text
	Length   float64 // seconds, to the last note's end or the last event
}

// defaultTempo is a quarter note's microseconds until the file sets one:
// 120 beats a minute (RP-001).
const defaultTempo = 500000

// tempoChange is where a tempo starts, in ticks and in seconds.
type tempoChange struct {
	tick  int64
	sec   float64
	usPer float64
}

// Clock turns a tick into seconds.
type Clock struct {
	div     Division
	changes []tempoChange
}

// Clock is f's tick-to-seconds map: the tempo changes of every track, as a
// format 1 file keeps them in its first track and a format 0 in its one.
// SMPTE time ignores them: a tick is a fixed fraction of a frame.
func (f *File) Clock() *Clock {
	c := &Clock{div: f.Division}
	if f.Division.SMPTEFrames > 0 {
		return c
	}
	var ts []tempoChange
	for _, t := range f.Tracks {
		for _, e := range t.Events {
			if e.Kind == Meta && e.MetaType == MetaTempo && len(e.Data) == 3 {
				us := int(e.Data[0])<<16 | int(e.Data[1])<<8 | int(e.Data[2])
				if us > 0 {
					ts = append(ts, tempoChange{tick: e.Tick, usPer: float64(us)})
				}
			}
		}
	}
	sort.SliceStable(ts, func(i, j int) bool { return ts[i].tick < ts[j].tick })
	c.changes = append(c.changes, tempoChange{usPer: defaultTempo})
	tpq := float64(f.Division.TicksPerQuarter)
	for _, t := range ts {
		last := c.changes[len(c.changes)-1]
		t.sec = last.sec + float64(t.tick-last.tick)*last.usPer/1e6/tpq
		if t.tick == last.tick {
			c.changes[len(c.changes)-1] = t
			continue
		}
		c.changes = append(c.changes, t)
	}
	return c
}

// Seconds is tick in seconds from the start.
func (c *Clock) Seconds(tick int64) float64 {
	if c.div.SMPTEFrames > 0 {
		fps := float64(c.div.SMPTEFrames)
		if c.div.SMPTEFrames == 29 {
			fps = 30000.0 / 1001
		}
		return float64(tick) / (fps * float64(c.div.TicksPerFrame))
	}
	i := sort.Search(len(c.changes), func(i int) bool { return c.changes[i].tick > tick }) - 1
	t := c.changes[max(i, 0)]
	return t.sec + float64(tick-t.tick)*t.usPer/1e6/float64(c.div.TicksPerQuarter)
}

// sustainPedal is the damper pedal's controller: a note let go while it is
// down sounds until it comes up.
const sustainPedal = 64

// timed is an event of any track, in seconds.
type timed struct {
	sec   float64
	track int
	first bool // sorts before the rest of its instant
	e     Event
}

// Song is f as notes in seconds: each note-on paired with the first
// note-off of its key on its channel after it (a note-on at velocity zero
// is a note-off), and a note let go while its channel's sustain pedal is
// down held until the pedal comes up or the key is struck again. A note
// never let go ends with the song.
func (f *File) Song() Song {
	clk := f.Clock()
	var all []timed
	for ti, t := range f.Tracks {
		first := offsFirst(t.Events)
		for i, e := range t.Events {
			all = append(all, timed{sec: clk.Seconds(e.Tick), track: ti, first: first[i], e: e})
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].sec != all[j].sec {
			return all[i].sec < all[j].sec
		}
		// At one instant, offs before ons, so a repeated note is struck
		// again rather than cut by its own end.
		return all[i].first && !all[j].first
	})

	var s Song
	type key struct{ ch, note int }
	open := map[key][]int{} // sounding notes' indexes, oldest first
	held := map[key][]int{} // notes let go under the pedal
	var pedal [16]bool
	end := func(i int, at float64) { s.Notes[i].Dur = max(at-s.Notes[i].Start, 0) }
	for _, t := range all {
		e := t.e
		s.Length = max(s.Length, t.sec)
		ch := int(e.Channel)
		switch {
		case e.Kind == NoteOn && e.Data2 > 0:
			k := key{ch, int(e.Data1)}
			for _, i := range held[k] {
				end(i, t.sec)
			}
			delete(held, k)
			open[k] = append(open[k], len(s.Notes))
			s.Notes = append(s.Notes, Note{Start: t.sec, Dur: -1, Channel: ch, Key: int(e.Data1), Velocity: int(e.Data2)})
		case e.Kind == NoteOff || e.Kind == NoteOn:
			k := key{ch, int(e.Data1)}
			q := open[k]
			if len(q) == 0 {
				continue
			}
			i := q[0]
			open[k] = q[1:]
			if pedal[ch] {
				held[k] = append(held[k], i)
			} else {
				end(i, t.sec)
			}
		case e.Kind == Controller && e.Data1 == sustainPedal:
			down := e.Data2 >= 64
			if pedal[ch] && !down {
				for k, is := range held {
					if k.ch != ch {
						continue
					}
					for _, i := range is {
						end(i, t.sec)
					}
					delete(held, k)
				}
			}
			pedal[ch] = down
		case e.Kind == Program:
			s.Programs = append(s.Programs, ProgramChange{Time: t.sec, Channel: ch, Program: int(e.Data1)})
		case e.Kind == Meta && e.MetaType >= MetaText && e.MetaType <= 0x0F:
			s.Texts = append(s.Texts, Text{Time: t.sec, Track: t.track, Type: e.MetaType, Text: string(e.Data)})
		}
	}
	for i := range s.Notes {
		if s.Notes[i].Dur < 0 {
			end(i, s.Length)
		}
		s.Length = max(s.Length, s.Notes[i].Start+s.Notes[i].Dur)
	}
	return s
}

// offsFirst reports which of a track's events sort before the starts at
// their instant: the note-offs, except one that ends a note struck at its
// own tick, which stays behind that note's start.
func offsFirst(events []Event) []bool {
	type key struct{ ch, note uint8 }
	first := make([]bool, len(events))
	open := map[key][]int64{} // sounding notes' ticks, oldest first
	for i, e := range events {
		k := key{e.Channel, e.Data1}
		switch {
		case e.Kind == NoteOn && e.Data2 > 0:
			open[k] = append(open[k], e.Tick)
		case e.Kind == NoteOff || e.Kind == NoteOn:
			q := open[k]
			first[i] = len(q) == 0 || q[0] < e.Tick
			if len(q) > 0 {
				open[k] = q[1:]
			}
		}
	}
	return first
}
