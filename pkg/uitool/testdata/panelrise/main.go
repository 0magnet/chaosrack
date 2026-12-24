// Command panelrise is a scene for uitool panelrise: four models with the panel
// down, and the panel up under the last.
package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

var _ = scenekit.Use(scenekit.Scene{Init: plan, Frame: frame})

func plan(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{Title: "Panel Rise", Seconds: 9, Rack: &scenekit.RackRise{Module: "Keys"}}
}

func frame(in scenekit.In) scenekit.Out {
	models := []string{"xy", "takens", "clifford", "hopf", "lorenz"}
	at := min(max(int(in.T/1.5), 0), len(models)-1)
	return scenekit.Out{
		Layers: []scenekit.Layer{{Model: models[at], Set: map[string]any{"camera-zoom": 20, "auto-rotate": 0}}},
		RackUp: min(max(in.T-7.5, 0), 1),
	}
}

func main() {}
