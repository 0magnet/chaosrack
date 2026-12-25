// Command monkeyrag is a scene: a monkey at the rack while it plays the Maple
// Leaf Rag. A wall of knobs turns by itself, the rack writes its name out of
// overtones, and then somebody who should not be there gets at the panel:
// another model, another knob or another voice of the synth on every beat, at
// random but the same each time. Twice the panel comes up and shows it. At the
// last chord the name is back.
//
// The rag is Scott Joplin's of 1899, from the Mutopia Project's file number 23
// (Chris Sawer, public domain), slowed to the march it asks for.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o monkeyrag.wasm .
//	chaosrack render --scene monkeyrag.wasm -o monkeyrag.mp4
//
// The knob wall is a shader, which render draws in the Gio build only
// (docs/shaders.md).
package main

import (
	_ "embed"
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

const (
	bpm = 86
	// lead is the beats before the rag, which has beats 0 to ragBeats.
	lead     = 8
	ragBeats = 288
	// tail is the beats after it, in which the last chord rings and the name
	// goes.
	tail = 9
)

// The parts, by the beat each begins on.
const (
	monkeyFrom  = 16.0 // it finds the name's knobs
	takesOver   = 32.0 // and then all the others
	nameAgain   = 278.0
	nameFolds   = ragBeats + 2.5
	lastSeconds = 1.6
)

//go:embed knobs.fs
var knobWall []byte

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Assets: map[string][]byte{"knobs.fs": knobWall}})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Monkey Rag",
		Credit:      "Music: Maple Leaf Rag, Scott Joplin, 1899 (Mutopia Project 23, public domain)",
		Description: "A monkey gets at the rack while it plays the Maple Leaf Rag.",
		Categories:  []string{"keys", "audio models"},
		Seconds:     seconds(ragBeats + tail),
		BPM:         bpm,
		BeatOffset:  seconds(0),
		Rack:        &scenekit.RackRise{},
	}
}

// seconds is when beat is, in the scene's time.
func seconds(beat float64) float64 { return (beat + lead) * 60 / bpm }

func frame(in scenekit.In) scenekit.Out {
	beat := in.T*bpm/60 - lead
	layer := scenekit.Layer{ListenSpeakers: true, Set: map[string]any{
		"auto-rotate": 0, "grid-lbl": 0, "grid-cells": "", "view-n": 0, "camera-zoom": 0,
		"use-points": 0, "line-width": 1, "persist-trail": 0, "trail-slider": 20000,
		"gradient-source": 4, "gradient-colors": 4, "gradient-reverse": 0,
		"rainbow-freq": 1, "palette-shift": 0, "palette-drift": 0,
	}}
	out := scenekit.Out{FX: &scenekit.Effects{}, Keys: scenekit.KeyNotesDue(score, in)}
	s := shotAt(beat)
	s.draw(beat, &layer, &out)
	voiceAt(beat, layer.Set)
	out.Transition = s.enter
	out.RackUp = panelUp(beat)
	out.Layers = []scenekit.Layer{layer}
	return out
}

// shot is one model at the settings it opens with, and the knobs turned while
// it is on.
type shot struct {
	from  float64
	model string
	set   map[string]any
	turns []turn
	pose  [3]float64
	// spin is radians a beat.
	spin  [3]float64
	enter *scenekit.Transition
	// tuned has the tune's notes turn the colors and swell the model, where it
	// hears no sound itself.
	tuned bool
	// other draws the shot instead, where it is not the monkey's.
	other func(beat float64, layer *scenekit.Layer, out *scenekit.Out)
}

// turn is a knob taken to a value, as a hand takes it, from beat at.
type turn struct {
	at float64
	id string
	to float64
	// over is the beats it takes, none for a selector or a switch.
	over float64
}

var shots = append(append([]shot{
	{from: -lead - 1, model: "shader", other: wall},
	{from: 0, model: "scopetext", other: name, enter: &scenekit.Transition{Kind: scenekit.TransitionPixelate, Seconds: 1.4}},
}, monkeyShots()...), shot{
	from: nameAgain, model: "scopetext", other: nameLast, enter: &scenekit.Transition{Kind: scenekit.TransitionDissolve, Seconds: 1.4},
})

func shotAt(beat float64) *shot {
	i := 0
	for i+1 < len(shots) && beat >= shots[i+1].from-1e-6 {
		i++
	}
	return &shots[i]
}

func (s *shot) draw(beat float64, layer *scenekit.Layer, out *scenekit.Out) {
	layer.Model = s.model
	if s.other != nil {
		s.other(beat, layer, out)
		return
	}
	for id, v := range s.set {
		layer.Set[id] = v
	}
	for _, t := range s.turns {
		if beat < t.at {
			break
		}
		to := t.to
		if from, ok := number(layer.Set[t.id]); ok && t.over > 0 {
			to = scenekit.Lerp(from, to, scenekit.Ease((beat-t.at)/t.over))
		}
		layer.Set[t.id] = to
	}
	pose := s.pose
	for a := range pose {
		pose[a] += s.spin[a] * (beat - s.from)
	}
	if s.tuned {
		pitch, struck := tuneAt(beat)
		layer.Set["palette-shift"] = pitch
		zoom, _ := number(layer.Set["camera-zoom"])
		layer.Set["camera-zoom"] = zoom + 5*struck
	}
	layer.Pose = &pose
}

