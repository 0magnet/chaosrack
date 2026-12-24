package rhythm

import (
	"math"
	"slices"
)

// The Looper's DUCK: the drums turn the rest of the sound down, or hold it
// shut and open it.
const (
	DuckID        = "tm-duck"
	DuckReleaseID = "tm-duckr"
	DuckFromID    = "tm-duckf"

	// DuckAttack is how long a hit takes to act, in seconds: at once, but
	// with no click.
	DuckAttack = 0.005
)

// DuckFroms are the drums that work it, FROM's positions in order: one of the
// voices, or all of them.
var DuckFroms = []string{"bass", "snare", "hat", "cymb", "all"}

// Duck is its settings: Amount from -1, a gate, to 1, and how long the sound
// takes to come back, or to shut again.
type Duck struct {
	Amount, Release float64
	From            string
}

// DuckDefault is nothing.
var DuckDefault = Duck{Release: 0.25, From: DuckFroms[0]}

// Hears reports whether drum voice v works it.
func (d Duck) Hears(v int) bool {
	return d.From == DuckFroms[VoiceCount] || v >= 0 && v < VoiceCount && d.From == DuckFroms[v]
}

// Tau is the time constant of a hit's fall: it is almost gone in Release.
func (d Duck) Tau() float64 { return max(d.Release, 0.01) / 3 }

// DuckGain is the gain of the rest where a hit's envelope is at e, 0 to 1.
func DuckGain(amount, e float64) float64 {
	if amount < 0 {
		return 1 + amount*(1-e)
	}
	return 1 - amount*e
}

// DuckFollower is the envelope the hits make, a sample at a time.
type DuckFollower struct {
	at   int64
	hits []int64
	e    float64
	rise int
}

// Hit is a drum wait samples from now.
func (f *DuckFollower) Hit(wait int) {
	at := f.at + int64(max(wait, 0))
	i, _ := slices.BinarySearch(f.hits, at)
	f.hits = slices.Insert(f.hits, i, at)
}

// Next is the envelope a sample on, at sr samples a second, falling with time
// constant tau.
func (f *DuckFollower) Next(sr, tau float64) float64 {
	for len(f.hits) > 0 && f.hits[0] <= f.at {
		f.hits = f.hits[1:]
		f.rise = int(DuckAttack * sr)
	}
	f.at++
	if f.rise > 0 {
		f.e += (1 - f.e) / float64(f.rise)
		f.rise--
		return f.e
	}
	f.e *= math.Exp(-1 / (tau * sr))
	return f.e
}

// DuckVoiceOf is the voice a General MIDI percussion note counts as, or -1
// for one that only "all" hears.
func DuckVoiceOf(note int) int {
	switch note {
	case 35, 36:
		return Bass
	case 37, 38, 39, 40:
		return Snare
	case 42, 44, 46:
		return Hat
	case 49, 51, 52, 53, 55, 57, 59:
		return Cymbal
	}
	return -1
}
