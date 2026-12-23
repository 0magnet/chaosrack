// Package harmony hears which notes sound and draws them where related notes
// are neighbors: on a torus, and as chords a sphere remembers.
package harmony

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/acoustics"
)

// Classes is how many notes an octave has.
const Classes = 12

const (
	noteSpan  = 20.0 // dB under the loudest note one still counts
	quietFrom = -66.0
	quietTo   = -50.0 // dBFS between which a note fades in
	riseTime  = 0.03  // seconds a note takes to come up
	fallTime  = 0.22  // and to go
	proofTime = 0.05  // seconds a note sounds before it counts: a strike is every note at first
	soundOn   = 0.45  // the level a note counts as sounding from
	soundOff  = 0.25  // and until
	doubtTime = 0.2   // the same for one where an overtone of another would be
	chordHold = 0.12  // seconds a set of notes stands before it is a chord
)

// KeyCount is how many keys a Listener tells apart.
const KeyCount = acoustics.NoteOctaves * Classes

// Listener follows the notes of a signal, less those that are only another
// note's overtones.
type Listener struct {
	analyzer *acoustics.NoteAnalyzer
	levels   []float64
	peaks    []int
	heard    [KeyCount]float64 // what is heard of each key now
	silent   float64           // seconds since a sample came

	// Level is how much each note of the octave sounds, C first, 0 to 1.
	Level [Classes]float64
	// Keys is the same with the octaves told apart, from the key
	// acoustics.NoteLow up.
	Keys [KeyCount]float64
	// Lowest is the lowest note sounding, by its place in the octave, or -1.
	Lowest int
	// LowestKey is the same note as a MIDI key, or -1.
	LowestKey int

	proven  [Classes]float64 // how long each has sounded
	on      [Classes]bool
	pending [Classes]bool
	held    float64 // how long pending has stood
	chord   [Classes]bool

	keys keysPressed
}

// NewListener is a Listener that has heard nothing.
func NewListener() *Listener {
	return &Listener{levels: make([]float64, acoustics.NoteBins), Lowest: -1, LowestKey: -1, keys: keysPressed{since: keysRing}}
}

// Hear takes the next samples of the signal, rate a second.
func (l *Listener) Hear(x []float32, rate int) {
	if len(x) == 0 {
		return
	}
	if l.analyzer == nil || l.analyzer.Rate() != rate {
		l.analyzer = acoustics.NewNoteAnalyzer(rate)
	}
	l.silent = 0
	l.analyzer.Push(x)
}

// Advance moves the levels on dt seconds, and reports whether a new chord,
// one note or more, has just settled (Chord).
func (l *Listener) Advance(dt float64) bool {
	if dt <= 0 {
		return false
	}
	l.heard = [KeyCount]float64{}
	var target [Classes]float64
	var doubt [Classes]bool
	lowest := -1
	if l.silent += dt; l.analyzer != nil && l.silent < 0.25 {
		l.analyzer.Levels(l.levels)
		target, doubt, lowest = l.notes()
	}
	fresh := l.keysTake(dt, &target, &doubt, &lowest)
	if lowest >= 0 {
		l.Lowest, l.LowestKey = lowest%Classes, acoustics.NoteLow+lowest
	}
	rise, fall := 1-math.Exp(-dt/riseTime), 1-math.Exp(-dt/fallTime)
	sounding := false
	for k, to := range l.heard {
		if c := k % Classes; target[c] == 0 || l.proven[c]+dt < proofTime || doubt[c] && l.proven[c]+dt < doubtTime {
			to = 0
		}
		ease := fall
		if to > l.Keys[k] {
			ease = rise
		}
		l.Keys[k] += (to - l.Keys[k]) * ease
		if l.Keys[k] < 1e-3 {
			l.Keys[k] = 0
		}
	}
	for c, to := range target {
		if to == 0 {
			l.proven[c] = 0
		} else if l.proven[c] += dt; l.proven[c] < proofTime || doubt[c] && l.proven[c] < doubtTime {
			to = 0
		}
		k := fall
		if to > l.Level[c] {
			k = rise
		}
		l.Level[c] += (to - l.Level[c]) * k
		if l.Level[c] < 1e-3 {
			l.Level[c] = 0
		}
		if l.on[c] {
			l.on[c] = l.Level[c] > soundOff
		} else {
			l.on[c] = l.Level[c] > soundOn
		}
		sounding = sounding || l.on[c]
	}
	if chord, keyed := l.keysChord(fresh); keyed {
		return chord
	}
	if l.on != l.pending {
		l.pending, l.held = l.on, 0
		return false
	}
	l.held += dt
	if !sounding {
		if l.held > chordHold {
			l.chord = [Classes]bool{} // so the same chord struck again is a new one
			l.Lowest, l.LowestKey = -1, -1
		}
		return false
	}
	if l.held < chordHold || l.chord == l.on {
		return false
	}
	l.chord = l.on
	return true
}

// Chord is the notes of the last chord that settled, none in silence.
func (l *Listener) Chord() [Classes]bool { return l.chord }

// notes is each note's level now, 0 to 1, whether it may be only a strike's
// overtone, and the lowest one, counted from acoustics.NoteLow.
func (l *Listener) notes() (out [Classes]float64, doubt [Classes]bool, lowest int) {
	lowest = -1
	loudest := acoustics.NoteFloorDB
	for _, db := range l.levels {
		loudest = max(loudest, db)
	}
	there := min(max((loudest-quietFrom)/(quietTo-quietFrom), 0), 1)
	if there == 0 {
		return out, doubt, lowest
	}
	l.peaks = acoustics.NotePeaks(l.peaks[:0], l.levels, noteSpan, acoustics.NoteBins)
	for k, i := range l.peaks {
		over, louder := l.overtone(i, l.peaks[:k])
		if over && !louder {
			continue
		}
		c := int(math.Round(float64(i)/acoustics.NoteSteps)) % Classes
		share := min(max((l.levels[i]-loudest)/noteSpan+1, 0), 1)
		// Half way down in dB is still a note played.
		v := there * min(share*2, 1)
		if k := int(math.Round(float64(i) / acoustics.NoteSteps)); k < KeyCount {
			l.heard[k] = max(l.heard[k], v)
		}
		if v > out[c] {
			doubt[c] = louder && (doubt[c] || out[c] == 0)
			out[c] = v
		}
		if lowest < 0 && share > 0.5 {
			lowest = int(math.Round(float64(i) / acoustics.NoteSteps))
		}
	}
	return out, doubt, lowest
}

// overtone reports whether level i is where the 2nd to 8th harmonic of one of
// the notes under it falls, and whether it is as loud as every one of those,
// which an overtone is only while a string is being struck.
func (l *Listener) overtone(i int, under []int) (over, louder bool) {
	louder = true
	for _, j := range under {
		for h := 2; h <= 8; h++ {
			if d := i - j - int(math.Round(Classes*acoustics.NoteSteps*math.Log2(float64(h)))); d >= -1 && d <= 1 {
				over = true
				louder = louder && l.levels[i] > l.levels[j]-2
			}
		}
	}
	return over, over && louder
}
