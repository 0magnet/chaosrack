// Command orbit is a scene: the Lorenz attractor turning once around its
// vertical axis over a 12 second loop, its rho swinging from 26 to 34 and
// back, with Aizawa faded in over it on screen. Build it with
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o orbit.wasm .
//
// and draw it with chaosrack render --scene orbit.wasm -o orbit.mp4.
package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Orbit",
		Credit:      "chaosrack examples",
		License:     "MIT",
		Description: "Lorenz turning once in 12 seconds, its rho swinging from 26 to 34 and back, Aizawa fading in over it.",
		Categories:  []string{"loop"},
		LoopSeconds: 12,
	}
}

func frame(in scenekit.In) scenekit.Out {
	return scenekit.Out{Layers: []scenekit.Layer{
		{
			Model: "lorenz",
			Set:   map[string]any{"lorenz-r": scenekit.Lerp(26, 34, scenekit.Swing(in.Phase))},
			Pose:  scenekit.Turn(in.Phase, [3]float64{0.6, 0, 0}, [3]int{0, 1, 0}),
		},
		{
			Model: "aizawa",
			Pose:  scenekit.Turn(in.Phase, [3]float64{0.3, 0, 0}, [3]int{0, -1, 0}),
			Fade:  1 - scenekit.Swing(in.Phase),
			Blend: scenekit.BlendScreen,
		},
	}}
}

func main() {}
