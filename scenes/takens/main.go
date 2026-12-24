// Command takens is a scene for the Takens embedding alone, drawn by the
// sound it is fed. It plays no music of its own: its knobs turn on the
// phrases of a track at 142 BPM, 146 seconds long.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o takens.wasm .
//	chaosrack render --scene takens.wasm --audio-file song.mp3 -o song.mp4
//
// The sound moves the figure all the time, so the rack does not: it stands
// still, and turns to another side only now and then.
package main

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

const (
	bpm     = 142
	start   = 0.3             // the first downbeat, in seconds
	phrase  = 16 * 60.0 / bpm // four bars
	opened  = 0.6             // seconds, when there is sound for Takens' camera to fit itself to
	seconds = 145.8
)

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{
		Title:       "Takens",
		Description: "The Takens embedding, played by the sound it is fed and by its own knobs, standing still but for a few turns.",
		Categories:  []string{"reactive"},
		Seconds:     seconds,
		BPM:         bpm,
		BeatOffset:  start,
	}
}

// keys is a knob's path over the piece, in phrases.
type keys []scenekit.Key

func (k keys) at(p float64) float64 { return scenekit.Keys(p, k...) }

func frame(in scenekit.In) scenekit.Out {
	p := (in.T - start) / phrase
	set := map[string]any{
		"use-points": dots.at(p), "line-width": 1, "persist-trail": 0, "trail-slider": 20000,
		"gradient-source": source.at(p), "gradient-colors": 4,
		"rainbow-freq": period.at(p), "palette-shift": math.Remainder(shift.at(p), 2),
		"camera-zoom": zoom.at(p),
	}
	layer := scenekit.Layer{Model: "takens", Set: set, Pose: &[3]float64{pose[0].at(p), pose[1].at(p), pose[2].at(p)}, Fade: fade.at(in.T)}
	if in.T < opened {
		layer.Model, layer.Fade = "polar", 1
		return scenekit.Out{Layers: []scenekit.Layer{layer}}
	}
	set["takens-tau"], set["takens-smooth"] = math.Round(tau.at(p)), smooth.at(p)
	set["takens-win"], set["takens-gain"] = window.at(p), gain.at(p)
	set["takens-dim"], set["takens-axes"] = delays.at(p), axes.at(p)
	return scenekit.Out{Layers: []scenekit.Layer{layer}}
}

func main() {}
