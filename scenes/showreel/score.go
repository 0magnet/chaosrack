package main

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit/synth"
)

// The song of the middle part. A minor, F, C and G go round, a bar each, G
// giving way to E before the end, and A major at last.

// chord is a bar's harmony: the bass's root and the notes over it.
type chord struct {
	root float64
	tone []float64
}

var (
	chordAm = chord{33, []float64{57, 60, 64, 69}}
	chordF  = chord{29, []float64{57, 60, 65, 69}}
	chordC  = chord{36, []float64{55, 60, 64, 67}}
	chordG  = chord{31, []float64{55, 59, 62, 67}}
	chordE  = chord{28, []float64{56, 59, 64, 68}}
)

// chordOf is bar's chord.
func chordOf(bar int) chord {
	if bar == barPeak+3 || bar == barJewels-1 {
		return chordE
	}
	return [4]chord{chordAm, chordF, chordC, chordG}[bar%4]
}

// tune is the melody over each chord, in eighths, and tuneE the one over E.
var tune = [4]string{
	"a4 . c5 . e5 - d5 c5",
	"a4 . c5 . f5 - e5 d5",
	"e5 . g5 . c6 - b5 g5",
	"d5 . g5 . b5 - a5 g5",
}

const tuneE = "e5 . g#5 . b5 - d6 b5"

var song = &synth.Song{
	BPM: bpm,
	Parts: []*synth.Part{
		{Name: "kick", Patch: kickPatch(), Voices: 2, Notes: kicks()},
		{Name: "clap", Patch: clapPatch(), Voices: 3, Notes: claps()},
		{Name: "hat", Patch: synth.Hat(), Voices: 3, Notes: hats()},
		{Name: "crash", Patch: crashPatch(), Voices: 3, Notes: crashes()},
		{Name: "rise", Patch: risePatch(), Voices: 2, Notes: rises()},
		{Name: "bass", Patch: bassPatch(), Voices: 2, Notes: basses()},
		{Name: "solo", Patch: soloPatch(), Voices: 2, Notes: solos()},
		{Name: "pad", Patch: padPatch(), Voices: 10, Notes: pads()},
		{Name: "glass", Patch: glassPatch(), Voices: 6, Notes: glasses()},
		{Name: "pluck", Patch: pluckPatch(), Voices: 10, Notes: plucks()},
		{Name: "tune", Patch: tunePatch(), Voices: 4, Notes: tunes()},
		{Name: "rumble", Patch: rumblePatch(), Voices: 2, Notes: rumbles()},
	},
	Delay:  synth.Delay{Beats: 0.75, Feedback: 0.3, Mix: 0.14},
	Reverb: synth.Reverb{Size: 0.55, Mix: 0.16},
	Gain:   0.62,
}

// each calls play for the bars from from up to to, with the bar's first beat.
func each(from, to int, play func(bar int, at float64)) {
	for bar := from; bar < to; bar++ {
		play(bar, float64(bar*4))
	}
}

func kicks() (out []synth.Note) {
	hit := func(at, vel float64) { out = append(out, synth.Note{At: at, Len: 0.9, Pitch: 33, Vel: vel}) }
	for _, part := range [][2]int{{barDrop, barTakens}, {barJewels, barName}} {
		each(part[0], part[1], func(bar int, at float64) {
			for i := range 4 {
				hit(at+float64(i), 1)
			}
			if bar%4 == 3 {
				hit(at+3.5, 0.7)
			}
		})
	}
	each(barHarmony, barSphere, func(_ int, at float64) {
		hit(at, 0.9)
		hit(at+2, 0.9)
	})
	return out
}

func claps() (out []synth.Note) {
	hit := func(at, vel float64) { out = append(out, synth.Note{At: at, Len: 0.2, Pitch: 60, Vel: vel}) }
	for _, part := range [][2]int{{barDrop, barTakens}, {barHarmony, barSpiral}, {barJewels, barName}} {
		each(part[0], part[1], func(_ int, at float64) {
			hit(at+1, 0.8)
			hit(at+3, 0.8)
		})
	}
	// Rolls into the new parts.
	for _, bar := range []int{barPeak} {
		for i := range 8 {
			hit(float64(bar*4)-1+float64(i)/8, 0.15+0.07*float64(i))
		}
	}
	return out
}

