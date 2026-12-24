// Command showreel is a scene: what a chaosrack can do in 81 seconds, told as
// the story of one beam. A spot wakes up and jumps, becomes a ring, ties itself
// into the knots of a few chords and grows overtones until it writes the
// rack's name. All of that is the sound itself, left against right. Then the
// drums come in, and the line runs through the attractors, through the models
// that draw the music as it plays, through four pieces of mathematics and
// through sixteen pictures at once, and the sound writes the name once more, over
// the whole picture and in every color. It ends where it began, as a spot, and
// under it the rack comes up to be played.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o showreel.wasm .
//	chaosrack render --scene showreel.wasm -o showreel.mp4
//	chaosrack serve --scene showreel.wasm
package main

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// bpm is the one tempo of the whole piece.
const bpm = 128

// The parts, by the bar of four beats each begins on.
const (
	barDrop    = 8
	barTakens  = 16
	barHarmony = 18
	barSpiral  = 20
	barSphere  = 22
	barJewels  = 24
	barPeak    = 28
	barName    = 32
	barBreath  = 34
	barEnd     = 38
	bars       = 43
)

// The beam's own moments, in beats.
const (
	ringFrom  = 4.0
	knotsFrom = 8.0
	wordFrom  = 20.0
	// wordFull is when the last overtone is in, and wordFolds when the word
	// goes back into the spot.
	wordFull   = 27.0
	wordShakes = 29.0
	wordFolds  = 30.0
	dropFrom   = barDrop * 4.0

	nameFrom  = barName * 4.0
	nameUndo  = nameFrom + 6 // the overtones go again, down to the ring
	nameUntil = barBreath * 4.0

	ringAgainFrom = barEnd * 4.0
	ringShrinks   = ringAgainFrom + 1
	lastTick      = ringAgainFrom + 5
	rackReady     = ringAgainFrom + 5.7
	rackFrom      = ringAgainFrom + 10
	rackUp        = ringAgainFrom + 13
	keysFrom      = ringAgainFrom + 5.6
	keyFrom       = ringAgainFrom + 14
	turnFrom      = ringAgainFrom + 16.8
)

var beamPath = beam{knot: -1}

var songAudio = song.Audio(sampleRate)

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Audio: func(at int64, l, r []float32) {
	songAudio(at, l, r)
	beamPath.play(at, l, r)
}})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "One Beam",
		Credit:      "chaosrack examples",
		Description: "Everything here is drawn by one beam, and the beam is the sound. A spot becomes a ring, a chord, a word, attractors, songs, proofs and sixteen pictures at once, and then the rack that drew it is yours.",
		Categories:  []string{"showreel", "synth", "audio models"},
		Seconds:     bars * 4 * 60.0 / bpm,
		BPM:         bpm,
		Synth:       true,
		Rack:        &scenekit.RackRise{Module: "Keys"},
	}
}

func frame(in scenekit.In) scenekit.Out {
	beat := in.T * bpm / 60
	out := scenekit.Out{FX: &scenekit.Effects{}}
	i := 0
	for i+1 < len(shots) && beat >= shots[i+1].from-1e-6 {
		i++
	}
	s := &shots[i]
	end := bars * 4.0
	if i+1 < len(shots) {
		end = shots[i+1].from
	}
	m := moment{beat: beat - s.from, share: (beat - s.from) / (end - s.from), kick: hit("kick", 0.16), clap: hit("clap", 0.12)}
	layer := scenekit.Layer{Model: s.model, Listen: scenekit.SoundSynth, Set: map[string]any{
		"auto-rotate": 0, "grid-lbl": 0, "grid-cells": "", "view-n": 0,
		"swarm-sw": 0, "density-sw": 0, "camera-zoom": 0, "line-width": 2,
		"trail-slider": 20000, "rainbow-freq": 1, "palette-shift": 0, "gradient-reverse": 0,
	}}
	s.colors.set(layer.Set, m)
	pose := s.pose
	for a := range pose {
		pose[a] += s.turn[a] * m.beat
	}
	layer.Pose, layer.Fade = &pose, s.fade
	out.FX.Bloom = 0.35 + 0.7*m.kick + 0.25*m.clap
	if s.draw != nil {
		s.draw(m, layer.Set, &out)
	}
	if s.model == "lorenz" && beat < dropFrom-1e-6 {
		layer.Fade = 1
	}
	out.Layers = []scenekit.Layer{layer}
	out.Transition = &scenekit.Transition{Kind: scenekit.TransitionDissolve, Seconds: 0.16}
	if s.enter != nil {
		out.Transition = s.enter
	}
	finish(beat, in, &out)
	return out
}

// hit is how much of part name's last note is left, falling away over fade
// seconds.
func hit(name string, fade float64) float64 {
	since := song.Since(name)
	if since < 0 || since > 8*fade {
		return 0
	}
	return math.Exp(-since / fade)
}

// finish is the last part's rack, key and words.
func finish(beat float64, in scenekit.In, out *scenekit.Out) {
	if beat < ringAgainFrom {
		return
	}
	// A hair up is out of sight, and has the page get the panel ready while there
	// is only a spot to draw.
	if beat >= rackReady {
		out.RackUp = max(scenekit.Ease((beat-rackFrom)/(rackUp-rackFrom)), 0.001)
	}
	out.Layers[0].ListenSpeakers = true
	out.Keys = scenekit.KeyNotesDue([]scenekit.KeyNote{{Midi: 57, Vel: 100, At: keyFrom * 60 / bpm, Len: 1.1}}, in)
	if beat >= turnFrom {
		fade := max(1-2*(beat-turnFrom), 0)
		out.Caption = &scenekit.Caption{Text: "your turn", Position: scenekit.CaptionMiddle, Size: 1.5, Fade: fade}
	}
}

func main() {}
