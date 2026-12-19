// Command masks is a scene that shows every mask shape and every
// distortion a transition can ask for, then holds three split screens: a
// 77 second loop at 124 BPM in twenty parts of two bars.
//
//  1. Parts 1 to 13 each come in through a mask (Kind "mask"): venetian
//     blinds, an iris, a star, a clock, a spiral of cells, hex cells,
//     noise, a checkerboard, barn doors, a fan, a spiral, a hexagon and a
//     petal swirl drawn in petals.png, a grayscale PNG the scene carries.
//  2. Parts 14 to 17 come in by the distortions: pixelate, ripple, glitch
//     and slit scan.
//  3. Parts 18 to 20 are split screens, two layers with one mask, one of
//     them inverted (Layer.Mask): blinds of Lorenz and Thomas, an iris of
//     Clifford inside Halvorsen, and noise between Dadras and Aizawa.
//     They come in through a diamond, a radial gradient and the cells of a
//     zigzag matrix.
//
// Every change is asked for a beat early and waits for the bar, so each
// lands on a downbeat with a crash.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o masks.wasm .
//	chaosrack render --scene masks.wasm -o masks.mp4
//	chaosrack serve --scene masks.wasm
package main

import (
	_ "embed"
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenekit/synth"
)

const bpm, beatsPerPart = 124, 8

// petals is the image mask, a six petal swirl.
//
//go:embed petals.png
var petals []byte

// part is one stop: its model and settings and hues, how it comes in, the
// partner shown beside it in a split screen, and the root of its chord.
type part struct {
	model string
	set   map[string]any
	hues  [3]float64
	in    scenekit.Transition
	split *split
	root  string
}

// split is a second model sharing the screen through mask, which the
// first layer shows where it is lit and the partner where it is not.
type split struct {
	model string
	set   map[string]any
	hues  [3]float64
	mask  scenekit.Mask
}

// maskIn is a transition through mask m.
func maskIn(m scenekit.Mask) scenekit.Transition {
	return scenekit.Transition{Kind: scenekit.TransitionMask, Seconds: 1.6, Mask: &m}
}

var clifford = map[string]any{"clifford-a": -1.4, "clifford-b": 1.6, "clifford-c": 1, "clifford-d": 0.7, "density-sw": 0, "gradient-source": 1}

var tour = []part{
	{"lorenz", map[string]any{"lorenz-r": 28}, [3]float64{200, 230, 260}, maskIn(scenekit.Mask{Shape: scenekit.MaskBars, Count: 12}), nil, "a2"},
	{"thomas", map[string]any{"thomas-b": 0.16}, [3]float64{140, 170, 200}, maskIn(scenekit.Mask{Shape: scenekit.MaskIris}), nil, "f2"},
	{"aizawa", map[string]any{}, [3]float64{280, 310, 340}, maskIn(scenekit.Mask{Shape: scenekit.MaskStar, Count: 5, Soft: 0.02}), nil, "c3"},
	{"halvorsen", map[string]any{"halvorsen-a": 1.4}, [3]float64{20, 38, 55}, maskIn(scenekit.Mask{Shape: scenekit.MaskClock}), nil, "g2"},
	{"clifford", clifford, [3]float64{330, 0, 30}, maskIn(scenekit.Mask{Shape: scenekit.MaskMatrixSpiral, Count: 12, Soft: 0.05}), nil, "a2"},
	{"rossler", map[string]any{"rossler-c": 5.7}, [3]float64{90, 120, 150}, maskIn(scenekit.Mask{Shape: scenekit.MaskHex, Count: 14, Seed: 7, Soft: 0.06}), nil, "f2"},
	{"dadras", map[string]any{}, [3]float64{180, 205, 45}, maskIn(scenekit.Mask{Shape: scenekit.MaskNoise, Count: 3, Seed: 11, Soft: 0.08}), nil, "c3"},
	{"lorenz", map[string]any{"lorenz-r": 28}, [3]float64{0, 20, 45}, maskIn(scenekit.Mask{Shape: scenekit.MaskChecker, Count: 10}), nil, "g2"},
	{"thomas", map[string]any{"thomas-b": 0.19}, [3]float64{260, 300, 20}, maskIn(scenekit.Mask{Shape: scenekit.MaskBarnDoor, Angle: math.Pi / 2}), nil, "d2"},
	{"aizawa", map[string]any{}, [3]float64{100, 150, 200}, maskIn(scenekit.Mask{Shape: scenekit.MaskFan, Count: 3}), nil, "bb2"},
	{"halvorsen", map[string]any{"halvorsen-a": 1.4}, [3]float64{300, 330, 0}, maskIn(scenekit.Mask{Shape: scenekit.MaskSpiral, Count: 4, Soft: 0.04}), nil, "f2"},
	{"clifford", clifford, [3]float64{40, 60, 180}, maskIn(scenekit.Mask{Shape: scenekit.MaskPolygon, Count: 6, Angle: 0.3}), nil, "c3"},
	{"rossler", map[string]any{"rossler-c": 5.7}, [3]float64{170, 190, 300}, maskIn(scenekit.Mask{Shape: scenekit.MaskImage, Image: "petals.png", Soft: 0.06}), nil, "d2"},
	{"dadras", map[string]any{}, [3]float64{50, 20, 340}, scenekit.Transition{Kind: scenekit.TransitionPixelate, Seconds: 1.6}, nil, "bb2"},
	{"lorenz", map[string]any{"lorenz-r": 28}, [3]float64{180, 200, 220}, scenekit.Transition{Kind: scenekit.TransitionRipple, Seconds: 2}, nil, "f2"},
	{"thomas", map[string]any{"thomas-b": 0.16}, [3]float64{320, 350, 60}, scenekit.Transition{Kind: scenekit.TransitionGlitch, Seconds: 1.4}, nil, "c3"},
	{"aizawa", map[string]any{}, [3]float64{20, 200, 220}, scenekit.Transition{Kind: scenekit.TransitionSlitscan, Seconds: 2.4}, nil, "g2"},
	{"lorenz", map[string]any{"lorenz-r": 28}, [3]float64{200, 220, 240}, maskIn(scenekit.Mask{Shape: scenekit.MaskDiamond}),
		&split{"thomas", map[string]any{"thomas-b": 0.19}, [3]float64{20, 40, 60}, scenekit.Mask{Shape: scenekit.MaskBars, Count: 9, Angle: 0.35, Soft: 0.01, Phase: 0.5}}, "a2"},
	{"halvorsen", map[string]any{"halvorsen-a": 1.4}, [3]float64{180, 200, 230}, maskIn(scenekit.Mask{Shape: scenekit.MaskRadial, Soft: 0.15}),
		&split{"clifford", clifford, [3]float64{330, 10, 45}, scenekit.Mask{Shape: scenekit.MaskIris, Soft: 0.015, Phase: 0.3}}, "f2"},
	{"dadras", map[string]any{}, [3]float64{150, 175, 200}, maskIn(scenekit.Mask{Shape: scenekit.MaskMatrixZigzag, Count: 10, Soft: 0.04}),
		&split{"aizawa", map[string]any{}, [3]float64{290, 320, 350}, scenekit.Mask{Shape: scenekit.MaskNoise, Count: 2, Seed: 5, Soft: 0.1, Phase: 0.5}}, "c3"},
}