func hats() (out []synth.Note) {
	hit := func(at, vel float64) { out = append(out, synth.Note{At: at, Len: 0.1, Pitch: 90, Vel: vel}) }
	play := func(bar int, at float64) {
		for i := range 4 {
			hit(at+float64(i)+0.5, 0.6)
			if bar < barTakens {
				hit(at+float64(i)+0.25, 0.2)
				hit(at+float64(i)+0.75, 0.3)
			}
		}
	}
	each(barDrop, barTakens, play)
	each(barHarmony, barSphere, play)
	each(barJewels, barName-1, func(bar int, at float64) {
		for i := range 16 {
			hit(at+float64(i)/4, [4]float64{0.2, 0.25, 0.65, 0.3}[i%4])
		}
	})
	return out
}

// crashes mark the parts.
func crashes() (out []synth.Note) {
	for bar, vel := range map[int]float64{barDrop: 1, barDrop + 4: 0.5, barTakens: 0.12, barHarmony: 0.4, barSpiral: 0.4, barJewels: 0.9, barPeak: 1, barName: 0.4, barBreath: 0.5} {
		out = append(out, synth.Note{At: float64(bar * 4), Len: 0.3, Pitch: 60, Vel: vel})
	}
	return out
}

// rises swell into the parts.
func rises() []synth.Note {
	return []synth.Note{
		{At: barPeak*4 - 3, Len: 2.9, Pitch: 64, Vel: 0.8},
		{At: barName*4 - 4, Len: 3.9, Pitch: 62, Vel: 1},
	}
}

func basses() (out []synth.Note) {
	// In sixteenths, how long and how many octaves up.
	hook := []struct{ at, len, up float64 }{{0, 2, 0}, {3, 1, 0}, {4, 1, 1}, {6, 2, 0}, {9, 1, 0}, {10, 2, 1}, {12, 1, 0}, {14, 2, 1}}
	play := func(bar int, at float64) {
		root := chordOf(bar).root
		for _, h := range hook {
			out = append(out, synth.Note{At: at + h.at/4, Len: h.len / 4 * 0.92, Pitch: root + 12*h.up, Vel: 0.85})
		}
	}
	each(barDrop, barTakens, play)
	each(barJewels, barName-1, play)
	// Under the chords and the spiral it only holds the root.
	each(barHarmony, barSphere, func(bar int, at float64) {
		out = append(out, synth.Note{At: at, Len: 3.8, Pitch: chordOf(bar).root + 12, Vel: 0.55})
	})
	return out
}

// solos are the two bars the bass has to itself: a pure tone in a slow line up
// the chord, so that its own figure can be read.
func solos() (out []synth.Note) {
	each(barTakens, barHarmony, func(bar int, at float64) {
		root := chordOf(bar).root + 12
		for i, up := range []float64{0, 12, 7, 12} {
			out = append(out, synth.Note{At: at + float64(i), Len: 0.9, Pitch: root + up, Vel: 1})
		}
	})
	return out
}

func pads() (out []synth.Note) {
	hold := func(at, length, vel float64, tones ...float64) {
		for _, p := range tones {
			out = append(out, synth.Note{At: at, Len: length, Pitch: p, Vel: vel})
		}
	}
	each(barDrop, barTakens, func(bar int, at float64) { hold(at, 3.9, 0.45, chordOf(bar).tone...) })
	each(barJewels, barName-1, func(bar int, at float64) { hold(at, 3.9, 0.5, chordOf(bar).tone...) })
	// The breath: A major, wide.
	hold(barBreath*4, 15, 0.75, 45, 52, 57, 61, 64, 69)
	hold(barBreath*4+8, 7, 0.4, 73, 76)
	return out
}

