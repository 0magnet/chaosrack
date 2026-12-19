// Command parameter-space is a scene: a 32 second groove in D minor that
// travels a closed path through the four parameters of Clifford's strange
// attractor, so the figure melts from shell to wings to horns to sphere and
// back, and the loop closes. The kick knocks the parameters off the path
// and the snare flares the glow.
//
// The path crosses one narrow window where the map falls into a periodic
// orbit and the picture all but vanishes. It is placed on the break at the
// end of bar 8, where the drums stop too, so the picture and the music go
// dark together, and the third part lands on the next downbeat folded into
// a kaleidoscope. The fourth dives through a feedback tunnel.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o parameter-space.wasm .
//	chaosrack render --scene parameter-space.wasm -o parameter-space.mp4
//	chaosrack serve --scene parameter-space.wasm
package main

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenekit/synth"
)

const bpm, bars = 120, 16

// breakAt is the beat the break starts on: the last two beats of bar 8.
const breakAt = 30

// pathOffset moves the path along the loop so its periodic window, a
// fortieth of the way round from its start, falls on the break.
const pathOffset = 0.455

// chords are i, VI, III and VII of D minor, a bar each.
var chords = [4][]string{
	{"d3", "f3", "a3", "c4"}, {"bb2", "d3", "f3", "a3"},
	{"f3", "a3", "c4", "e4"}, {"c3", "e3", "g3", "bb3"},
}

var song = &synth.Song{
	BPM: bpm, Beats: bars * 4,
	Parts: []*synth.Part{
		{Name: "kick", Patch: synth.Kick(), Notes: drums("X...X...X...X...", 36, 0)},
		{Name: "snare", Patch: synth.Snare(), Notes: drums("....X.......X..x", 50, 4)},
		{Name: "hats", Patch: synth.Hat(), Notes: drums("..x...x...x...xx", 72, 0)},
		{Name: "ride", Patch: ride(), Notes: drums("x.x.x.x.x.x.x.x.", 80, 8)},
		{Name: "bass", Patch: bass(), Notes: bassLine()},
		{Name: "keys", Patch: keys(), Voices: 8, Notes: stabs()},
		{Name: "arp", Patch: synth.Pluck(), Voices: 6, Notes: arpeggio()},
		{Name: "lead", Patch: lead(), Voices: 2, Notes: hook()},
		{Name: "riser", Patch: riser(), Voices: 1, Notes: []synth.Note{{At: breakAt - 6, Len: 8, Pitch: 60, Vel: 0.5}}},
	},
	Delay:  synth.Delay{Beats: 0.75, Feedback: 0.38, Mix: 0.22},
	Reverb: synth.Reverb{Size: 0.55, Mix: 0.22},
	Gain:   0.38,
}

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Audio: song.Audio(48000)})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Parameter Space",
		Credit:      "chaosrack examples",
		Description: "A D minor groove that travels a closed path through Clifford's four parameters. The picture goes dark with the break, then folds into a kaleidoscope and dives through a tunnel.",
		Categories:  []string{"loop", "synth", "groove"},
		LoopSeconds: bars * 4 * 60 / bpm,
		BPM:         bpm,
		Synth:       true,
		Controls: []scenekit.Control{
			{Name: "knock", Label: "how far the kick knocks the shape", Type: scenekit.ControlSlider, Default: 0.5, Min: 0, Max: 1},
			{Name: "fold", Label: "kaleidoscope in the third part", Type: scenekit.ControlToggle, Default: 1},
			{Name: "tunnel", Label: "feedback tunnel in the fourth part", Type: scenekit.ControlToggle, Default: 1},
		},
	}
}

// path is Clifford's a, b, c and d at phase p of the loop: a closed curve
// through a region where the map stays chaotic, but for one narrow window.
func path(p float64) (a, b, c, d float64) {
	t := 2 * math.Pi * (p - pathOffset)
	return -1.45 + 0.25*math.Sin(t),
		1.6 + 0.25*math.Sin(2*t+1.3),
		1.15 + 0.3*math.Cos(t),
		0.88 + 0.22*math.Cos(3*t+1)
}