// loopBeats is the whole loop.
var loopBeats = float64(beatsPerPart * len(tour))

var song = &synth.Song{
	BPM: bpm, Beats: loopBeats,
	Parts: []*synth.Part{
		{Name: "kick", Patch: synth.Kick(), Notes: everyBar("X...x...X...x...", 36)},
		{Name: "snare", Patch: synth.Snare(), Notes: everyBar("....X.......X..x", 38)},
		{Name: "hats", Patch: synth.Hat(), Notes: everyBar("..x.x.x...x.x.xx", 72)},
		{Name: "bass", Patch: synth.Bass(), Notes: bassLine()},
		{Name: "pad", Patch: synth.Pad(), Voices: 8, Notes: chordNotes()},
		{Name: "arp", Patch: arp(), Voices: 4, Notes: arpNotes()},
		{Name: "crash", Patch: crash(), Voices: 2, Notes: crashes()},
	},
	Delay:  synth.Delay{Beats: 0.75, Feedback: 0.35, Mix: 0.2},
	Reverb: synth.Reverb{Size: 0.75, Mix: 0.3},
	Gain:   0.3,
}

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Audio: song.Audio(48000), Assets: map[string][]byte{"petals.png": petals}})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Masks",
		Credit:      "chaosrack examples",
		Description: "Every mask shape and distortion a transition can use, one per part, then split screens: blinds of Lorenz and Thomas, an iris of Clifford inside Halvorsen, and noise between Dadras and Aizawa.",
		Categories:  []string{"loop", "synth", "demo"},
		LoopSeconds: loopBeats * 60 / bpm,
		BPM:         bpm,
		Synth:       true,
	}
}

// look is a layer's model with its settings and hues.
func look(model string, set map[string]any, hues [3]float64) scenekit.Layer {
	s := map[string]any{
		"gradient-colors": 3, "gradient-source": 2, "palette-drift": 0,
		"ck-color-base-hue": hues[0], "ck-color-mid-hue": hues[1], "ck-color-top-hue": hues[2],
		"ck-color-base-lvl": 50, "ck-color-mid-lvl": 62, "ck-color-top-lvl": 78, "camera-zoom": 30,
	}
	for k, v := range set {
		s[k] = v
	}
	return scenekit.Layer{Model: model, Set: s}
}

