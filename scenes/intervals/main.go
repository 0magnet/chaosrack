// Command intervals is a scene drawn by the sound itself. A sine on the left
// and one on the right, a just interval apart, trace on the XY scope the
// Lissajous figure of that interval's ratio: 2:1 the figure eight, 3:2 the
// knot of three lobes, and so on, turning slowly as the right one is detuned
// a hair. Behind it the polar embedding of the two together turns, a
// fainter tangle of the same two tones.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o intervals.wasm .
//	chaosrack render --scene intervals.wasm -o intervals.mp4
package main

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenekit/synth"
)

// interval is a just ratio and the hue its figure is drawn in.
type interval struct {
	name     string
	num, den float64
	hue      float64
}

var intervals = []interval{
	{"octave", 2, 1, 200},
	{"fifth", 3, 2, 160},
	{"fourth", 4, 3, 120},
	{"major third", 5, 4, 50},
	{"major sixth", 5, 3, 330},
	{"minor third", 6, 5, 270},
}

const (
	root       = 45.0  // A2, 110 Hz
	beatsEach  = 4.0   // at 60 BPM, four seconds an interval
	detune     = 0.004 // semitones, which turns each figure about once in its four seconds
	loopBeats  = beatsEach * 6
	loopSecond = loopBeats // 60 BPM
)

// tone is a sine with a slow attack and release, so one figure melts into
// the next.
func tone(pan float64) synth.Patch {
	return synth.Patch{
		Osc:  []synth.Osc{{Wave: synth.Sine, Level: 1}},
		Amp:  synth.ADSR{A: 0.5, D: 0.1, S: 1, R: 0.7},
		Gain: 0.7,
		Pan:  pan,
	}
}

var song = func() *synth.Song {
	left := &synth.Part{Name: "left", Patch: tone(-1)}
	right := &synth.Part{Name: "right", Patch: tone(1)}
	for i, iv := range intervals {
		at := float64(i) * beatsEach
		left.Notes = append(left.Notes, synth.Note{At: at, Len: beatsEach - 0.5, Pitch: root, Vel: 1})
		up := 12 * math.Log2(iv.num/iv.den)
		right.Notes = append(right.Notes, synth.Note{At: at, Len: beatsEach - 0.5, Pitch: root + up + detune, Vel: 1})
	}
	return &synth.Song{BPM: 60, Beats: loopBeats, Gain: 0.6, Parts: []*synth.Part{left, right}}
}()

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Audio: song.Audio(48000)})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Intervals",
		Credit:      "chaosrack examples",
		License:     "MIT",
		Description: "Just intervals between two sines, drawn by the XY scope as Lissajous figures over the polar embedding of the two.",
		Categories:  []string{"loop", "audio models", "synth"},
		LoopSeconds: loopSecond,
		BPM:         60,
		Synth:       true,
	}
}

func frame(in scenekit.In) scenekit.Out {
	beat := in.Beat.Count
	i := int(math.Floor(beat/beatsEach)) % len(intervals)
	if i < 0 {
		i += len(intervals)
	}
	iv := intervals[i]
	colors := map[string]any{
		"ck-color-base-hue": iv.hue,
		"ck-color-mid-hue":  math.Mod(iv.hue+30, 360),
		"ck-color-top-hue":  math.Mod(iv.hue+60, 360),
	}
	with := func(m map[string]any) map[string]any {
		for k, v := range colors {
			m[k] = v
		}
		return m
	}
	// The polar embedding turns behind the scope,
	// breathing with the notes as they come in and die away.
	notes := song.Level("right")
	return scenekit.Out{Layers: []scenekit.Layer{
		{
			Model:  "polar",
			Listen: scenekit.SoundSynth,
			Set:    with(map[string]any{"polar-win": 120, "polar-gain": 36, "polar-drive": 8}),
			Fade:   1 - 0.55*notes,
		},
		{
			Model:  "xy",
			Listen: scenekit.SoundSynth,
			Set:    with(map[string]any{"xy-win": 80, "xy-persist": 0.6, "xy-gain": 2}),
			Blend:  scenekit.BlendScreen,
		},
	}}
}

func main() {}
