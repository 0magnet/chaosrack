// Command chaos-tour is a scene: a 48 second loop in four parts, each a
// way into chaos.
package main

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Chaos tour",
		Credit:      "chaosrack examples",
		Description: "Four ways into chaos: Lorenz crossing its threshold, Duffing doubling its period, Clifford's famous shapes, and chords drawn as Lissajous knots.",
		Categories:  []string{"loop"},
		LoopSeconds: 48,
	}
}

// bass is the sound's low end, kept between 0 and 1.
func bass(in scenekit.In) float64 {
	s, ok := in.Sound[scenekit.SoundMix]
	if !ok || len(s.Bands) == 0 {
		return 0
	}
	return math.Min(1, s.Bass())
}

func frame(in scenekit.In) scenekit.Out {
	// The phase, not T: T runs below 0 while a render draws the loop once
	// unrecorded.
	t := in.Phase * 48
	part := int(t / 12)
	f := (t - float64(part)*12) / 12
	var l scenekit.Layer
	switch part {
	case 0:
		// Lorenz: rho swings across the onset of chaos (24.74); color by x so each wing has its own hue.
		l = scenekit.Layer{Model: "lorenz", Set: map[string]any{
			"lorenz-r":        scenekit.Lerp(22, 34, scenekit.Swing(f)) + 3*bass(in),
			"gradient-source": 0, "gradient-colors": 11, "palette-drift": 0,
		}, Pose: scenekit.Turn(f, [3]float64{0.5, 0, 0}, [3]int{0, 1, 0})}
	case 1:
		// Duffing: the forcing climbs through period doubling (about 0.28) into chaos (about 0.37).
		l = scenekit.Layer{Model: "duffing", Set: map[string]any{
			"duffing-gamma":   scenekit.Lerp(0.2, 0.5, scenekit.Ease(f)),
			"gradient-source": 3, "gradient-colors": 8, "palette-drift": -0.5,
		}, Pose: scenekit.Turn(f, [3]float64{0.9, 0, 0}, [3]int{0, 1, 0})}
	case 2:
		// Clifford: three classic parameter sets, four seconds each, morphing from one to the next.
		sets := [3][4]float64{{-1.4, 1.6, 1, 0.7}, {-1.7, 1.3, -0.1, -1.21}, {1.5, -1.8, 1.6, 0.9}}
		p := sets[int(f*3)%3]
		l = scenekit.Layer{Model: "clifford", Set: map[string]any{
			"clifford-a": p[0], "clifford-b": p[1], "clifford-c": p[2], "clifford-d": p[3],
			"density-sw": 1, "gradient-colors": 10, "palette-drift": 0,
		}}
	default:
		// Chords as Lissajous knots: major 4:5:6, minor 10:12:15, a semitone cluster 15:16:17, gliding between.
		r := [3][3]float64{{4, 5, 6}, {10, 12, 15}, {15, 16, 17}}[int(f*3)%3]
		l = scenekit.Layer{Model: "lissajou", Set: map[string]any{
			"lissajou-a": r[0], "lissajou-b": r[1], "lissajou-c": r[2],
			"density-sw": 0, "gradient-source": 3, "gradient-colors": 8, "palette-drift": 0.3,
		}, Pose: scenekit.Turn(f, [3]float64{0.3, 0, 0}, [3]int{0, 1, 0})}
	}
	return scenekit.Out{Layers: []scenekit.Layer{l}, FX: &scenekit.Effects{Bloom: 0.3}, Transition: transition(part, f)}
}

// partEntry is how each part comes in: Lorenz wipes in over the
// Lissajous knot, Duffing dissolves in, Clifford comes up from black and
// the knots come out of a zoom through Clifford.
var partEntry = [4]scenekit.Transition{
	{Kind: scenekit.TransitionWipe, Seconds: 1.5},
	{Kind: scenekit.TransitionDissolve, Seconds: 1.5},
	{Kind: scenekit.TransitionFade, Seconds: 2},
	{Kind: scenekit.TransitionZoom, Seconds: 1.5, Zoom: 5},
}

// transition is the part's way in for its first second, when its model
// changes. After that the part's settings morph, Clifford's parameters and
// the knots' ratios gliding from one to the next, cued by which is held.
// The cue is the same through the way in, so a morph cannot cut it short.
func transition(part int, f float64) *scenekit.Transition {
	cue := strconv.Itoa(part)
	if part >= 2 {
		cue += "." + strconv.Itoa(int(f*3)%3)
	}
	if f*12 < 1 {
		tr := partEntry[part]
		tr.Cue = cue
		return &tr
	}
	return &scenekit.Transition{Kind: scenekit.TransitionMorph, Seconds: 2, Cue: cue}
}

func main() {}
