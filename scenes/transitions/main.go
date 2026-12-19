// Command transitions is a scene that shows every transition a scene can
// ask for, one at a time: a 48 second loop at 120 BPM in eight parts of
// three bars, each a different attractor in its own colors, each coming in
// its own way.
//
//  1. Lorenz, by a cut
//  2. Thomas, by a dissolve
//  3. Aizawa, by a fade through black
//  4. Halvorsen, by a fade through amber
//  5. Clifford, out of a zoom through Halvorsen
//  6. Rössler, by a wipe from the left
//  7. Dadras, by a wipe on the diagonal
//  8. Thomas again, by a wipe from the top, and then a morph halfway
//     through: its b glides from the knot of 0.19 to the labyrinth of 0.11
//     on one model, started by a cue
//
// Every change is asked for a beat early and waits for the bar (Beats: 4),
// so each one lands on a downbeat. A crash marks each, and a noise riser
// leads into the two fades and the zoom.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o transitions.wasm .
//	chaosrack render --scene transitions.wasm -o transitions.mp4
//	chaosrack serve --scene transitions.wasm
package main

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenekit/synth"
)

const bpm, barsPerPart, parts = 120, 3, 8

// beatsPerPart is how long each part lasts.
const beatsPerPart = barsPerPart * 4

// loopBeats is the whole loop.
const loopBeats = beatsPerPart * parts

// part is one stop on the tour: its model and settings, its three hues, how
// it comes in, and the root of its chord.
type part struct {
	model string
	set   map[string]any
	hues  [3]float64
	in    scenekit.Transition
	root  string
	minor bool
}

var tour = [parts]part{
	{"lorenz", map[string]any{"lorenz-r": 28}, [3]float64{200, 230, 260},
		scenekit.Transition{Kind: scenekit.TransitionCut}, "a2", true},
	{"thomas", map[string]any{"thomas-b": 0.16}, [3]float64{140, 170, 200},
		scenekit.Transition{Kind: scenekit.TransitionDissolve, Seconds: 2}, "f2", false},
	{"aizawa", map[string]any{}, [3]float64{280, 310, 340},
		scenekit.Transition{Kind: scenekit.TransitionFade, Seconds: 2}, "c3", false},
	{"halvorsen", map[string]any{"halvorsen-a": 1.4}, [3]float64{20, 38, 55},
		scenekit.Transition{Kind: scenekit.TransitionFade, Seconds: 2, Color: "#ffb347"}, "g2", false},
	{"clifford", map[string]any{"clifford-a": -1.4, "clifford-b": 1.6, "clifford-c": 1, "clifford-d": 0.7, "density-sw": 0, "gradient-source": 1}, [3]float64{330, 0, 30},
		scenekit.Transition{Kind: scenekit.TransitionZoom, Seconds: 1.5, Zoom: 5}, "d2", true},
	{"rossler", map[string]any{"rossler-c": 5.7}, [3]float64{90, 120, 150},
		scenekit.Transition{Kind: scenekit.TransitionWipe, Seconds: 1.5}, "bb2", false},
	{"dadras", map[string]any{}, [3]float64{180, 205, 45},
		scenekit.Transition{Kind: scenekit.TransitionWipe, Seconds: 1.5, Angle: math.Pi / 4}, "e2", true},
	{"thomas", map[string]any{}, [3]float64{260, 300, 20},
		scenekit.Transition{Kind: scenekit.TransitionWipe, Seconds: 1.5, Angle: math.Pi / 2}, "e2", false},
}

// lastPartMorphAt is the beat of the last part its morph is cued on.
const lastPartMorphAt = 6

var song = &synth.Song{
	BPM: bpm, Beats: loopBeats,
	Parts: []*synth.Part{
		{Name: "kick", Patch: synth.Kick(), Notes: everyBar("X.......X.......", 36)},
		{Name: "hats", Patch: synth.Hat(), Notes: everyBar("..x...x...x...x.", 72)},
		{Name: "bass", Patch: synth.Bass(), Notes: bassLine()},
		{Name: "pad", Patch: synth.Pad(), Voices: 8, Notes: chordNotes()},
		{Name: "crash", Patch: crash(), Voices: 2, Notes: crashes()},
		{Name: "riser", Patch: riser(), Voices: 2, Notes: risers()},
	},
	Delay:  synth.Delay{Beats: 0.75, Feedback: 0.3, Mix: 0.18},
	Reverb: synth.Reverb{Size: 0.7, Mix: 0.3},
	Gain:   0.32,
}

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Audio: song.Audio(48000)})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Transitions",
		Credit:      "chaosrack examples",
		Description: "Every transition a scene can ask for, one per part: cut, dissolve, fade through black, fade through amber, zoom, three wipes and a morph, each landing on the bar.",
		Categories:  []string{"loop", "synth", "demo"},
		LoopSeconds: loopBeats * 60 / bpm,
		BPM:         bpm,
		Synth:       true,
		Controls: []scenekit.Control{
			{Name: "slow", Label: "transitions twice as long", Type: scenekit.ControlToggle, Default: 0},
		},
	}
}

