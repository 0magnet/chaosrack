// Package looper repeats what is played. The first layer sets the length of
// the loop, or the bars of the drums do, and each layer after it is played
// over the ones before.
//
// A layer holds notes and not recorded sound, so it has no seam to click at,
// it fits in a link, and it can be given another sound later. Every note is
// a place in the loop, and the time it sounds at is worked out from where the
// loop began and how many times it has gone round. Nothing is added up, so
// nothing drifts.
//
// The clock is the caller's, in seconds. The page passes the audio clock and
// the native rack its count of samples.
package looper

import (
	"math"
	"slices"
	"strconv"
)

const (
	// LayersMost is how many layers a loop holds.
	LayersMost = 4
	// NotesMost is how many notes a layer holds. The rest are not kept.
	NotesMost = 1000
	// LengthMost is the longest loop, in seconds. A first layer that reaches
	// it closes there.
	LengthMost = 120.0
	// LengthLeast is the shortest. A first layer closed before it is thrown
	// away, as a press by mistake.
	LengthLeast = 0.25

	// Ticks is how many places there are in a loop.
	Ticks = 1 << 16

	// earlyMost is how long before the first press a note still held counts
	// as its first note.
	earlyMost = 0.15
	// downbeatNear is how near the seam a note is the first note played
	// again, struck together with the press that closes the loop.
	downbeatNear = 0.08
	// pressLateMost is how late the press that closes a loop on a bar line may
	// be for the notes just after the line to be played, late.
	pressLateMost = 0.06
	// lateMost is how late a note may be handed out. A caller away for
	// longer goes on from where the loop is now.
	lateMost = 0.1
)

// Note is a note of a layer.
type Note struct {
	Start, Dur uint32 // in Ticks. Dur is at most a whole loop.
	Key        uint8
	Velocity   uint8
	Drum       bool

	after float64 // how far round the loop has to be before it plays
}

// Layer is one pass of playing.
type Layer struct {
	Notes []Note
	// Voice is the sound the notes are played with, in the caller's words.
	Voice string
}

// State is what the loop does.
type State int

// The states.
const (
	Empty     State = iota // no layer
	Recording              // the first layer, whose end is not known yet
	Playing                // the layers go round
	Layering               // and one more is being played over them
	Stopped                // there are layers, and they are silent
)

// Beat is where the drums are: beat Count begins at time At and lasts
// Seconds. A bar has PerBar of them and begins on a Count PerBar divides.
type Beat struct {
	At      float64
	Count   int64
	Seconds float64
	PerBar  int
}

// Due is a note to start.
type Due struct {
	At, Dur float64 // in the clock's seconds
	Layer   int
	Note    Note
}

// held is a note that is down.
type held struct {
	at    float64
	lag   float64 // what of Lag was taken off it
	layer int     // the layer it is a note of, -1 for none
	vel   uint8
}

// taken is a note of the first layer, before the loop has a length.
type taken struct {
	at, dur float64 // dur is 0 while the note is held
	key     uint8
	vel     uint8
	drum    bool
}

// Loop is the looper. The zero value is an empty one.
type Loop struct {
	// Snap is how many places of a beat notes are moved to as they play, 0
	// to leave them where they were played.
	Snap int
	// Voice answers what the notes being played sound like now, for the
	// layer they begin.
	Voice func() string
	// Lag is how far behind the clock the sound is heard. A hand plays to
	// what it hears, so what it plays over the loop or the drums belongs
	// that much earlier.
	Lag float64

	layers []Layer
	state  State

	origin float64 // when the loop first began
	length float64 // in seconds
	bars   int     // the length in bars of the drums, 0 for a loop on its own
	first  int64   // the beat of the drums it first began on
	beats  int     // to the loop
	beat   Beat
	drums  bool // beat is running now
	barred bool // the first layer began on a bar line

	sent  float64 // how many times round has been handed out
	take  []taken
	open  float64 // until when the last layer still takes notes
	down  [128]held
	edits int
}

// State is what the loop does now.
func (l *Loop) State() State { return l.state }

// Layers is how many layers there are, one being played among them.
func (l *Loop) Layers() int {
	if l.state == Recording {
		return 1
	}
	return len(l.layers)
}