func number(v any) (float64, bool) {
	switch v := v.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	}
	return 0, false
}

// wall is the knobs before the music, seen from nearer and nearer until one of
// them is most of the picture, and then the name is behind it.
func wall(beat float64, layer *scenekit.Layer, _ *scenekit.Out) {
	since := (beat + lead) * 60 / bpm
	layer.Shader = "knobs.fs"
	layer.Set["shader-mix"] = 1
	layer.ShaderSet = map[string]float64{"clock": 14 + 1.4*since, "near": 1 + 5*math.Pow(scenekit.Ease((beat+3)/3.4), 2)}
	layer.Fade = 1 - scenekit.Ease((beat+lead)/1.2)
}

// name is the rack's, in more and more overtones, until the monkey finds its
// knobs.
func name(beat float64, layer *scenekit.Layer, out *scenekit.Out) {
	set := layer.Set
	set["stext-harm"] = scenekit.Keys(beat, scenekit.Key{At: 0, V: 1}, scenekit.Key{At: 1.5, V: 1}, scenekit.Key{At: 13, V: 40})
	set["camera-zoom"], set["line-width"], set["gradient-source"], set["trail-slider"] = 60, 3, 3, 20000
	out.FX.Bloom = 0.4
	pose := [3]float64{}
	layer.Pose = &pose
	if beat < monkeyFrom {
		set["palette-shift"] = scenekit.Keys(beat, scenekit.Key{At: 6, V: 0}, scenekit.Key{At: monkeyFrom, V: 0.6})
		return
	}
	played := beat - monkeyFrom
	// One knob after another, each on its beat, the changes piling up.
	set["palette-shift"] = 0.6 - played/16
	set["rainbow-freq"] = scenekit.Keys(played, scenekit.Key{At: 0, V: 1}, scenekit.Key{At: 0.6, V: 4}, scenekit.Key{At: 6, V: 4}, scenekit.Key{At: 6.5, V: 1.5})
	set["camera-zoom"] = scenekit.Keys(played, scenekit.Key{At: 2, V: 60}, scenekit.Key{At: 2.5, V: 42}, scenekit.Key{At: 5, V: 42}, scenekit.Key{At: 5.4, V: 66}, scenekit.Key{At: 9, V: 66}, scenekit.Key{At: 9.5, V: 52})
	set["stext-harm"] = scenekit.Keys(played, scenekit.Key{At: 3, V: 40}, scenekit.Key{At: 3.5, V: 7}, scenekit.Key{At: 4.5, V: 7}, scenekit.Key{At: 5, V: 24}, scenekit.Key{At: 11, V: 24}, scenekit.Key{At: 15.5, V: 3})
	if played >= 7 {
		set["use-points"] = 1
	}
	if played >= 10 {
		set["persist-trail"] = 1
	}
	pose[1] = scenekit.Keys(played, scenekit.Key{At: 4, V: 0}, scenekit.Key{At: 5, V: 0.5}, scenekit.Key{At: 7, V: -0.4}, scenekit.Key{At: 9, V: 0}, scenekit.Key{At: 10, V: 0}, scenekit.Key{At: 16, V: math.Pi})
	pose[0] = scenekit.Keys(played, scenekit.Key{At: 6, V: 0}, scenekit.Key{At: 8, V: 0.5}, scenekit.Key{At: 10, V: 0}, scenekit.Key{At: 16, V: 1.1})
}

// nameLast is the name out of one ring again, held through the last chord, and
// back to a ring.
func nameLast(beat float64, layer *scenekit.Layer, out *scenekit.Out) {
	set := layer.Set
	set["stext-harm"] = scenekit.Keys(beat, scenekit.Key{At: nameAgain, V: 1}, scenekit.Key{At: nameAgain + 1, V: 1}, scenekit.Key{At: ragBeats - 0.5, V: 48}, scenekit.Key{At: nameFolds, V: 48}, scenekit.Key{At: nameFolds + 4, V: 1})
	set["camera-zoom"], set["line-width"], set["gradient-source"] = 60, 3, 3
	set["palette-shift"] = scenekit.Keys(beat, scenekit.Key{At: nameAgain, V: -0.6}, scenekit.Key{At: nameFolds, V: 0})
	layer.Pose = &[3]float64{}
	layer.Fade = scenekit.Ease((seconds(beat) - seconds(ragBeats+tail) + lastSeconds) / (lastSeconds - 0.2))
	out.FX.Bloom = 0.4
}

// panels are the stretches in which the panel is up.
var panels = [][2]float64{{96, 112}, {194, 208}}

// panelUp is how far the panel is up. A hair of it, out of sight, has the page
// get it ready.
func panelUp(beat float64) float64 {
	up := 0.0
	for _, p := range panels {
		if beat > p[0]-8 {
			up = 0.001
		}
		up = max(up, scenekit.Ease((beat-p[0])/2)*(1-scenekit.Ease((beat-p[1])/2)))
	}
	return up
}

func main() {}
