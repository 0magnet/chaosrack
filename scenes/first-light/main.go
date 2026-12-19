// Command first-light is a scene: a 64 second loop from night to dawn and
// back, with its own score. Thomas' cyclically symmetric attractor is the
// sky. Its one parameter b is the time of day: a single lone loop at night
// (b 0.165, a window of order inside the chaos), woven into a knot before
// dawn (0.155), then the dense labyrinth of b 0.08 when the music turns
// from E minor to E major and the sun comes up. At dusk order comes back
// as the pinwheel of another window, b 0.12. Bells brighten the glow, the
// pad's swell lengthens the trails, and the colors move from night blue
// through ember to gold and back.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o first-light.wasm .
//	chaosrack render --scene first-light.wasm -o first-light.mp4
//	chaosrack serve --scene first-light.wasm
package main

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenekit/synth"
)

const bpm, bars = 60, 16

// loopSeconds is the whole day: 16 bars of 4 beats at 60 BPM.
const loopSeconds = bars * 4 * 60 / bpm

// The day's four parts, four bars each, as the score and the sky share them.
const (
	night = iota
	predawn
	dawn
	dusk
)

// harmony is a chord for each bar, low to high: E minor through the night,
// the turn to E major at dawn, and back down through C and B to E minor.
var harmony = [bars][]string{
	{"e2", "b2", "e3", "g3", "b3"}, {"e2", "b2", "e3", "g3", "b3"},
	{"c2", "g2", "e3", "g3", "b3"}, {"c2", "g2", "e3", "g3", "b3"},
	{"a1", "e2", "g3", "b3", "c4"}, {"g1", "d2", "e3", "g3", "b3"},
	{"c2", "g2", "e3", "g3", "b3"}, {"b1", "f#2", "d#3", "f#3", "a3"},
	{"e2", "b2", "e3", "g#3", "b3"}, {"a1", "e2", "e3", "a3", "c#4"},
	{"c#2", "g#2", "e3", "g#3", "b3"}, {"b1", "f#2", "d#3", "f#3", "b3"},
	{"c2", "g2", "e3", "g3", "b3"}, {"a1", "e2", "e3", "a3", "c4"},
	{"b1", "f#2", "e3", "f#3", "b3"}, {"b1", "f#2", "d#3", "f#3", "a3"},
}

// bells is the melody over the chords, in beats: none in the first two
// bars, sparse before dawn, singing at dawn, falling away at dusk.
var bells = `
. . . . . . . . . . . . . . . .
. . . . b5 . . . . . . . g5 . . .
. . . . e5 . . . . . . . . . . .
. . . . c5 . . . b4 . . . . . f#5 .
e5 . . . g#5 . . b5 . . . e6 . . .
c#6 . . . b5 . . a5 . . . g#5 . . .
g#5 . . . e5 . . f#5 . . . g#5 . b5 .
. . . . f#5 . . . d#5 . . . b4 . . .
`

var song = &synth.Song{
	BPM: bpm, Beats: bars * 4,
	Parts: []*synth.Part{
		{Name: "pad", Patch: warmPad(), Voices: 10, Notes: chordNotes()},
		{Name: "sub", Patch: subBass(), Voices: 2, Notes: rootNotes()},
		{Name: "bell", Patch: bell(), Voices: 6, Notes: synth.Melody(bells, 0.5)},
		{Name: "arp", Patch: softPluck(), Voices: 6, Notes: arpeggio()},
		{Name: "heart", Patch: heartbeat(), Voices: 2, Notes: heartbeats()},
	},
	Delay:  synth.Delay{Beats: 0.75, Feedback: 0.42, Mix: 0.28},
	Reverb: synth.Reverb{Size: 0.85, Mix: 0.42},
	Gain:   0.55,
}

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Audio: song.Audio(48000)})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "First Light",
		Credit:      "chaosrack examples",
		Description: "Night to dawn and back in 64 seconds. Thomas' b is the time of day: a lone loop at night, a labyrinth when E minor turns to E major at sunrise.",
		Categories:  []string{"loop", "synth", "ambient"},
		LoopSeconds: loopSeconds,
		BPM:         bpm,
		Synth:       true,
		Controls: []scenekit.Control{
			{Name: "glow", Label: "how much the bells light the sky", Type: scenekit.ControlSlider, Default: 0.7, Min: 0, Max: 1},
			{Name: "sky", Label: "colors of the day", Type: scenekit.ControlChoice, Options: []string{"dawn", "aurora", "ember"}},
			{Name: "heart", Label: "heartbeat at dawn", Type: scenekit.ControlToggle, Default: 1},
		},
	}
}