// Filled adds to out the layers that hold a note, one that is still down among
// them.
func (l *Loop) Filled(out []int) []int {
	if l.state == Recording {
		if len(l.take) > 0 {
			out = append(out, 0)
		}
		return out
	}
	for i := range l.layers {
		filled := len(l.layers[i].Notes) > 0
		for k := range l.down {
			filled = filled || l.down[k].vel > 0 && l.down[k].layer == i
		}
		if filled {
			out = append(out, i)
		}
	}
	return out
}

// Taking is the layer that what is played at time now goes into, or -1.
func (l *Loop) Taking(now float64) int {
	switch {
	case l.state == Recording:
		return 0
	case l.takes(now):
		return len(l.layers) - 1
	}
	return -1
}

// Layer is layer i, or an empty one.
func (l *Loop) Layer(i int) Layer {
	if i < 0 || i >= len(l.layers) {
		return Layer{}
	}
	return l.layers[i]
}

// VoiceSet gives layer i another sound.
func (l *Loop) VoiceSet(i int, voice string) {
	if i >= 0 && i < len(l.layers) {
		l.layers[i].Voice = voice
		l.edits++
	}
}

// Edits counts the changes to the layers, for a picture or a link to tell
// whether it is still the one it was made of.
func (l *Loop) Edits() int { return l.edits }

// Length is how long the loop is, in seconds, and in bars where the drums
// set it.
func (l *Loop) Length() (seconds float64, bars int) { return l.length, l.bars }

// Beats is how many beats the loop is counted in.
func (l *Loop) Beats() int { return max(l.beats, 1) }

// Sounding reports whether the layers are heard.
func (l *Loop) Sounding() bool { return l.state == Playing || l.state == Layering }

// phase is how many times round the loop has been at time t.
func (l *Loop) phase(t float64) float64 {
	if l.length <= 0 {
		return 0
	}
	return (t - l.origin) / l.length
}

// Position is where in the loop time t is, 0 to 1. For a first layer, whose
// end is not known, it is how much of the longest loop has been used.
func (l *Loop) Position(t float64) float64 {
	switch l.state {
	case Recording:
		return min(max((t-l.origin)/LengthMost, 0), 1)
	case Playing, Layering:
		p := l.phase(t)
		return p - math.Floor(p)
	}
	return 0
}

// Drums says where the drums are. A loop made of bars follows them, their
// changes of tempo too.
func (l *Loop) Drums(b Beat) {
	if b.Seconds <= 0 || b.PerBar <= 0 {
		return
	}
	started := !l.drums
	l.beat, l.drums = b, true
	if l.bars == 0 || l.state == Empty || l.state == Recording {
		return
	}
	if started && l.Sounding() {
		// They were away. Join them at the bar nearest where the loop is.
		into := l.phase(b.At) * float64(l.beats)
		l.first = l.barLine(float64(b.Count) - into)
		l.follow()
		l.sent = l.phase(b.At)
	}
	l.follow()
}

// DrumsStopped says they are silent, or start again from their top. The loop
// goes on at the length it has.
func (l *Loop) DrumsStopped() { l.drums = false }

// follow puts the loop on the drums' beats.
func (l *Loop) follow() {
	l.length = float64(l.beats) * l.beat.Seconds
	l.origin = l.beat.At - float64(l.beat.Count-l.first)*l.beat.Seconds
}

// barLine is the beat of the bar line nearest a beat.
func (l *Loop) barLine(beat float64) int64 {
	per := float64(l.beat.PerBar)
	return int64(math.Round(beat/per) * per)
}

// barNearest is the beat of the bar line nearest time t.
func (l *Loop) barNearest(t float64) int64 {
	return l.barLine(float64(l.beat.Count) + (t-l.beat.At)/l.beat.Seconds)
}

// Press is the main press at time now: record, play, record the next layer.
func (l *Loop) Press(now float64) {
	switch l.state {
	case Empty:
		l.record(now)
	case Recording:
		l.close(now)
	case Playing:
		l.layer(now)
	case Layering:
		l.layerEnd(now)
	case Stopped:
		l.play(now)
	}
}

