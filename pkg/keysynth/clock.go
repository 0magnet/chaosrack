package keysynth

import "math"

// ClockFree is a NOTE selector's first position, "" in the settings: the device keeps a rate of
// its own.
const ClockFree = "free"

// LFONotes and EchoNotes are the positions of the LFO's and the echo's NOTE,
// in order: bars, then the parts of a whole note, d a dotted one and t a
// triplet.
var (
	LFONotes  = []string{ClockFree, "4bar", "2bar", "bar", "2", "4", "8", "8t", "16"}
	EchoNotes = []string{ClockFree, "4", "8d", "8", "8t", "16"}
)

var clockNoteBeats = map[string]float64{"2": 2, "4": 1, "8d": 0.75, "8": 0.5, "8t": 1.0 / 3, "16": 0.25}

var clockNoteBars = map[string]float64{"4bar": 4, "2bar": 2, "bar": 1}

// Clock is where the rack's one clock, the Matrix's, is: its tempo, the beats
// to its bar, and while it runs the beats since the top of its loop.
type Clock struct {
	BPM     float64
	PerBar  int
	Beats   float64
	Running bool
}

// noteBeats is a NOTE position's length in beats, 0 for free.
func (c Clock) noteBeats(note string) float64 {
	return clockNoteBeats[note] + clockNoteBars[note]*float64(max(c.PerBar, 1))
}

// Follows reports whether the LFO keeps the clock's time.
func (l LFO) Follows() bool { return l.Note != "" }

// Hertz is how fast the LFO goes: RATE, or its NOTE at the clock's tempo.
func (l LFO) Hertz(c Clock) float64 {
	if n := c.noteBeats(l.Note); n > 0 && c.BPM > 0 {
		return c.BPM / 60 / n
	}
	return l.Rate
}

// Late is how far, in cycles from -0.5 to 0.5, an LFO at phase is behind
// where the clock has it.
func (l LFO) Late(c Clock, phase float64) float64 {
	n := c.noteBeats(l.Note)
	if n <= 0 || !c.Running {
		return 0
	}
	d := c.Beats/n - phase
	return d - math.Round(d)
}

// CatchUp is how much of late an LFO at hz makes good in seconds: gently, so
// that what it moves has no step in it.
func CatchUp(late, hz, seconds float64) float64 {
	most := max(hz/2, 0.5) * seconds
	return min(max(late, -most), most)
}

// On is the room with its echo at its NOTE of the clock's tempo.
func (r Room) On(c Clock) Room {
	if n := clockNoteBeats[r.Note]; n > 0 && c.BPM > 0 {
		r.Time = min(60/c.BPM*n, EchoSecondsMost)
	}
	return r
}

// ClockNoteOf is a NOTE selector's position as the settings hold it.
func ClockNoteOf(position string) string {
	if position == ClockFree {
		return ""
	}
	return position
}