// bAt is Thomas' b at beat of the loop: the sky. It ends where it starts,
// so the loop closes.
func bAt(beat float64) float64 {
	return scenekit.Keys(beat,
		scenekit.Key{At: 0, V: 0.165},
		scenekit.Key{At: 10, V: 0.165},
		scenekit.Key{At: 24, V: 0.156},
		scenekit.Key{At: 30, V: 0.15},
		scenekit.Key{At: 32, V: 0.13, Curve: scenekit.CurveRamp},
		scenekit.Key{At: 36, V: 0.08},
		scenekit.Key{At: 46, V: 0.085},
		scenekit.Key{At: 51, V: 0.12},
		scenekit.Key{At: 57, V: 0.12},
		scenekit.Key{At: 62, V: 0.165},
		scenekit.Key{At: 64, V: 0.165},
	)
}

// sky is three hues, low, middle and high, for each part of the day, in
// each palette the sky control picks.
var skies = [3][4][3]float64{
	// dawn: night blue, violet before dawn, ember and gold, dusk rose
	{{225, 250, 200}, {265, 300, 220}, {12, 35, 52}, {320, 345, 280}},
	// aurora: deep teal, green curtains, white-gold, violet
	{{200, 170, 230}, {150, 120, 190}, {90, 55, 170}, {280, 230, 190}},
	// ember: coal, red, orange, wine
	{{350, 10, 330}, {5, 20, 340}, {25, 45, 60}, {340, 0, 300}},
}

// hue is h1 to h2 by f the short way round the circle.
func hue(h1, h2, f float64) float64 {
	d := math.Mod(h2-h1+540, 360) - 180
	return math.Mod(h1+d*f+360, 360)
}

func frame(in scenekit.In) scenekit.Out {
	song.Parts[4].Mute = in.Control("heart", 1) == 0
	beat := in.Phase * bars * 4
	part := int(beat/16) % 4
	f := scenekit.Ease(math.Mod(beat, 16) / 16)
	sky := skies[int(in.Control("sky", 0))%len(skies)]
	from, to := sky[part], sky[(part+1)%4]
	// Light: how far into the day. It rises through dawn and falls at dusk.
	light := scenekit.Keys(beat,
		scenekit.Key{At: 0, V: 0.1}, scenekit.Key{At: 24, V: 0.25},
		scenekit.Key{At: 32, V: 0.55, Curve: scenekit.CurveRamp},
		scenekit.Key{At: 36, V: 1}, scenekit.Key{At: 48, V: 0.9},
		scenekit.Key{At: 60, V: 0.2}, scenekit.Key{At: 64, V: 0.1})
	// A bell lights the sky and the light fades over a second and a half.
	ring := math.Exp(-song.Since("bell")/1.5) * song.Level("bell")
	glow := in.Control("glow", 0.7)
	pad := song.Level("pad")
	// Two slow turns a loop around Y, and a gentle nod in X that also
	// closes: the sky is watched, not spun.
	pose := scenekit.Turn(in.Phase, [3]float64{0.45 + 0.25*scenekit.Sine(in.Phase, 1), 0, 0.1}, [3]int{0, 2, 0})
	lvl := 30 + 35*light
	return scenekit.Out{
		Layers: []scenekit.Layer{{
			Model: "thomas",
			Set: map[string]any{
				"thomas-b":          bAt(beat),
				"gradient-source":   3,
				"gradient-colors":   3,
				"ck-color-base-hue": hue(from[0], to[0], f),
				"ck-color-mid-hue":  hue(from[1], to[1], f),
				"ck-color-top-hue":  hue(from[2], to[2], f),
				"ck-color-base-lvl": lvl * 0.6,
				"ck-color-mid-lvl":  lvl,
				"ck-color-top-lvl":  math.Min(95, lvl+20),
			},
			Pose: pose,
		}},
		FX: &scenekit.Effects{
			Feedback: 0.55 + 0.3*pad*light,
			Zoom:     1.004,
			Turn:     0.002 * scenekit.Sine(in.Phase, 1),
			Bloom:    0.15 + 0.5*light + 0.9*glow*ring,
		},
	}
}

