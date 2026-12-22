// Command keyslides plays the rack's Keys through every synth preset, in
// keysynth.Presets order, as a hand sliding along the keyboard: two octaves
// of white keys up at 4 keys a second, down at 8, up at 16 and down at 32,
// then a chromatic flurry up and down twice at 48. Each preset has 11
// seconds, its last second quiet so the picture settles. The
// rack draws Takens' embedding of what its own speakers play
// (Layer.ListenSpeakers), so the figure is the Keys'.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o keyslides.wasm .
//	chaosrack render --scene keyslides.wasm --duration 99 -o keyslides.mp4
//
// It is not a loop, so a render gives its length: 11 seconds a preset.
// --set turns the rack as a tab was turned (the model, Takens' knobs, the
// colors); syn-preset, takens-gain and camera-zoom are the scene's.
package main

import (
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

// section is the seconds each preset plays, its settling gap included.
const section = 11.0

// vel is how hard each key is struck: under full force, so the fastest
// runs, many notes ringing at once, stay under -1 dBFS at keys-lvl
// 80.
const vel = 72

// peaks is about the loudest each preset gets in its section, of full scale.
// The picture is as big as the sound is loud, so each preset's Takens gain is
// set from its own, and a quiet organ is drawn as large as a loud harpsichord.
var peaks = map[string]float64{
	"piano": 0.7, "epiano": 0.5, "hpschd": 0.8, "organ": 0.20, "sine": 0.29,
	"tri": 0.28, "sqr": 0.36, "saw": 0.29, "noise": 0.20,
}

// size is how far from the center the loudest note is drawn, and zoom how
// close the camera is, so that nearly fills the picture. At 10 the
// quietest presets are at the most Takens' gain gives, 50.
const (
	size = 10.0
	zoom = 66
)

// The keys slid across: C3 to C5.
const (
	keyLow  = 48
	keyHigh = 72
)

// slide is one gesture of a section: when it starts in the section, which
// way, how fast in keys a second and over which keys.
type slide struct {
	at    float64
	up    bool
	speed float64
	white bool
}

// slides is a section's gestures, the same for every preset.
var slides = func() []slide {
	s := []slide{
		{0.25, true, 4, true},
		{4.0, false, 8, true},
		{6.0, true, 16, true},
		{7.1, false, 32, true},
	}
	at := 7.8
	for range 2 {
		s = append(s, slide{at, true, 48, false}, slide{at + 0.5, false, 48, false})
		at++
	}
	return s
}()

// notes are every note of the scene, in the scene's seconds.
var notes = func() []scenekit.KeyNote {
	var out []scenekit.KeyNote
	for p := range keysynth.Presets {
		for _, sl := range slides {
			ks := scenekit.KeySlide{From: keyLow, To: keyHigh, Curve: scenekit.CurveLinear, White: sl.white, Vel: vel}
			if !sl.up {
				ks.From, ks.To = keyHigh, keyLow
			}
			steps := len(ks.KeysCrossed()) - 1
			ks.At, ks.Seconds = float64(p)*section+sl.at, float64(steps)/sl.speed
			out = append(out, ks.Notes()...)
		}
	}
	return out
}()

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Key slides",
		Credit:      "chaosrack examples",
		Description: "Glissandi on the Keys at 4 to 48 keys a second through every synth preset, drawn by Takens' embedding of the rack's own sound.",
		Categories:  []string{"keys", "sound"},
	}
}

func frame(in scenekit.In) scenekit.Out {
	p := min(max(int(in.T/section), 0), len(keysynth.Presets)-1)
	name := keysynth.Presets[p].Name
	return scenekit.Out{
		Layers: []scenekit.Layer{{
			Model:          "takens",
			Set:            map[string]any{"syn-preset": name, "takens-gain": size / peaks[name], "camera-zoom": zoom},
			ListenSpeakers: true,
		}},
		Keys: scenekit.KeyNotesDue(notes, in),
	}
}

func main() {}
