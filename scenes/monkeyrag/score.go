package main

import (
	_ "embed"
	"maps"
	"math"
	"sort"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/smf"
)

//go:embed maple.mid
var maple []byte

// fileBPM is the tempo the file is written at.
const fileBPM = 120

// score is the rag at the scene's tempo after a run up to it.
var score = func() []scenekit.KeyNote {
	file, err := smf.Parse(maple)
	if err != nil {
		panic(err)
	}
	notes := runUp()
	for _, n := range file.Song().Notes {
		at, long := n.Start*fileBPM/60, n.Dur*fileBPM/60
		notes = append(notes, scenekit.KeyNote{Midi: n.Key, Vel: velocity(at, n.Channel == 0), At: seconds(at), Len: long * 60 / bpm})
	}
	// The last chord is let ring.
	for i := range notes {
		if notes[i].At > seconds(ragBeats-0.75) {
			notes[i].Len = 2.6
		}
	}
	return notes
}()

// tune is the right hand's notes, by beat.
var tune = func() (notes []struct{ at, pitch float64 }) {
	for _, n := range score {
		if n.Midi < 62 {
			continue
		}
		notes = append(notes, struct{ at, pitch float64 }{n.At*bpm/60 - lead, float64(n.Midi%12) / 12})
	}
	return notes
}()

// tuneAt is where the tune stands in the octave at a beat, 0 to 1, gliding from
// note to note, and how much of the last note's stroke is left.
func tuneAt(beat float64) (pitch, struck float64) {
	i := sort.Search(len(tune), func(i int) bool { return tune[i].at > beat }) - 1
	if i < 0 {
		return 0, 0
	}
	since := beat - tune[i].at
	pitch = tune[i].pitch
	if i > 0 {
		pitch = scenekit.Lerp(tune[i-1].pitch, pitch, scenekit.Ease(since/0.2))
	}
	return pitch, math.Exp(-since / 0.3)
}

// velocity is how hard a note at a beat is struck: the file has every one
// alike. The tune is over the bass, the first beat of a bar leans, and a strain
// is softer the first time round.
func velocity(beat float64, tune bool) int {
	v := 74.0
	if tune {
		v = 100
	}
	if in := beat - 2*float64(int(beat/2)); in < 0.05 {
		v += 8
	}
	switch {
	case beat < 32, beat >= 64 && beat < 96, beat >= 160 && beat < 192:
		v -= 10
	case beat >= 256:
		v += 6
	}
	return int(v)
}

// runUp is a few notes while the knobs turn: up the chord that wants the rag's
// first, E flat seven.
func runUp() (notes []scenekit.KeyNote) {
	for i, key := range []int{39, 51, 55, 58, 61, 63, 67, 70, 73, 75, 79, 82, 85, 87} {
		beat := -lead + 1.5 + 0.375*float64(i)
		notes = append(notes, scenekit.KeyNote{Midi: key, Vel: 40 + 4*i, At: seconds(beat), Len: 1.4})
	}
	return notes
}

// voice is what the synth is from a beat on: a preset and the knobs it is
// turned to from there.
type voice struct {
	from   float64
	preset string
	knobs  map[string]any
}

// The piano has fewer overtones and a shorter ring than its preset, so that a
// page plays the rag's thick chords without gaps.
var piano = map[string]any{"syn-part": 8, "syn-dec": 1.6, "syn-chor": 0.2, "syn-verb": 0.14, "keys-lvl": 64}