// record begins the first layer.
func (l *Loop) record(now float64) {
	l.state, l.origin, l.length, l.bars, l.take = Recording, now, 0, 0, l.take[:0]
	l.barred = l.drums
	if l.drums {
		l.first = l.barNearest(now - l.Lag)
		l.origin = l.beat.At + float64(l.first-l.beat.Count)*l.beat.Seconds
	}
	for k := range l.down {
		h := &l.down[k]
		h.layer = -1
		if h.vel > 0 && now-h.at <= earlyMost {
			h.layer = 0
			if l.barred {
				h.at, h.lag = h.at-l.Lag, l.Lag
			}
			l.take = append(l.take, taken{at: h.at, key: uint8(k), vel: h.vel})
		}
	}
}

// close ends the first layer and plays it. With the drums running the loop
// ends on the bar line nearest the press, and goes on taking notes up to it.
func (l *Loop) close(now float64) {
	free := !l.drums || !l.barred
	length := now - l.origin
	if !free {
		length -= l.Lag
	}
	if free && length < LengthLeast || len(l.take) == 0 {
		l.Clear()
		return
	}
	if free {
		// Whole microseconds, which is how a link has it.
		l.length = math.Round(length*1e6) / 1e6
		l.beats = beatsGuess(l.length)
	} else {
		bar := l.beat.Seconds * float64(l.beat.PerBar)
		most := max(int(LengthMost/bar), 1)
		l.bars = min(max(int(math.Round(length/bar)), 1), most)
		l.beats = l.bars * l.beat.PerBar
		l.follow()
	}
	voice := ""
	if l.Voice != nil {
		voice = l.Voice()
	}
	if l.layers == nil {
		l.layers = make([]Layer, 0, LayersMost)
	}
	l.layers = append(l.layers[:0], Layer{Voice: voice})
	l.state = Playing
	l.open = l.origin + l.length
	for _, t := range l.take {
		at := t.at
		if free {
			at = max(at, l.origin)
		}
		if at >= l.open {
			continue
		}
		if t.dur == 0 && !t.drum {
			// Still held. It goes in when it is let go.
			l.down[t.key].at, l.down[t.key].layer = at, 0
			continue
		}
		l.add(0, at, t.dur, t.key, t.vel, t.drum)
	}
	l.take = l.take[:0]
	// A press a little after the bar line still plays what is on the line.
	l.sent = l.phase(now - pressLateMost)
	if free {
		l.sent = 1
	}
	l.edits++
}

// beatsGuess is how many beats a loop of a length is taken to be, for SNAP:
// the power of two that puts a beat nearest half a second.
func beatsGuess(length float64) int {
	return 1 << max(int(math.Round(math.Log2(length/0.55))), 0)
}

// layer begins a layer over the others.
func (l *Loop) layer(now float64) {
	if len(l.layers) >= LayersMost {
		return
	}
	i := len(l.layers)
	voice := ""
	if l.Voice != nil {
		voice = l.Voice()
	}
	l.layers = append(l.layers, Layer{Voice: voice})
	l.state, l.open = Layering, math.Inf(1)
	for k := range l.down {
		h := &l.down[k]
		h.layer = -1
		if h.vel > 0 && now-h.at <= earlyMost {
			h.layer, h.at, h.lag = i, h.at-l.Lag, l.Lag
		}
	}
	l.edits++
}

// layerEnd ends the layer being played. One without a note is taken away.
func (l *Loop) layerEnd(now float64) {
	i := len(l.layers) - 1
	l.state, l.open = Playing, now
	pending := false
	for k := range l.down {
		pending = pending || l.down[k].vel > 0 && l.down[k].layer == i
	}
	if len(l.layers[i].Notes) == 0 && !pending {
		l.layers = l.layers[:i]
	}
	l.edits++
}

// play plays the layers from the top, with the drums' bars where they run.
func (l *Loop) play(now float64) {
	l.state, l.origin, l.open, l.sent = Playing, now, now, 0
	if l.bars > 0 && l.drums {
		l.first = l.barNearest(now - l.Lag)
		l.follow()
		l.sent = l.phase(now)
	}
	for i := range l.layers {
		for n := range l.layers[i].Notes {
			l.layers[i].Notes[n].after = math.Inf(-1)
		}
	}
}