// glasses are the sphere's two bars: a held root and fifth of pure tones, and
// one over them that moves three times. All are in whole-number ratios, so that
// what the sphere winds is a steady line. Nothing else plays there, and no note
// changes with the cut between the bars.
func glasses() (out []synth.Note) {
	root := chordOf(barSphere).root + 12
	tone := func(at, length, ratio, vel float64) {
		out = append(out, synth.Note{At: barSphere*4 + at, Len: length, Pitch: root + 12*math.Log2(ratio), Vel: vel})
	}
	tone(0, 7.95, 1, 0.8)
	tone(0, 7.95, 1.5, 0.6)
	tone(0, 2.97, 2, 0.8)
	tone(3, 2.97, 4, 0.8)
	tone(6, 1.95, 3, 0.8)
	return out
}

func plucks() (out []synth.Note) {
	play := func(at, length, pitch, vel float64) {
		out = append(out, synth.Note{At: at, Len: length, Pitch: pitch, Vel: vel})
	}
	run := func(step, vel, up float64) func(int, float64) {
		return func(bar int, at float64) {
			t := chordOf(bar).tone
			order := [8]float64{t[0], t[1], t[2], t[3], t[1] + 12, t[3], t[2], t[1]}
			for i := range int(4 / step) {
				play(at+float64(i)*step, step*0.9, order[i%8]+up, vel*(1-0.25*float64(i%2)))
			}
		}
	}
	each(barDrop, barTakens, run(0.25, 0.4, 0))
	each(barHarmony, barSpiral, func(bar int, at float64) {
		// The chords by themselves, on the beats and just before them.
		for _, on := range []float64{0, 1.5, 2, 3} {
			for _, p := range chordOf(bar).tone {
				play(at+on, 0.45, p, 0.55)
			}
		}
	})
	each(barSpiral, barSphere, run(0.25, 0.8, 12))
	// The last beat falls away, or its echo shakes the sphere's first line.
	for i := range out {
		if n := &out[i]; n.At >= barSphere*4-1 && n.At < barSphere*4 {
			n.Vel *= 0.25
		}
	}
	each(barJewels, barName-1, run(0.25, 0.5, 12))
	// The grid closes: one note for each halving.
	for i, p := range []float64{88, 83, 80, 76} {
		play(float64(barName*4-4+i), 0.9, p, 1)
		play(float64(barName*4-4+i), 0.9, p-12, 0.8)
	}
	return out
}

func tunes() (out []synth.Note) {
	sing := func(from, to int, up, vel float64) {
		each(from, to, func(bar int, at float64) {
			line := tune[bar%4]
			if chordOf(bar).root == chordE.root {
				line = tuneE
			}
			for _, n := range synth.Melody(line, 0.5) {
				out = append(out, synth.Note{At: at + n.At, Len: n.Len, Pitch: n.Pitch + up, Vel: vel})
			}
		})
	}
	sing(barDrop+4, barTakens, 0, 0.7)
	// The last bar of the peak is the grid closing.
	sing(barJewels, barName-1, 0, 0.8)
	sing(barPeak, barName-1, 12, 0.35)
	return out
}

// rumbles are the rack coming up from below and settling.
func rumbles() []synth.Note {
	return []synth.Note{{At: rackReady, Len: rackUp - rackReady, Pitch: 33, Vel: 0.5}}
}

func kickPatch() synth.Patch {
	p := synth.Kick()
	p.Amp.D, p.Gain = 0.24, 0.8
	return p
}

func clapPatch() synth.Patch {
	return synth.Patch{
		Osc:    []synth.Osc{{Wave: synth.Noise, Level: 1}},
		Amp:    synth.ADSR{A: 0.002, D: 0.16, S: 0},
		Filter: synth.Filter{Mode: synth.BandPass, Cutoff: 1500, Resonance: 0.45},
		Gain:   1.1, Pan: -0.1,
	}
}

func crashPatch() synth.Patch {
	return synth.Patch{
		Osc:    []synth.Osc{{Wave: synth.Noise, Level: 1}},
		Amp:    synth.ADSR{A: 0.003, D: 1.6, S: 0},
		Filter: synth.Filter{Mode: synth.HighPass, Cutoff: 4500, Resonance: 0.1},
		Gain:   0.22, Pan: 0.2,
	}
}

