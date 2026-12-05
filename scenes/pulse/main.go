// Command pulse is a scene that follows whatever sound it is fed: the
// Lorenz attractor's rho jumps on each bass hit and settles, it turns on
// the bass's own clock, so it moves only while there is bass, and Aizawa
// swells with the highs. On each beat the camera tips a little. Draw it
// against a recording:
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o pulse.wasm .
//	chaosrack render --scene pulse.wasm --audio-file song.mp3 -o pulse.mp4
package main

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

var (
	kick = scenekit.Envelope{Rise: 0.01, Fall: 0.35}
	tip  = scenekit.Envelope{Rise: 0.02, Fall: 0.6}
)

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Pulse",
		Credit:      "chaosrack examples",
		License:     "MIT",
		Description: "Follows the sound it is fed: rho jumps on bass hits, the turn runs on the bass's clock, Aizawa swells with the highs.",
		Categories:  []string{"reactive"},
		Controls: []scenekit.Control{
			{Name: "spin", Label: "turns per second of bass", Type: scenekit.ControlSlider, Default: 0.3, Min: 0, Max: 2},
		},
	}
}

func frame(in scenekit.In) scenekit.Out {
	s := in.Sound[scenekit.SoundIn]
	k := kick.Next(s.Band(s.Hits, 0, 1), in.DT)
	t := tip.Next(in.Beat.On*in.Beat.Confidence, in.DT)
	var bassClock float64
	if len(s.Clocks) > 1 {
		bassClock = (s.Clocks[0] + s.Clocks[1]) / 2
	}
	turn := 2 * math.Pi * in.Control("spin", 0.3) * bassClock
	return scenekit.Out{Layers: []scenekit.Layer{
		{
			Model: "lorenz",
			Set:   map[string]any{"lorenz-r": scenekit.Lerp(26, 40, k)},
			Pose:  &[3]float64{0.6 + 0.15*t, turn, 0},
		},
		{
			Model: "aizawa",
			Pose:  &[3]float64{0.3, -turn, 0},
			Fade:  1 - s.High(),
			Blend: scenekit.BlendScreen,
		},
	}}
}

func main() {}
