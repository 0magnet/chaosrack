// Command nightdrive is a scene that plays its own music: an 8 bar loop at
// 120 BPM from pkg/scenekit/synth, with the visuals moved by the notes
// themselves. Lorenz pumps on the kick, Aizawa swells with the pad, and the
// turn is locked to the bar. Build and draw it with
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o nightdrive.wasm .
//	chaosrack render --scene nightdrive.wasm -o nightdrive.mp4
//	chaosrack render --scene nightdrive.wasm --control palette=ice --control hats=0 -o ice.mp4
package main

import (
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenekit/synth"
)

const bpm, bars = 120, 8

var song = &synth.Song{
	BPM: bpm, Beats: bars * 4,
	Parts: []*synth.Part{
		{Name: "kick", Patch: synth.Kick(), Notes: repeat(synth.Steps("X...x...X...x...", 36, 0.25), 4, bars)},
		{Name: "snare", Patch: synth.Snare(), Notes: repeat(synth.Steps("....X.......X...", 50, 0.25), 4, bars)},
		{Name: "hats", Patch: synth.Hat(), Notes: repeat(synth.Steps("x.x.x.xxx.x.x.xX", 70, 0.25), 4, bars)},
		{Name: "bass", Patch: synth.Bass(), Notes: repeat(synth.Melody(
			"a1 . a2 a1 . a1 a2 . f1 . f2 f1 . f1 f2 . c2 . c3 c2 . c2 c3 . g1 . g2 g1 . g1 g2 .", 0.25), 16, bars/4)},
		{Name: "pad", Patch: synth.Pad(), Voices: 6, Notes: chords(
			[][]string{{"a3", "c4", "e4"}, {"f3", "a3", "c4"}, {"c3", "e3", "g3"}, {"g3", "b3", "d4"}}, 4, bars)},
		{Name: "pluck", Patch: synth.Pluck(), Notes: repeat(synth.Melody(
			"a4 e5 c5 e5 a4 e5 c5 e5 f4 c5 a4 c5 f4 c5 a4 c5 c5 g5 e5 g5 c5 g5 e5 g5 g4 d5 b4 d5 g4 d5 b4 d5", 0.5), 16, bars/4)},
	},
	Delay:  synth.Delay{Beats: 0.75, Feedback: 0.35, Mix: 0.25},
	Reverb: synth.Reverb{Size: 0.6, Mix: 0.3},
}

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Audio: song.Audio(48000)})

// palettes are the base hues the palette control picks between.
var palettes = []float64{290, 190, 20}

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Night Drive",
		Credit:      "chaosrack examples",
		License:     "MIT",
		Description: "An 8 bar loop that plays its own music. Lorenz pumps on the kick and Aizawa swells with the pad.",
		Categories:  []string{"loop", "synth"},
		LoopSeconds: bars * 4 * 60 / bpm,
		BPM:         bpm,
		Synth:       true,
		Controls: []scenekit.Control{
			{Name: "drive", Label: "how hard the kick pumps", Type: scenekit.ControlSlider, Default: 0.6, Min: 0, Max: 1},
			{Name: "hats", Label: "hi-hats", Type: scenekit.ControlToggle, Default: 1},
			{Name: "palette", Type: scenekit.ControlChoice, Options: []string{"violet", "ice", "ember"}},
		},
	}
}

func frame(in scenekit.In) scenekit.Out {
	song.Parts[2].Mute = in.Control("hats", 1) == 0
	drive := in.Control("drive", 0.6)
	kick := song.Level("kick")
	pad := song.Level("pad")
	hue := palettes[int(in.Control("palette", 0))]
	// A whole turn every two bars: the loop is four of them, so it closes.
	turn := scenekit.Turn(in.Beat.Of(8), [3]float64{0.6, 0, 0}, [3]int{0, 1, 0})
	return scenekit.Out{Layers: []scenekit.Layer{
		{
			Model: "lorenz",
			Set:   map[string]any{"lorenz-r": 28 + 10*drive*kick, "ck-color-base-hue": hue},
			Pose:  turn,
			Fade:  0.5 * drive * (1 - kick),
		},
		{
			Model: "aizawa",
			Set:   map[string]any{"ck-color-base-hue": hue + 60},
			Pose:  &[3]float64{0.3, -turn[1], 0},
			Fade:  1 - pad,
			Blend: scenekit.BlendScreen,
		},
	}}
}

// repeat is notes, each times beats long, over and over to fill bars.
func repeat(notes []synth.Note, beats float64, bars int) []synth.Note {
	var out []synth.Note
	for at := 0.0; at < float64(bars*4); at += beats {
		for _, n := range notes {
			n.At += at
			out = append(out, n)
		}
	}
	return out
}

// chords holds each chord a bar of beats, in turn, to fill bars.
func chords(seq [][]string, beats float64, bars int) []synth.Note {
	var out []synth.Note
	for i := 0; float64(i)*beats < float64(bars*4); i++ {
		for _, name := range seq[i%len(seq)] {
			if p, ok := synth.Pitch(name); ok {
				out = append(out, synth.Note{At: float64(i) * beats, Len: beats * 0.95, Pitch: p, Vel: 0.6})
			}
		}
	}
	return out
}

func main() {}