// risePatch is noise that opens as it swells.
func risePatch() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Noise, Level: 1}},
		Amp:       synth.ADSR{A: 1.7, D: 0.1, S: 1, R: 0.05},
		Filter:    synth.Filter{Mode: synth.BandPass, Cutoff: 500, Resonance: 0.5, Env: 3.5},
		FilterEnv: synth.ADSR{A: 1.8, D: 0.1, S: 1, R: 0.1},
		Gain:      0.35,
	}
}

// bassPatch has overtones enough to be heard on a phone.
func bassPatch() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Saw, Level: 0.6}, {Wave: synth.Sine, Level: 0.6}, {Wave: synth.Square, Level: 0.2, Semitones: 12}},
		Amp:       synth.ADSR{A: 0.004, D: 0.25, S: 0.65, R: 0.06},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 260, Resonance: 0.45, Env: 2.6, KeyTrack: 0.4},
		FilterEnv: synth.ADSR{A: 0.002, D: 0.2, S: 0.15, R: 0.1},
		Gain:      0.85,
	}
}

// soloPatch is a round tone: a sine, its octave and its twelfth.
func soloPatch() synth.Patch {
	return synth.Patch{
		Osc:  []synth.Osc{{Wave: synth.Sine, Level: 0.7}, {Wave: synth.Sine, Level: 0.3, Semitones: 12}, {Wave: synth.Sine, Level: 0.2, Semitones: 19.02}},
		Amp:  synth.ADSR{A: 0.01, D: 0.3, S: 0.8, R: 0.05},
		Gain: 0.62,
	}
}

func padPatch() synth.Patch {
	return synth.Patch{
		Osc: []synth.Osc{
			{Wave: synth.Saw, Level: 0.25, Semitones: -0.07},
			{Wave: synth.Saw, Level: 0.25, Semitones: 0.07},
			{Wave: synth.Triangle, Level: 0.45},
		},
		Amp:       synth.ADSR{A: 0.12, D: 0.8, S: 0.8, R: 0.7},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 900, Resonance: 0.1, Env: 0.8, KeyTrack: 0.3},
		FilterEnv: synth.ADSR{A: 0.3, D: 1.2, S: 0.5, R: 0.7},
		Gain:      0.3,
	}
}

// glassPatch is a held sine with a little of its octave.
func glassPatch() synth.Patch {
	return synth.Patch{
		Osc:  []synth.Osc{{Wave: synth.Sine, Level: 0.7}, {Wave: synth.Sine, Level: 0.25, Semitones: 12}},
		Amp:  synth.ADSR{A: 0.12, D: 0.1, S: 0.95, R: 0.15},
		Gain: 0.36,
	}
}

func pluckPatch() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Triangle, Level: 0.6}, {Wave: synth.Saw, Level: 0.25, Semitones: 0.05}},
		Amp:       synth.ADSR{A: 0.003, D: 0.32, S: 0, R: 0.15},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 900, Resonance: 0.3, Env: 2.2, KeyTrack: 0.7},
		FilterEnv: synth.ADSR{A: 0.001, D: 0.16, S: 0},
		Gain:      0.55, Pan: 0.25,
	}
}

func tunePatch() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Saw, Level: 0.35, Semitones: 0.06}, {Wave: synth.Saw, Level: 0.35, Semitones: -0.06}, {Wave: synth.Sine, Level: 0.4}},
		Amp:       synth.ADSR{A: 0.008, D: 0.3, S: 0.65, R: 0.18},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 1500, Resonance: 0.2, Env: 1.2, KeyTrack: 0.8},
		FilterEnv: synth.ADSR{A: 0.01, D: 0.3, S: 0.3, R: 0.2},
		Gain:      0.6, Pan: -0.1,
	}
}

// rumblePatch swells as the panel comes up and stops as it settles.
func rumblePatch() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Noise, Level: 0.7}, {Wave: synth.Saw, Level: 0.3}},
		Amp:       synth.ADSR{A: 1.6, D: 0.1, S: 1, R: 0.12},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 90, Resonance: 0.2, Env: 2},
		FilterEnv: synth.ADSR{A: 1.7, D: 0.1, S: 1, R: 0.1},
		Gain:      0.35,
	}
}
