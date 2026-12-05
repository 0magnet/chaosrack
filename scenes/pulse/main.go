// Command pulse is a scene that follows the sound: the Lorenz attractor's
// rho jumps with the bass and settles slowly, it turns faster the louder the
// highs, and Aizawa fades in over it with the mids. Draw it against a
// recording:
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o pulse.wasm .
//	chaosrack render --scene pulse.wasm --audio-file song.mp3 -o pulse.mp4
package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

var _ = scenekit.Use(scenekit.Scene{Frame: frame})

var (
	bass = scenekit.Envelope{Rise: 0.7, Fall: 0.05}
	mids = scenekit.Envelope{Rise: 0.3, Fall: 0.03}
	turn float64
	fps  = 30.0
)

func frame(in scenekit.In) scenekit.Out {
	if in.Frame > 0 {
		fps = float64(in.Frame) / in.T
	}
	b := bass.Next(in.Level("mono", 0, 1))
	m := mids.Next(in.Level("mono", 3, 5))
	turn += (0.1 + 0.9*in.Level("mono", 6, 7)) / fps
	return scenekit.Out{Layers: []scenekit.Layer{
		{
			Model: "lorenz",
			Set:   map[string]any{"lorenz-r": scenekit.Lerp(24, 40, b)},
			Pose:  &[3]float64{0.6, turn, 0},
		},
		{
			Model: "aizawa",
			Pose:  &[3]float64{0.3, -turn, 0},
			Fade:  1 - m,
			Blend: scenekit.BlendScreen,
		},
	}}
}

func main() {}