// warmPad is a slow, wide pad: detuned saws and a sub triangle through a
// gentle low pass that breathes open with each chord.
func warmPad() synth.Patch {
	return synth.Patch{
		Osc: []synth.Osc{
			{Wave: synth.Saw, Level: 0.22, Semitones: -0.08},
			{Wave: synth.Saw, Level: 0.22, Semitones: 0.08},
			{Wave: synth.Triangle, Level: 0.35, Semitones: -12},
			{Wave: synth.Sine, Level: 0.2, Semitones: 12},
		},
		Amp:       synth.ADSR{A: 2.2, D: 1.5, S: 0.8, R: 2.8},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 650, Resonance: 0.15, Env: 1.3, KeyTrack: 0.3},
		FilterEnv: synth.ADSR{A: 2.5, D: 2, S: 0.4, R: 2},
		Gain:      0.38,
	}
}

// subBass is a round sine an octave under the root.
func subBass() synth.Patch {
	return synth.Patch{
		Osc:  []synth.Osc{{Wave: synth.Sine, Level: 1}, {Wave: synth.Triangle, Level: 0.15, Semitones: 12}},
		Amp:  synth.ADSR{A: 0.4, D: 1.2, S: 0.75, R: 1.5},
		Gain: 0.55,
	}
}

// bell is struck sines at inharmonic ratios, a tubular bell's octave and a
// half and its high partial, ringing for seconds.
func bell() synth.Patch {
	return synth.Patch{
		Osc: []synth.Osc{
			{Wave: synth.Sine, Level: 0.7},
			{Wave: synth.Sine, Level: 0.3, Semitones: 19.02},
			{Wave: synth.Sine, Level: 0.12, Semitones: 27.86},
			{Wave: synth.Triangle, Level: 0.08, Semitones: 12},
		},
		Amp:  synth.ADSR{A: 0.002, D: 2.6, S: 0, R: 2},
		Gain: 0.42, Pan: 0.25,
	}
}

// softPluck is a muted pluck for the arpeggio, darker than synth.Pluck.
func softPluck() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Triangle, Level: 0.6}, {Wave: synth.Saw, Level: 0.2, Semitones: 12.05}},
		Amp:       synth.ADSR{A: 0.004, D: 0.5, S: 0, R: 0.3},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 700, Resonance: 0.35, Env: 2.5, KeyTrack: 0.8},
		FilterEnv: synth.ADSR{A: 0.002, D: 0.25, S: 0},
		Gain:      0.32, Pan: -0.3,
	}
}

// heartbeat is a soft low thump, lub then dub.
func heartbeat() synth.Patch {
	return synth.Patch{
		Osc:   []synth.Osc{{Wave: synth.Sine, Level: 1}},
		Amp:   synth.ADSR{A: 0.002, D: 0.28, S: 0},
		Sweep: 12, SweepTime: 0.08, Gain: 0.75,
	}
}

// chordNotes holds each bar's chord for the bar, the top voices softer.
func chordNotes() []synth.Note {
	var out []synth.Note
	for bar, chord := range harmony {
		for i, name := range chord {
			if i < 2 {
				continue // the sub and the arpeggio carry the low notes
			}
			p, _ := synth.Pitch(name)
			out = append(out, synth.Note{At: float64(bar * 4), Len: 3.9, Pitch: p, Vel: 0.55 - 0.05*float64(i-2)})
		}
	}
	return out
}

// rootNotes is each bar's root, held.
func rootNotes() []synth.Note {
	var out []synth.Note
	for bar, chord := range harmony {
		p, _ := synth.Pitch(chord[0])
		out = append(out, synth.Note{At: float64(bar * 4), Len: 3.8, Pitch: p, Vel: 0.8})
	}
	return out
}

// arpeggio climbs each chord in eighths from the second bar before dawn to
// the end of dusk, louder at dawn.
func arpeggio() []synth.Note {
	var out []synth.Note
	for bar := 6; bar < bars-1; bar++ {
		chord := harmony[bar]
		vel := 0.35
		if bar/4 == dawn {
			vel = 0.6
		}
		order := []int{1, 2, 3, 4, 3, 2, 3, 4}
		for i, k := range order {
			p, _ := synth.Pitch(chord[k])
			out = append(out, synth.Note{At: float64(bar*4) + float64(i)*0.5, Len: 0.45, Pitch: p + 12, Vel: vel})
		}
	}
	return out
}

// heartbeats beat twice a bar, lub dub, through the dawn.
func heartbeats() []synth.Note {
	var out []synth.Note
	for beat := 32.0; beat < 48; beat += 2 {
		out = append(out,
			synth.Note{At: beat, Len: 0.2, Pitch: 33, Vel: 0.7},
			synth.Note{At: beat + 0.35, Len: 0.2, Pitch: 33, Vel: 0.45})
	}
	return out
}

func main() {}
