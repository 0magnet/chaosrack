// Command embeddings is a scene for the two models that draw the sound
// itself as a figure, Takens and the polar embedding. It plays no music of
// its own: its knobs turn on the phrases of a track at 142 BPM, 146 seconds
// long, and everything else in the picture is the sound.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o embeddings.wasm .
//	chaosrack render --scene embeddings.wasm --audio-file song.mp3 -o song.mp4
//
// The first half is Takens. In the quiet middle the polar embedding takes
// over at a drive so low that it draws the same figure, and its DRIVE then
// swells the cloud into a sphere.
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
	handoff = 10.75           // the phrase Takens gives way at
	seconds = 145.8
)

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{
		Title:       "Embeddings",
		Description: "Takens, then the polar embedding, played by the sound they are fed and by their own knobs.",
		Categories:  []string{"reactive"},
		Seconds:     seconds,
		BPM:         bpm,
		BeatOffset:  start,
	}
}

// keys is a knob's path over the piece, in phrases.
type keys []scenekit.Key

func (k keys) at(p float64) float64 { return scenekit.Keys(p, k...) }

const (
	step   = scenekit.CurveStep
	linear = scenekit.CurveLinear
)

func frame(in scenekit.In) scenekit.Out {
	p := (in.T - start) / phrase
	hit := kick.Next(in.Sound[scenekit.SoundIn].Hit, in.DT)
	set := map[string]any{
		"use-points": switched(dots, p), "persist-trail": 0,
		"line-width": 1, "trail-slider": 20000,
		"gradient-source": source.at(p), "gradient-colors": 4,
		"rainbow-freq": period.at(p), "palette-shift": math.Remainder(shift.at(p), 2),
		"camera-zoom": zoom.at(p), "takens-smooth": smooth.at(p),
		"takens-tau": math.Round(tau.at(p)),
	}
	model := "takens"
	if in.T > opened && p < handoff {
		set["takens-win"], set["takens-gain"] = window.at(p), gain.at(p)*(1+punch.at(p)*hit)
		set["takens-dim"], set["takens-turn"] = delays.at(p), turn.at(p)
	} else {
		model = "polar"
		set["polar-win"], set["polar-gain"] = window.at(p), gain.at(p)*(1+punch.at(p)*hit)
		set["polar-map"], set["polar-drive"] = polarMap.at(p), drive.at(p)
	}
	return scenekit.Out{Layers: []scenekit.Layer{{
		Model: model, Set: set, Pose: pose(in.T), Fade: fade.at(in.T),
	}}}
}

var kick = scenekit.Envelope{Rise: 0.004, Fall: 0.18}

// switched is whether p is in one of the spans.
func switched(spans [][2]float64, p float64) int {
	for _, s := range spans {
		if p >= s[0] && p < s[1] {
			return 1
		}
	}
	return 0
}

// pose is the rack's own rotation, turned by its three rate knobs.
func pose(t float64) *[3]float64 {
	i := min(max(int(t*poseRate), 0), len(poses)-1)
	return &poses[i]
}

const poseRate = 120

var poses = func() []([3]float64) {
	out := make([][3]float64, int((seconds+10)*poseRate))
	at := [3]float64{0.62, 0.4, 0}
	for i := range out {
		p := (float64(i)/poseRate - start) / phrase
		out[i] = at
		for axis, rate := range spin {
			at[axis] += 2 * math.Pi * rate.at(p) / poseRate
		}
	}
	return out
}()

func main() {}