func frame(in scenekit.In) scenekit.Out {
	beat := math.Mod(in.Phase*loopBeats, loopBeats)
	// Ask for the next part a beat early: Beats holds it for the bar.
	asked := int(math.Mod(beat+1, loopBeats)) / beatsPerPart
	p := tour[asked]
	turn := scenekit.Turn(in.Phase*float64(len(tour))/2, [3]float64{0.45, 0, 0}, [3]int{0, 1, 0})
	main := look(p.model, p.set, p.hues)
	main.Pose = turn
	layers := []scenekit.Layer{main}
	if s := p.split; s != nil {
		// The first layer shows where the mask is lit and the partner where
		// it is not. The mask breathes with the bar.
		m := s.mask
		m.Phase += 0.04 * math.Sin(beat*math.Pi/4)
		inv := m
		inv.Invert = !m.Invert
		layers[0].Mask = &m
		other := look(s.model, s.set, s.hues)
		other.Pose = scenekit.Turn(in.Phase*float64(len(tour))/2, [3]float64{0.3, 0, 0}, [3]int{0, -1, 0})
		other.Mask = &inv
		// A hair of fade keeps the first layer the shown one (the least
		// faded), so a change of its model starts the transition.
		other.Fade = 0.001
		layers = append(layers, other)
	}
	t := p.in
	t.Beats = 4
	return scenekit.Out{
		Layers:     layers,
		FX:         &scenekit.Effects{Bloom: 0.35 + 0.6*math.Exp(-song.Since("crash")*1.5)},
		Transition: &t,
	}
}

// everyBar is pattern, a bar of sixteenths, in every bar of the loop.
func everyBar(pattern string, pitch float64) []synth.Note {
	var out []synth.Note
	for bar := range int(loopBeats) / 4 {
		for _, n := range synth.Steps(pattern, pitch, 0.25) {
			n.At += float64(bar * 4)
			out = append(out, n)
		}
	}
	return out
}

// chord is the triad over root for part i: minor on A and D, major else.
func chord(root string) []float64 {
	r, _ := synth.Pitch(root)
	third := 4.0
	if root == "a2" || root == "d2" {
		third = 3
	}
	return []float64{r, r + third, r + 7}
}

// chordNotes holds each part's chord through the part.
func chordNotes() []synth.Note {
	var out []synth.Note
	for i, p := range tour {
		c := chord(p.root)
		for _, n := range []float64{c[0], c[1], c[2], c[0] + 12} {
			out = append(out, synth.Note{At: float64(i * beatsPerPart), Len: beatsPerPart - 0.2, Pitch: n + 12, Vel: 0.4})
		}
	}
	return out
}

// bassLine plays each part's root in eighths, with a push before the bar.
func bassLine() []synth.Note {
	var out []synth.Note
	for i, p := range tour {
		root, _ := synth.Pitch(p.root)
		for e := range beatsPerPart * 2 {
			at := float64(i*beatsPerPart) + float64(e)*0.5
			pitch := root
			if e%8 == 7 {
				pitch = root + 12
			}
			out = append(out, synth.Note{At: at, Len: 0.35, Pitch: pitch, Vel: 0.55 + 0.2*float64(1-e%2)})
		}
	}
	return out
}

// arpNotes runs up and down each part's chord in sixteenths, two octaves
// up.
func arpNotes() []synth.Note {
	var out []synth.Note
	order := []int{0, 1, 2, 3, 2, 1}
	for i, p := range tour {
		c := chord(p.root)
		tones := []float64{c[0], c[1], c[2], c[0] + 12}
		for s := range beatsPerPart * 4 {
			n := tones[order[s%len(order)]] + 24
			out = append(out, synth.Note{At: float64(i*beatsPerPart) + float64(s)*0.25, Len: 0.2, Pitch: n, Vel: 0.35 + 0.25*float64(1-s%2)})
		}
	}
	return out
}

// crashes marks each part's downbeat.
func crashes() []synth.Note {
	var out []synth.Note
	for i := range tour {
		out = append(out, synth.Note{At: float64(i * beatsPerPart), Len: 0.1, Pitch: 60, Vel: 0.8})
	}
	return out
}

// arp is a bright plucked square, filtered down as it decays.
func arp() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Square, Level: 0.6}, {Wave: synth.Saw, Level: 0.4, Semitones: 12.05}},
		Amp:       synth.ADSR{A: 0.002, D: 0.18, S: 0, R: 0.05},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 900, Resonance: 0.35, Env: 3},
		FilterEnv: synth.ADSR{A: 0.001, D: 0.15, S: 0},
		Gain:      0.22, Pan: 0.25,
	}
}

// crash is a long splash of high-passed noise.
func crash() synth.Patch {
	return synth.Patch{
		Osc:    []synth.Osc{{Wave: synth.Noise, Level: 1}, {Wave: synth.Square, Level: 0.08, Semitones: 37}},
		Amp:    synth.ADSR{A: 0.001, D: 1.6, S: 0},
		Filter: synth.Filter{Mode: synth.HighPass, Cutoff: 3500, Resonance: 0.2},
		Gain:   0.4, Pan: -0.2,
	}
}

func main() {}