func frame(in scenekit.In) scenekit.Out {
	beat := math.Mod(in.Phase*loopBeats, loopBeats)
	// Ask for the next part a beat early: Beats holds it for the bar.
	asked := int(math.Mod(beat+1, loopBeats) / beatsPerPart)
	p := tour[asked]
	inPart := math.Mod(beat+1, beatsPerPart)
	set := map[string]any{
		"gradient-colors": 3, "gradient-source": 2, "palette-drift": 0,
		"ck-color-base-hue": p.hues[0], "ck-color-mid-hue": p.hues[1], "ck-color-top-hue": p.hues[2],
		"ck-color-base-lvl": 50, "ck-color-mid-lvl": 62, "ck-color-top-lvl": 78,
	}
	for k, v := range p.set {
		set[k] = v
	}
	t := p.in
	t.Beats = 4
	if in.Control("slow", 0) != 0 {
		t.Seconds *= 2
	}
	if asked == parts-1 {
		// The last part morphs within itself: b glides from the knot to
		// the labyrinth, on a cue rather than a change of model.
		t.Cue = "knot"
		set["thomas-b"] = 0.19
		if inPart >= lastPartMorphAt {
			t = scenekit.Transition{Kind: scenekit.TransitionMorph, Seconds: 3, Cue: "labyrinth", Beats: 4}
			set["thomas-b"] = 0.11
		}
	}
	turn := scenekit.Turn(in.Phase*parts, [3]float64{0.5, 0, 0}, [3]int{0, 1, 0})
	return scenekit.Out{
		Layers:     []scenekit.Layer{{Model: p.model, Set: set, Pose: turn}},
		FX:         &scenekit.Effects{Bloom: 0.3 + 0.6*math.Exp(-song.Since("crash")*1.5)},
		Transition: &t,
	}
}

// everyBar is pattern, a bar of sixteenths, in every bar of the loop.
func everyBar(pattern string, pitch float64) []synth.Note {
	var out []synth.Note
	for bar := range loopBeats / 4 {
		for _, n := range synth.Steps(pattern, pitch, 0.25) {
			n.At += float64(bar * 4)
			out = append(out, n)
		}
	}
	return out
}

// chordNotes holds each part's triad through the part.
func chordNotes() []synth.Note {
	var out []synth.Note
	for i, p := range tour {
		root, _ := synth.Pitch(p.root)
		third := 4.0
		if p.minor {
			third = 3
		}
		for _, iv := range []float64{12, 12 + third, 19, 24} {
			out = append(out, synth.Note{At: float64(i * beatsPerPart), Len: beatsPerPart - 0.2, Pitch: root + iv, Vel: 0.45})
		}
	}
	return out
}

// bassLine plays each part's root on the beat, an octave up on the and of
// four.
func bassLine() []synth.Note {
	var out []synth.Note
	for i, p := range tour {
		root, _ := synth.Pitch(p.root)
		for b := range beatsPerPart {
			at := float64(i*beatsPerPart + b)
			out = append(out, synth.Note{At: at, Len: 0.4, Pitch: root, Vel: 0.75})
			if b%4 == 3 {
				out = append(out, synth.Note{At: at + 0.5, Len: 0.3, Pitch: root + 12, Vel: 0.6})
			}
		}
	}
	return out
}

// crashes marks each part's downbeat.
func crashes() []synth.Note {
	var out []synth.Note
	for i := range parts {
		out = append(out, synth.Note{At: float64(i * beatsPerPart), Len: 0.1, Pitch: 60, Vel: 0.8})
	}
	return out
}

// risers lead into the parts that come by a fade or a zoom.
func risers() []synth.Note {
	var out []synth.Note
	for i, p := range tour {
		if p.in.Kind == scenekit.TransitionFade || p.in.Kind == scenekit.TransitionZoom {
			out = append(out, synth.Note{At: float64(i*beatsPerPart) - 4, Len: 4, Pitch: 60, Vel: 0.5})
		}
	}
	return out
}

// crash is a long splash of high-passed noise.
func crash() synth.Patch {
	return synth.Patch{
		Osc:    []synth.Osc{{Wave: synth.Noise, Level: 1}, {Wave: synth.Square, Level: 0.08, Semitones: 37}},
		Amp:    synth.ADSR{A: 0.001, D: 1.6, S: 0},
		Filter: synth.Filter{Mode: synth.HighPass, Cutoff: 3500, Resonance: 0.2},
		Gain:   0.45, Pan: -0.2,
	}
}

// riser is noise through a band pass that sweeps up over its note.
func riser() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Noise, Level: 1}},
		Amp:       synth.ADSR{A: 1.8, D: 0.05, S: 1, R: 0.08},
		Filter:    synth.Filter{Mode: synth.BandPass, Cutoff: 350, Resonance: 0.55, Env: 4.5},
		FilterEnv: synth.ADSR{A: 2, D: 0.05, S: 1, R: 0.05},
		Gain:      0.3,
	}
}

func main() {}
