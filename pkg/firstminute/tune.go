package firstminute

import "github.com/0magnet/chaosrack/pkg/notesched"

// The tune: four voices, one to each axis of the figure. They come in one at
// a time, so a ring becomes a knot, go through a slow round of chords, and
// leave one at a time. In Ellis's Duodene on D every chord here is made of
// exact small ratios, so its knot closes and stands still
// (TestTuneChordsArePure).

const (
	tuneBar      = 3.8 // seconds a chord lasts
	tuneEntrance = 2.4 // seconds between the voices coming in
	tuneRoll     = 0.14
	tuneRest     = 4.0 // for the last note to die away
)

// tuneChords are the chords, bass first, as MIDI keys.
var tuneChords = [][4]int{
	{50, 57, 66, 74}, // D
	{47, 59, 66, 74}, // B minor
	{55, 59, 67, 74}, // G
	{54, 61, 66, 73}, // F sharp minor
	{47, 62, 66, 71}, // B minor
	{55, 62, 67, 71}, // G
	{57, 61, 64, 69}, // A
	{50, 57, 66, 69}, // D
	{58, 62, 65, 74}, // B flat, from the minor
	{57, 60, 65, 72}, // F over A
	{55, 62, 67, 70}, // G minor
	{54, 62, 66, 69}, // D over F sharp
	{55, 62, 67, 71}, // G
	{57, 64, 69, 73}, // A
	{50, 57, 66, 74}, // D
}

// tunePassing are notes the top voice moves to halfway through a bar, by the
// bar's number.
var tunePassing = map[int]int{1: 78, 4: 69, 7: 73, 9: 74, 12: 74}

// tuneVelocities are the voices', bass first: the top one sings.
var tuneVelocities = [4]int{74, 62, 62, 80}

// tuneStart is when chord i begins.
func tuneStart(i int) float64 {
	if i == 0 {
		return 0
	}
	return 4*tuneEntrance + tuneBar*float64(i)
}

// tuneSeconds is the length of a round.
var tuneSeconds = tuneStart(len(tuneChords)) + 3*tuneEntrance + tuneRest

func tuneNotes() []notesched.Note {
	var out []notesched.Note
	last := len(tuneChords) - 1
	for v := range 4 {
		roll := tuneRoll * float64(v)
		for i := 0; i <= last; {
			key, from := tuneChords[i][v], tuneStart(i)+roll
			if i == 0 {
				from = tuneEntrance * float64(v)
			}
			// A note the voice keeps is held on, not struck again.
			j := i + 1
			for j <= last && tuneChords[j][v] == key && !(v == 3 && tunePassing[j-1] != 0) {
				j++
			}
			to := tuneStart(j) + roll
			if j > last {
				to = tuneStart(j) + tuneEntrance*float64(3-v)
			}
			if pass := tunePassing[j-1]; v == 3 && pass != 0 {
				mid := to - tuneBar/2
				out = append(out, notesched.Note{Start: mid, Dur: to - mid, Key: pass, Velocity: tuneVelocities[v] - 8})
				to = mid
			}
			out = append(out, notesched.Note{Start: from, Dur: to - from, Key: key, Velocity: tuneVelocities[v]})
			i = j
		}
	}
	return out
}
