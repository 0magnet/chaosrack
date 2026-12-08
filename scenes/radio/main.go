// Command radio is a scene for a stream it does not make: a radio station,
// or any music the host plays it. It holds one of the models drawn from sound
// for a while, then moves to the next on a strong beat, so the change lands
// with the music. Its glow swells with the level and pulses on the beat, and
// the embeddings leave trails.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o radio.wasm .
//	chaosrack render --scene radio.wasm --audio-file song.flac -o song.mp4
//
// In the page, with the audio rack and a stream:
//
//	chaosrack serve --stream <url> --scene radio.wasm
package main

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// look is one model as the scene shows it.
type look struct {
	model string
	set   map[string]any
	// trails says the model is a figure drawn in space, which the feedback
	// leaves trails behind and the scene turns, rather than a surface that
	// scrolls, which feedback would only smear.
	trails bool
}

var looks = []look{
	{model: "takens", trails: true},
	{model: "spectrogram", set: map[string]any{"spect-dft": 5, "spect-ovl": 90, "camera-zoom": 28}},
	{model: "waterfall", set: map[string]any{"wfall-range": 50, "wfall-depth": 1.6, "camera-zoom": 22}},
	{model: "stereo", trails: true},
	{model: "rta", set: map[string]any{"rta-frac": 2, "rta-avg": 1, "rta-hold": 10}},
	{model: "polar", trails: true},
	{model: "recurrence", set: map[string]any{"camera-zoom": 30}},
	{model: "xy", trails: true},
}

const (
	// fadeSeconds is how long one look takes to give way to the next.
	fadeSeconds = 2.0
	// strongBeat is how sure of a beat, and how loud, a moment must be for
	// the scene to change on it.
	strongBeat = 0.6
	// lateBy is how much longer than hold a look is kept waiting for a
	// strong beat before it changes anyway.
	lateBy = 1.5
)

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Radio",
		Credit:      "chaosrack examples",
		License:     "MIT",
		Description: "The models drawn from sound in turn, changing on a strong beat, for a stream or a recording the host plays.",
		Categories:  []string{"audio models", "live"},
		Controls: []scenekit.Control{
			{Name: "hold", Label: "seconds on each", Type: scenekit.ControlSlider, Default: 20, Min: 6, Max: 90},
			{Name: "follow", Label: "change on a beat", Type: scenekit.ControlToggle, Default: 1},
			{Name: "order", Type: scenekit.ControlChoice, Options: []string{"in turn", "at random"}},
			{Name: "glow", Type: scenekit.ControlSlider, Default: 0.5, Min: 0, Max: 1},
		},
	}
}

// show is the two layers the looks take turns in. A host keeps a rack for
// each layer, and a surface such as the spectrogram draws from its history,
// so the next look is put in the hidden layer as soon as that layer is free,
// and has its history by the time it is shown.
var show struct {
	slot    [2]int // the look in each layer
	top     int    // the layer shown
	since   float64
	loaded  bool // the hidden layer has the look after this one
	started bool
}

func frame(in scenekit.In) scenekit.Out {
	heard := in.Sound[scenekit.SoundIn]
	random := in.Controls["order"] == 1
	if !show.started || in.T < show.since {
		// The start, or a seek back to before the look began: no fade in.
		show.slot = [2]int{0, next(0, random, in.Frame)}
		show.top, show.since, show.started, show.loaded = 0, in.T-fadeSeconds, true, true
	}
	hold := in.Controls["hold"]
	up := in.T - show.since
	strong := in.Beat.On*heard.Level >= strongBeat*strongBeat && in.Beat.Confidence > 0.3
	if up >= hold && (in.Controls["follow"] == 0 || strong || up >= hold*lateBy) {
		show.top, show.since, show.loaded, up = 1-show.top, in.T, false, 0
	}
	fade := math.Min(up/fadeSeconds, 1)
	other := 1 - show.top
	if fade == 1 && !show.loaded {
		// The look before is gone: the hidden layer takes the one after.
		show.slot[other] = next(show.slot[show.top], random, in.Frame)
		show.loaded = true
	}
	cur := looks[show.slot[show.top]]
	out := scenekit.Out{FX: effects(cur, in.Controls["glow"], heard.Level, in.Beat.On)}
	out.Layers = make([]scenekit.Layer, 2)
	out.Layers[show.top] = layer(cur, in, 1-fade)
	out.Layers[other] = layer(looks[show.slot[other]], in, fade)
	return out
}

// next is the look after n: the following one, or one picked at random that
// is not n.
func next(n int, random bool, seed int) int {
	if !random {
		return (n + 1) % len(looks)
	}
	h := (seed*7919 + n*104729) % (len(looks) - 1)
	if h < 0 {
		h += len(looks) - 1
	}
	return (n + 1 + h) % len(looks)
}

// layer is l, turned slowly if it is a figure, faded by fade.
func layer(l look, in scenekit.In, fade float64) scenekit.Layer {
	ly := scenekit.Layer{Model: l.model, Listen: scenekit.SoundIn, Set: l.set, Fade: fade, Blend: scenekit.BlendOver}
	if l.trails {
		ly.Pose = &[3]float64{0.3 * math.Sin(in.T/23), in.T / 40, 0}
	}
	return ly
}

// effects is the glow for l: bloom that swells with the level and pulses on
// the beat, and for a figure, trails drifting outward.
func effects(l look, glow, level, beat float64) *scenekit.Effects {
	if glow == 0 {
		return nil
	}
	fx := &scenekit.Effects{Bloom: glow * (0.3 + 0.6*level + 0.4*beat)}
	if l.trails {
		fx.Feedback = 0.6 + 0.3*glow
		fx.Zoom = 1.004
		fx.Turn = 0.002
	}
	return fx
}

func main() {}
