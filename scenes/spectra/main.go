// Command spectra is a scene of the rack's measuring instruments, each
// drawing the scene's own music as it builds: the waterfall of its spectrum
// while only the kick and bass play, the octave bands as the hats and snare
// come in, the recurrence plot, where a repeating rhythm is a checkerboard,
// under the arpeggio, and the spectrogram once the pad fills it out. It cuts
// from one to the next on the bar.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o spectra.wasm .
//	chaosrack render --scene spectra.wasm -o spectra.mp4
package main

import (
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenekit/synth"
)

const (
	bpm   = 120
	bars  = 8
	beats = bars * 4
)

// section is two bars: which instrument draws them.
var sections = []string{"waterfall", "rta", "recurrence", "spectrogram"}

// from is notes moved to begin at beat at, and played times times a span
// of each beats apart.
func from(at, each float64, times int, notes []synth.Note) []synth.Note {
	var out []synth.Note
	for t := range times {
		for _, n := range notes {
			n.At += at + float64(t)*each
			out = append(out, n)
		}
	}
	return out
}

var song = &synth.Song{
	BPM: bpm, Beats: beats,
	Parts: []*synth.Part{
		{Name: "kick", Patch: louder(synth.Kick(), 0.8), Notes: from(0, 4, bars, synth.Steps("X...x...X...x.x.", 36, 0.25))},
		{Name: "bass", Patch: louder(synth.Bass(), 0.6), Notes: from(0, 8, bars/2, synth.Melody("a1 . a2 a1 . a1 g2 . f1 . f2 f1 . f1 e2 .", 0.5))},
		{Name: "hats", Patch: louder(synth.Hat(), 2), Notes: from(8, 4, bars-2, synth.Steps("x.xXx.xXx.xXx.xx", 72, 0.25))},
		{Name: "snare", Patch: louder(synth.Snare(), 2.5), Notes: from(8, 4, bars-2, synth.Steps("....X.......X...", 50, 0.25))},
		{Name: "pluck", Patch: synth.Pluck(), Notes: from(16, 8, 2, synth.Melody("a4 e5 c5 a5 e5 c5 g5 e5 f4 c5 a4 f5 c5 a4 e5 c5", 0.5))},
		{Name: "pad", Patch: synth.Pad(), Voices: 4, Notes: append(chord(24, 4, "a3", "c4", "e4"), chord(28, 4, "f3", "a3", "c4")...)},
	},
	Delay:  synth.Delay{Beats: 0.75, Feedback: 0.35, Mix: 0.25},
	Reverb: synth.Reverb{Size: 0.6, Mix: 0.18},
}

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Audio: song.Audio(48000)})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Spectra",
		Credit:      "chaosrack examples",
		License:     "MIT",
		Description: "A groove that builds over eight bars, drawn by the waterfall, the octave bands, the recurrence plot and the spectrogram in turn.",
		Categories:  []string{"loop", "audio models", "synth"},
		LoopSeconds: beats * 60 / bpm,
		BPM:         bpm,
		Synth:       true,
	}
}

func frame(in scenekit.In) scenekit.Out {
	bar := int(in.Beat.Count/4) % bars
	if bar < 0 {
		bar += bars
	}
	shown := sections[bar/2]
	fade := func(model string) float64 {
		if model == shown {
			return 0
		}
		return 1
	}
	// The waterfall's colors warm with the kick.
	hue := 220 - 60*song.Level("kick")
	return scenekit.Out{Layers: []scenekit.Layer{
		{
			Model:  "waterfall",
			Listen: scenekit.SoundSynth,
			Set:    map[string]any{"wfall-src": 1, "wfall-range": 50, "wfall-depth": 1.6, "camera-zoom": 22, "ck-color-base-hue": hue, "ck-color-top-hue": hue + 100},
			Fade:   fade("waterfall"),
		},
		{
			Model:  "rta",
			Listen: scenekit.SoundSynth,
			Set:    map[string]any{"rta-frac": 2, "rta-avg": 1, "rta-hold": 10},
			Fade:   fade("rta"),
			Blend:  scenekit.BlendOver,
		},
		{
			Model:  "recurrence",
			Listen: scenekit.SoundSynth,
			Set:    map[string]any{"camera-zoom": 30},
			Fade:   fade("recurrence"),
			Blend:  scenekit.BlendOver,
		},
		{
			Model:  "spectrogram",
			Listen: scenekit.SoundSynth,
			Set:    map[string]any{"spect-dft": 5, "camera-zoom": 28},
			Fade:   fade("spectrogram"),
			Blend:  scenekit.BlendOver,
		},
	}}
}

func main() {}

// chord is the notes named held together for len beats from beat at.
func chord(at, length float64, names ...string) []synth.Note {
	var out []synth.Note
	for _, name := range names {
		if p, ok := synth.Pitch(name); ok {
			out = append(out, synth.Note{At: at, Len: length, Pitch: p, Vel: 0.8})
		}
	}
	return out
}

// louder is p with its gain multiplied by by, to balance the parts: the
// kick and bass come down and the hats and snare up, so each is heard when
// it comes in.
func louder(p synth.Patch, by float64) synth.Patch {
	if p.Gain == 0 {
		p.Gain = 1
	}
	p.Gain *= by
	return p
}
