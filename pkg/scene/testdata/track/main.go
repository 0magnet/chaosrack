// Command track is a scene for pkg/scene's tests: it carries one second of
// a pulsing tone as its looping track and draws one layer.
package main

import (
	_ "embed"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

//go:embed tone.opus
var tone []byte

var _ = scenekit.Use(scenekit.Scene{
	Init: func(scenekit.Setup) scenekit.Plan {
		return scenekit.Plan{Title: "track test", Track: &scenekit.Track{Asset: "tone.opus", Loop: true}}
	},
	Frame: func(scenekit.In) scenekit.Out {
		return scenekit.Out{Layers: []scenekit.Layer{{Model: "lorenz", Listen: scenekit.SoundTrack}}}
	},
	Assets: map[string][]byte{"tone.opus": tone},
})

func main() {}