// looks are each part's three hues, low to high: ember, ice, the
// kaleidoscope's violet and the tunnel's red to gold. Each hue drifts a
// little through its part, and the hues jump on the part's downbeat.
var looks = [4][3]float64{{8, 28, 48}, {175, 195, 215}, {270, 300, 330}, {355, 20, 45}}

func frame(in scenekit.In) scenekit.Out {
	beat := in.Phase * bars * 4
	part := int(beat/16) % 4
	kick := song.Level("kick")
	snare := math.Exp(-song.Since("snare") * 4)
	a, b, c, d := path(in.Phase)
	knock := in.Control("knock", 0.5)
	// The kick pushes a and d apart for a moment: the shape jolts and
	// settles back onto the path.
	a -= 0.05 * knock * kick
	d += 0.04 * knock * kick
	fx := &scenekit.Effects{Bloom: 0.25 + 0.7*snare}
	switch part {
	case 2:
		if in.Control("fold", 1) != 0 {
			fx.Mirror = scenekit.MirrorXY
		}
		fx.Feedback = 0.35
	case 3:
		if in.Control("tunnel", 1) != 0 {
			fx.Feedback = 0.82
			fx.Zoom = 1.03 + 0.02*kick
			fx.Turn = 0.03 * in.Beat.Sine(4)
		}
	}
	// The downbeat after the break flashes.
	if beat >= 32 && beat < 33 {
		fx.Bloom += 1.2 * (33 - beat)
	}
	look := looks[part]
	drift := 20 * scenekit.Sine(math.Mod(beat, 16)/16, 1)
	return scenekit.Out{Layers: []scenekit.Layer{{
		Model: "clifford",
		Set: map[string]any{
			"clifford-a": a, "clifford-b": b, "clifford-c": c, "clifford-d": d,
			"density-sw": 0, "gradient-colors": 3, "palette-drift": 0,
			"ck-color-base-hue": math.Mod(look[0]+drift+360, 360),
			"ck-color-mid-hue":  math.Mod(look[1]+drift+360, 360),
			"ck-color-top-hue":  math.Mod(look[2]+drift+360, 360),
			"ck-color-base-lvl": 55, "ck-color-mid-lvl": 65, "ck-color-top-lvl": 80,
		},
	}}, FX: fx}
}

// drums is pattern, a bar of sixteenths, over and over from bar from to
// the end, silent through the break.
func drums(pattern string, pitch float64, from int) []synth.Note {
	var out []synth.Note
	for bar := from; bar < bars; bar++ {
		for _, n := range synth.Steps(pattern, pitch, 0.25) {
			n.At += float64(bar * 4)
			if n.At >= breakAt && n.At < 32 {
				continue
			}
			out = append(out, n)
		}
	}
	return out
}

// bassLine plays each chord's root in a syncopated eighth figure, an octave
// jump on the and of two.
func bassLine() []synth.Note {
	var out []synth.Note
	for bar := range bars {
		root, _ := synth.Pitch(chords[bar%4][0])
		root -= 12
		for _, s := range []struct{ at, up float64 }{{0, 0}, {0.75, 0}, {1.5, 12}, {2, 0}, {2.75, 0}, {3.25, 12}, {3.5, 7}} {
			at := float64(bar*4) + s.at
			if at >= breakAt && at < 32 {
				continue
			}
			out = append(out, synth.Note{At: at, Len: 0.3, Pitch: root + s.up, Vel: 0.85})
		}
	}
	// The break: one long low note under the riser.
	r, _ := synth.Pitch("c2")
	out = append(out, synth.Note{At: breakAt, Len: 1.8, Pitch: r, Vel: 0.6})
	return out
}

// stabs are the chords on the offbeats, from the second part.
func stabs() []synth.Note {
	var out []synth.Note
	for bar := 4; bar < bars; bar++ {
		for _, at := range []float64{0.5, 1.5, 2.5, 3.5} {
			beat := float64(bar*4) + at
			if beat >= breakAt && beat < 32 {
				continue
			}
			for _, name := range chords[bar%4] {
				p, _ := synth.Pitch(name)
				out = append(out, synth.Note{At: beat, Len: 0.2, Pitch: p, Vel: 0.45})
			}
		}
	}
	return out
}

