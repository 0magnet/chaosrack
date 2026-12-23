// Command adrift plays one bar over and over while a voltage from the Wander
// module moves its tone, and draws that voltage as a scope would. The voltage
// follows a chaotic flow, so the bar never sounds the same twice. Then LOOP
// holds the flow on a closed path as long as the bar, and it does, exactly.
// Let go, it comes apart again. Only LOOP is turned.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o adrift.wasm .
//	chaosrack render --scene adrift.wasm --duration 63 -o adrift.mp4
//
// It is not a loop, so a render gives its length.
package main

import (
	"maps"
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

const (
	step = 0.5      // seconds between notes
	bar  = 8 * step // which is once round the flow's first loop, of two turns
	// rate is Wander's RATE, in semitones from a turn a second: half a turn.
	rate = -12
	// fast is the dim figure's, 32 turns a second.
	fast = 60
	// beam is the layer whose rack plays the notes.
	beam = 1

	held  = 4 * bar       // LOOP goes from free to 1
	freed = held + 4*bar  // and back
	again = freed + 4*bar // and to 1 once more
	end   = again + 2*bar // the last chord
)

// The figure is the same in every bar, so that only the voltage changes it.
// A low note under it, a bar long, changes only where LOOP is turned.
var (
	figure = [8]int{62, 69, 74, 78, 81, 78, 74, 69}
	stress = [8]int{84, 66, 72, 66, 78, 66, 72, 62}
	low    = [4]int{38, 35, 43, 45} // free, held, let go, held again
)

// score are the notes, in the scene's seconds.
var score = func() []scenekit.KeyNote {
	var out []scenekit.KeyNote
	for b := range int(end / bar) {
		from := float64(b) * bar
		out = append(out, scenekit.KeyNote{Layer: beam, Midi: low[b/4], Vel: 92, At: from, Len: bar - 0.1})
		for i, n := range figure {
			out = append(out, scenekit.KeyNote{Layer: beam, Midi: n, Vel: stress[i], At: from + float64(i)*step, Len: 0.9 * step})
		}
	}
	for i, n := range []int{38, 45, 57, 62, 66, 74} {
		out = append(out, scenekit.KeyNote{Layer: beam, Midi: n, Vel: 76 - 3*i, At: end + 0.09*float64(i), Len: 4.5})
	}
	return out
}()

// words are the captions, each from its time until the next.
var words = []struct {
	at   float64
	text string
}{
	{0.6, "One bar, over and over."},
	{4.6, "The beam moves its tone."},
	{9, "It never takes the same way twice."},
	{14, ""},
	{held, "Now hold it on a loop."},
	{held + 6, "Every bar is the same."},
	{held + 12, ""},
	{freed, "Let it go."},
	{freed + 5, "It drifts, and comes apart."},
	{freed + 12, ""},
	{again, "And back."},
	{again + 5, ""},
	{end + 0.8, "chaosrack: the WANDER module"},
	{end + 6, ""},
}

const fade = 0.4 // seconds the words take to come and go

// caption is the words at time t, brought in and out.
func caption(t float64) *scenekit.Caption {
	for i := len(words) - 1; i >= 0; i-- {
		w := words[i]
		if t < w.at {
			continue
		}
		if w.text == "" {
			return nil
		}
		out := (t - w.at) / fade
		if i+1 < len(words) {
			out = min(out, (words[i+1].at-t)/fade)
		}
		return &scenekit.Caption{Text: w.text, Size: 0.95, Fade: 1 - min(max(out, 0), 1)}
	}
	return nil
}

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Adrift",
		Credit:      "chaosrack examples",
		Description: "One bar whose tone follows a chaotic voltage, drawn as on a scope: wandering, held on a loop, and let go.",
		Categories:  []string{"keys", "sound", "chaos"},
	}
}

func frame(in scenekit.In) scenekit.Out {
	loop := 0
	if in.T >= held && in.T < freed || in.T >= again {
		loop = 1
	}
	// What the dim figure and the bright beam share: the flow, X across and Z up.
	scope := func(more map[string]any) map[string]any {
		set := map[string]any{
			"wander-flow": "lorenz", "wander-loop": loop,
			"mix-rl-cl": 0, "mix-rr-cr": 0, "mix-rl-wx": 1, "mix-rr-wz": 1,
			"xy-win": 250, "xy-gain": 1, "phosphor": 1,
		}
		maps.Copy(set, more)
		return set
	}
	dark := math.Max(1-scenekit.Ease(in.T/1.5), scenekit.Ease((in.T-end-5)/2))
	return scenekit.Out{
		Layers: []scenekit.Layer{{
			// The same flow run fast, as a scope draws a tone: every place it goes.
			Model: "xy",
			Set:   scope(map[string]any{"wander-rate": fast, "xy-persist": 0.9, "line-width": 2}),
			Pose:  &[3]float64{},
			Fade:  1 - 0.3*(1-dark),
		}, {
			Model: "xy",
			Blend: "add",
			Set: scope(map[string]any{
				"wander-rate": rate, "xy-persist": 0.98, "line-width": 5,
				// To the notes: X the filter, Z where the string is struck.
				"syn-wxt": "filter", "syn-wxd": 0.9, "syn-wzt": "strk", "syn-wzd": 0.7,
				"keys-lvl": 88, "syn-str": 1, "syn-wave": 0.25, "syn-shape": "sawtooth",
				"syn-atk": 0.004, "syn-dec": 1.6, "syn-sus": 0.25, "syn-rel": 0.5,
				"syn-brgt": 9, "syn-dark": 5, "syn-fdec": 0.6, "syn-reso": 2.5,
				// Nothing else of the sound drifts.
				"syn-verb": 0.25, "syn-uni": 0, "syn-pan": 0,
			}),
			Pose: &[3]float64{},
			Fade: dark,
		}},
		Keys:    scenekit.KeyNotesDue(score, in),
		FX:      &scenekit.Effects{Bloom: 0.5},
		Caption: caption(in.T),
	}
}

func main() {}
