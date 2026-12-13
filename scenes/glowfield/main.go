// Command glowfield is a scene with a shader behind a model: rings of its
// own shader (rings.fs, carried in the scene) ride out on the bass behind
// the Lorenz attractor, their hue turning on each beat, and in the
// scene's second half the rack's plasma shader takes the whole screen.
// Shaders draw on the GPU, so play it in the page; chaosrack render
// leaves the shader out (docs/shaders.md).
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o glowfield.wasm .
//	chaosrack serve --scene glowfield.wasm
package main

import (
	_ "embed"
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

//go:embed rings.fs
var rings []byte

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Assets: map[string][]byte{"rings.fs": rings}})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Glowfield",
		Credit:      "chaosrack examples",
		License:     "MIT",
		Description: "Rings of a shader ride out behind Lorenz on the bass; then the plasma shader takes the screen.",
		Categories:  []string{"reactive", "shader"},
		LoopSeconds: 60,
	}
}

var hue float64

func frame(in scenekit.In) scenekit.Out {
	hue = math.Mod(hue+0.08*in.Beat.On*in.Beat.Confidence, 1)
	if in.Phase < 0.5 {
		return scenekit.Out{Layers: []scenekit.Layer{{
			Model:     "lorenz",
			Set:       map[string]any{"bg-visual": "shader", "shader-mix": 0.8},
			Shader:    "rings.fs",
			ShaderSet: map[string]float64{"hue": hue, "rings": 6 + 6*in.Sound[scenekit.SoundMix].High()},
			Pose:      &[3]float64{0.5, 0.2 * in.T, 0},
		}}}
	}
	return scenekit.Out{Layers: []scenekit.Layer{{
		Model:  "shader",
		Set:    map[string]any{"bg-visual": "off"},
		Shader: "plasma",
	}}}
}

func main() {}