// arpeggio climbs the chord in sixteenths through the first and last parts.
func arpeggio() []synth.Note {
	var out []synth.Note
	for bar := range bars {
		if bar/4 == 1 || bar/4 == 2 {
			continue
		}
		ch := chords[bar%4]
		for i := range 16 {
			p, _ := synth.Pitch(ch[[]int{0, 1, 2, 3, 2, 1, 2, 3}[i%8]])
			out = append(out, synth.Note{At: float64(bar*4) + float64(i)*0.25, Len: 0.2, Pitch: p + 12, Vel: 0.35 + 0.1*float64(i%4)/3})
		}
	}
	return out
}

// hook is the lead's four bar phrase, in the second part with an answer
// and in the third and fourth twice over.
func hook() []synth.Note {
	phrase := synth.Melody("a4 . . c5 . d5 . . f5 - e5 . d5 . c5 . "+
		"d5 - - - . . a4 . bb4 . a4 . f4 . g4 . "+
		"a4 . . c5 . d5 . . f5 - g5 . a5 - g5 . "+
		"e5 - - - - - . . c5 . d5 . e5 . g5 .", 0.25)
	var out []synth.Note
	for _, start := range []float64{16, 32, 48} {
		for _, n := range phrase {
			n.At += start
			if n.At >= breakAt && n.At < 32 {
				continue
			}
			out = append(out, n)
		}
	}
	return out
}

// bass is a round square and saw under a low pass that snaps open.
func bass() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Saw, Level: 0.5}, {Wave: synth.Square, Level: 0.45, Semitones: -12}, {Wave: synth.Sine, Level: 0.4, Semitones: -12}},
		Amp:       synth.ADSR{A: 0.002, D: 0.15, S: 0.7, R: 0.06},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 180, Resonance: 0.65, Env: 3.2, KeyTrack: 0.4},
		FilterEnv: synth.ADSR{A: 0.001, D: 0.14, S: 0.05, R: 0.1},
		Gain:      0.9,
	}
}

// keys is a short, bright chord stab.
func keys() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Saw, Level: 0.35, Semitones: -0.06}, {Wave: synth.Saw, Level: 0.35, Semitones: 0.06}},
		Amp:       synth.ADSR{A: 0.003, D: 0.2, S: 0, R: 0.12},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 1400, Resonance: 0.3, Env: 1.5, KeyTrack: 0.5},
		FilterEnv: synth.ADSR{A: 0.001, D: 0.12, S: 0},
		Gain:      0.32, Pan: 0.2,
	}
}

// lead is a singing detuned square and saw with a slow attack on the filter.
func lead() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Square, Level: 0.4}, {Wave: synth.Saw, Level: 0.4, Semitones: 0.1}, {Wave: synth.Sine, Level: 0.3, Semitones: 12}},
		Amp:       synth.ADSR{A: 0.01, D: 0.3, S: 0.75, R: 0.3},
		Filter:    synth.Filter{Mode: synth.LowPass, Cutoff: 900, Resonance: 0.45, Env: 2.2, KeyTrack: 1},
		FilterEnv: synth.ADSR{A: 0.04, D: 0.5, S: 0.35, R: 0.3},
		Gain:      0.42, Pan: -0.15,
	}
}

// ride is a soft, longer metallic tick for the second half.
func ride() synth.Patch {
	return synth.Patch{
		Osc:    []synth.Osc{{Wave: synth.Noise, Level: 0.8}, {Wave: synth.Square, Level: 0.1, Semitones: 31}},
		Amp:    synth.ADSR{A: 0.001, D: 0.22, S: 0},
		Filter: synth.Filter{Mode: synth.HighPass, Cutoff: 5500, Resonance: 0.3},
		Gain:   0.3, Pan: -0.35,
	}
}

// riser is noise through a band pass that sweeps up into the break.
func riser() synth.Patch {
	return synth.Patch{
		Osc:       []synth.Osc{{Wave: synth.Noise, Level: 1}},
		Amp:       synth.ADSR{A: 2.6, D: 0.1, S: 1, R: 0.15},
		Filter:    synth.Filter{Mode: synth.BandPass, Cutoff: 400, Resonance: 0.5, Env: 4},
		FilterEnv: synth.ADSR{A: 3.2, D: 0.1, S: 1, R: 0.1},
		Gain:      0.35,
	}
}

func main() {}