// Stop ends whatever is being recorded and silences the layers, which stay.
func (l *Loop) Stop(now float64) {
	switch l.state {
	case Recording:
		l.close(now)
	case Layering:
		l.layerEnd(now)
	}
	for k := range l.down {
		if h := &l.down[k]; h.vel > 0 && h.layer >= 0 && l.length > 0 {
			l.finish(k, now-h.lag)

		}
	}
	if len(l.layers) == 0 {
		l.Clear()
		return
	}
	l.state = Stopped
}

// Undo takes away the last layer, or the one being recorded.
func (l *Loop) Undo() {
	if l.state == Recording || len(l.layers) <= 1 {
		l.Clear()
		return
	}
	i := len(l.layers) - 1
	l.layers = l.layers[:i]
	for k := range l.down {
		if l.down[k].layer == i {
			l.down[k].layer = -1
		}
	}
	if l.state == Layering {
		l.state = Playing
	}
	l.open = math.Inf(-1)
	l.edits++
}

// Clear takes every layer away.
func (l *Loop) Clear() {
	l.layers, l.take = l.layers[:0], l.take[:0]
	l.state, l.length, l.bars, l.beats = Empty, 0, 0, 0
	for k := range l.down {
		l.down[k].layer = -1
	}
	l.edits++
}

// lagged is what of Lag to take off what a hand plays now. A first layer with
// no drums is played to nothing.
func (l *Loop) lagged() float64 {
	if l.state == Recording && l.barred || l.Sounding() {
		return l.Lag
	}
	return 0
}

// Strike is key pressed at time at.
func (l *Loop) Strike(key, velocity int, at float64) {
	if key < 0 || key > 127 {
		return
	}
	if l.down[key].vel > 0 {
		l.Release(key, at)
	}
	h := held{at: at, vel: velocityByte(velocity), layer: -1}
	if l.state == Recording || l.takes(at) {
		h.lag = l.lagged()
		h.at -= h.lag
	}
	switch {
	case l.state == Recording:
		h.layer = 0
		if len(l.take) < NotesMost {
			l.take = append(l.take, taken{at: h.at, key: uint8(key), vel: h.vel})
		}
	case l.takes(at):
		h.layer = len(l.layers) - 1
	}
	l.down[key] = h
}

// takes reports whether a note at time at is one of the last layer.
func (l *Loop) takes(at float64) bool { return l.Sounding() && len(l.layers) > 0 && at < l.open }

// Release is key let go at time at, by the hand or by the pedal after it.
func (l *Loop) Release(key int, at float64) {
	if key < 0 || key > 127 || l.down[key].vel == 0 {
		return
	}
	at -= l.down[key].lag
	if l.state != Recording {
		l.finish(key, at)
		return
	}
	for i := len(l.take) - 1; i >= 0; i-- {
		if t := &l.take[i]; int(t.key) == key && !t.drum && t.dur == 0 {
			t.dur = max(at-t.at, 1e-3)
			break
		}
	}
	l.down[key] = held{layer: -1}
}

// finish puts the held note key in its layer, ending at time at.
func (l *Loop) finish(key int, at float64) {
	h := l.down[key]
	l.down[key] = held{layer: -1}
	if h.layer >= 0 && h.layer < len(l.layers) {
		l.add(h.layer, h.at, at-h.at, uint8(key), h.vel, false) //nolint:gosec // an index of l.down
		l.edits++
	}
}

// Pass is a note whose end is known as it is struck, one of a song's or of
// an arpeggio's.
func (l *Loop) Pass(key, velocity int, at, dur float64) {
	l.pass(key, velocity, at, max(dur, 1e-3), false)
}

// Hit is a drum, struck by a hand or by a song.
func (l *Loop) Hit(key, velocity int, at float64, hand bool) {
	if hand {
		at -= l.lagged()
	}
	l.pass(key, velocity, at, 0, true)
}

func (l *Loop) pass(key, velocity int, at, dur float64, drum bool) {
	if key < 0 || key > 127 {
		return
	}
	switch {
	case l.state == Recording:
		if len(l.take) < NotesMost {
			l.take = append(l.take, taken{at: at, dur: dur, key: uint8(key), vel: velocityByte(velocity), drum: drum})
		}
	case l.takes(at):
		l.add(len(l.layers)-1, at, dur, uint8(key), velocityByte(velocity), drum)
		l.edits++
	}
}

