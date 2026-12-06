// Command tunnel is a scene that shows the frame effects: Thomas turning,
// folded four ways by the mirror, its trails kept by feedback that grows and
// turns them into a tunnel, and the bright parts glowing with bloom. The
// feedback and the bloom swell and settle over a 16 second loop. Build it with
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o tunnel.wasm .
//
// and draw it with chaosrack render --scene tunnel.wasm -o tunnel.mp4.
package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Tunnel",
		Credit:      "chaosrack examples",
		License:     "MIT",
		Description: "Thomas folded four ways, its trails drawn out into a turning tunnel, glowing.",
		Categories:  []string{"loop", "effects"},
		LoopSeconds: 16,
	}
}

func frame(in scenekit.In) scenekit.Out {
	swell := scenekit.Swing(in.Phase)
	return scenekit.Out{
		Layers: []scenekit.Layer{{
			Model: "thomas",
			Pose:  scenekit.Turn(in.Phase, [3]float64{0.4, 0, 0}, [3]int{1, 2, 0}),
		}},
		FX: &scenekit.Effects{
			Feedback: scenekit.Lerp(0.82, 0.94, swell),
			Zoom:     1.02,
			Turn:     0.006,
			Mirror:   scenekit.MirrorXY,
			Bloom:    scenekit.Lerp(0.4, 0.9, swell),
		},
	}
}

func main() {}
