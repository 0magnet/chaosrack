// Command rackrise is a scene for the tests: two seconds of silence in which
// the panel comes up under the XY's spot from the first second on, and a key.
package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

var _ = scenekit.Use(scenekit.Scene{Init: plan, Frame: frame})

func plan(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{Title: "Rack Rise", Seconds: 2, Rack: &scenekit.RackRise{Module: "Keys"}}
}

func frame(in scenekit.In) scenekit.Out {
	return scenekit.Out{
		Layers: []scenekit.Layer{{Model: "xy", ListenSpeakers: true}},
		Keys:   scenekit.KeyNotesDue([]scenekit.KeyNote{{Midi: 60, At: 1.5, Len: 0.3}}, in),
		RackUp: max(in.T-1, 0) * 2,
	}
}

func main() {}