func velocityByte(v int) uint8 { return uint8(min(max(v, 1), 127)) }

// add puts a note struck at time at in layer i.
func (l *Loop) add(i int, at, dur float64, key, vel uint8, drum bool) {
	notes := &l.layers[i].Notes
	if len(*notes) >= NotesMost {
		return
	}
	turns := l.phase(at)
	start := uint32(math.Round((turns-math.Floor(turns))*Ticks)) % Ticks
	n := Note{
		Start: start, Dur: uint32(min(max(math.Round(dur/l.length*Ticks), 1), Ticks)),
		Key: key, Velocity: vel, Drum: drum,
		// Heard as it was played, so not again before the next time round.
		after: turns + 0.5,
	}
	near := uint32(min(downbeatNear/l.length, 0.1) * Ticks)
	if i == 0 && l.state == Playing && start > Ticks-near {
		for _, o := range *notes {
			if o.Key == key && o.Drum == drum && o.Start < near {
				return
			}
		}
	}
	*notes = append(*notes, n)
}

// start is where in the loop n plays, 0 to 1, moved to the beat by SNAP.
func (l *Loop) start(n Note) float64 {
	p := float64(n.Start) / Ticks
	if l.Snap <= 0 || l.beats <= 0 {
		return p
	}
	places := float64(l.beats * l.Snap)
	p = math.Round(p*places) / places
	return p - math.Floor(p)
}

// Due hands out the notes that start before time until, each once, in the
// order they start. now is the time it is asked at.
func (l *Loop) Due(now, until float64, out []Due) []Due {
	if l.state == Recording {
		if now-l.origin >= LengthMost {
			l.close(l.origin + LengthMost)
		}
		return out
	}
	if !l.Sounding() || l.length <= 0 {
		return out
	}
	from, to := max(l.sent, l.phase(now-lateMost)), l.phase(until)
	if to <= from {
		return out
	}
	l.sent = to
	begin := len(out)
	for i := range l.layers {
		for _, n := range l.layers[i].Notes {
			p := l.start(n)
			for k := math.Ceil(from - p); k+p < to; k++ {
				if k+p < n.after {
					continue
				}
				out = append(out, Due{
					At: l.origin + (k+p)*l.length, Dur: float64(n.Dur) / Ticks * l.length, Layer: i, Note: n,
				})
			}
		}
	}
	slices.SortStableFunc(out[begin:], func(a, b Due) int {
		switch {
		case a.At < b.At:
			return -1
		case a.At > b.At:
			return 1
		}
		return 0
	})
	return out
}

// Status is what the display says.
func (l *Loop) Status() string {
	switch l.state {
	case Recording:
		return "rec 1"
	case Playing:
		if len(l.layers) >= LayersMost {
			return "full"
		}
		return "play " + strconv.Itoa(len(l.layers))
	case Layering:
		return "rec " + strconv.Itoa(len(l.layers))
	case Stopped:
		return "stopped"
	}
	return "empty"
}

// Cell is what a layer holds in one stretch of the loop.
type Cell uint8

// The cells.
const (
	CellNone   Cell = iota
	CellHeld        // a note goes on through it
	CellStruck      // a note or a drum starts in it
)

// Cells is layer i's picture, the loop cut in len(out) stretches.
func (l *Loop) Cells(i int, out []Cell) {
	clear(out)
	w := len(out)
	for _, n := range l.Layer(i).Notes {
		at := int(l.start(n) * float64(w))
		for k := range min(int(uint64(n.Dur)*uint64(w)/Ticks), w-1) { //nolint:gosec // w at most
			if c := &out[(at+k+1)%w]; *c == CellNone {
				*c = CellHeld
			}
		}
		out[at%w] = CellStruck
	}
}

// LagMost is the most of the speakers' lag that is taken off, in seconds. A
// longer one is a buffer nobody plays to.
const LagMost = 0.3

// PerBar is how many beats a bar has of drums that go round every steps
// sixteenths and are counted in beats to the bar.
func PerBar(steps, beats int) int {
	const sixteenths = 4
	if beats > 0 && steps%(beats*sixteenths) == 0 {
		return beats
	}
	return max(steps/sixteenths, 1)
}