// voices are the rag's, by its strains of 32 beats: A A B B A C C D D. They
// stray further from the piano up to the trio's repeat, and come back.
var voices = []voice{
	{-lead - 1, "piano", piano},
	{40, "piano", map[string]any{"syn-part": 8, "syn-dec": 1.6, "syn-chor": 0.7, "syn-crat": 1.6, "syn-verb": 0.2, "syn-inhm": 9, "keys-lvl": 70}},
	{48, "hpschd", map[string]any{"syn-verb": 0.16, "syn-chor": 0.2, "keys-lvl": 33}},
	{64, "epiano", map[string]any{"syn-verb": 0.2, "syn-chor": 0.35, "keys-lvl": 88}},
	{80, "epiano", map[string]any{"syn-verb": 0.24, "syn-rato": 3.5, "syn-indx": 2, "syn-pan": 0.6, "syn-prat": 0.7, "keys-lvl": 68}},
	{96, "organ", map[string]any{"syn-verb": 0.14, "syn-chor": 0.5, "keys-lvl": 92}},
	{112, "organ", map[string]any{"syn-verb": 0.14, "syn-lfod": 0.35, "syn-lfor": 6, "syn-lfot": "level", "syn-driv": 0.25, "keys-lvl": 100}},
	{128, "sqr", map[string]any{"syn-sus": 0.25, "syn-dec": 0.35, "syn-rel": 0.06, "syn-verb": 0.08, "syn-pan": 0.35, "keys-lvl": 85}},
	{144, "hpschd", map[string]any{"syn-verb": 0.14, "syn-echo": 0.25, "syn-enot": "8d", "keys-lvl": 33}},
	{160, "tri", map[string]any{"syn-verb": 0.3, "syn-chor": 0.5, "syn-rel": 0.3, "keys-lvl": 66}},
	{176, "epiano", map[string]any{"syn-verb": 0.35, "syn-rato": 7, "syn-indx": 1.4, "syn-rel": 0.8, "keys-lvl": 54}},
	{192, "saw", map[string]any{"syn-verb": 0.16, "syn-brgt": 9, "syn-dark": 2, "syn-fdec": 0.25, "syn-reso": 4, "syn-sus": 0.5, "syn-dec": 0.6, "keys-lvl": 70}},
	{200, "tri", map[string]any{"syn-fold": 0.55, "syn-sus": 0.4, "syn-dec": 0.5, "syn-verb": 0.16, "keys-lvl": 100}},
	{208, "saw", map[string]any{"syn-vowl": 0.7, "syn-lfod": 0.25, "syn-lfor": 5, "syn-verb": 0.25, "syn-sus": 0.8, "keys-lvl": 80}},
	{224, "sqr", map[string]any{"syn-sus": 0.15, "syn-dec": 0.2, "syn-rel": 0.05, "syn-echo": 0.3, "syn-enot": "8", "syn-pan": 0.5, "keys-lvl": 100}},
	{232, "saw", map[string]any{"syn-det2": 9, "syn-wav2": 0.6, "syn-brgt": 14, "syn-dark": 4, "syn-verb": 0.16, "syn-sus": 0.6, "keys-lvl": 70}},
	{240, "epiano", map[string]any{"syn-driv": 0.5, "syn-lfod": 0.3, "syn-lfor": 5.5, "syn-lfot": "level", "syn-verb": 0.18, "keys-lvl": 92}},
	{256, "hpschd", map[string]any{"syn-verb": 0.16, "syn-chor": 0.3, "keys-lvl": 30}},
	{264, "epiano", map[string]any{"syn-verb": 0.2, "syn-chor": 0.3, "keys-lvl": 65}},
	{272, "piano", piano},
}

// plain is every knob the voices turn as the piano's preset has it.
var plain = map[string]any{
	"syn-part": 12, "syn-dec": 3.2, "syn-inhm": 2.5, "syn-sus": 0, "syn-rel": 0.25, "syn-rato": 1, "syn-indx": 2.6,
	"syn-chor": 0, "syn-crat": 0.4, "syn-pan": 0, "syn-prat": 0.1, "syn-verb": 0, "syn-echo": 0, "syn-enot": "free",
	"syn-brgt": 48, "syn-dark": 48, "syn-fdec": 0.5, "syn-reso": 0.7, "syn-wav2": 0, "syn-det2": 7,
	"syn-lfod": 0, "syn-lfor": 5, "syn-lfot": "pitch", "syn-driv": 0, "syn-fold": 0, "syn-vowl": 0,
}

// opened are the knobs as voice v's preset leaves them.
func (v voice) opened() map[string]any {
	set := maps.Clone(plain)
	p, _ := keysynth.PresetByName(v.preset)
	for id, x := range p.Set {
		if _, turned := set[id]; turned {
			set[id] = x
		}
	}
	return set
}

// ahead is how long before its first note a voice is chosen, in beats, and
// settles how long after that its knobs are: a preset turns every one.
const (
	ahead   = 0.2
	settles = 0.14
)

func voiceAt(beat float64, set map[string]any) {
	i := 0
	for i+1 < len(voices) && beat >= voices[i+1].from-ahead {
		i++
	}
	set["syn-preset"] = voices[i].preset
	maps.Copy(set, voices[i].opened())
	// The level is the new voice's at once, or the old one's if that is lower.
	level := voices[i].knobs["keys-lvl"].(int)
	set["keys-lvl"] = min(level, voices[max(i-1, 0)].knobs["keys-lvl"].(int))
	if beat >= voices[i].from-ahead+settles {
		maps.Copy(set, voices[i].knobs)
	}
}
