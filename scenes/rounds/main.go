// Command rounds plays a slow waltz of four bars on the Looper, one layer at a
// time: rolling chords, then long low notes, then a tune, then high bells.
// Each layer is played once on the Keys with LOOP pressed around it, as a hand
// would, and repeats from then on. The Grid draws every layer from its own
// sound in its own color, first side by side and at the end over one another.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o rounds.wasm .
//	chaosrack render --scene rounds.wasm --duration 68 -o rounds.mp4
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
	beat = 2.0 / 3   // seconds, 90 beats a minute
	long = 12 * beat // the loop, four bars of three
	rest = long / 2  // what a layer plays by itself before the next begins
	last = 4 * (long + rest)
	stop = last + 2*long
)

// note is a key struck at a beat of the loop and held for beats.
type note struct {
	at, held float64
	key, vel int
}

// part is one layer: the preset it is played with, the knobs turned from it,
// and its notes.
type part struct {
	preset string
	knobs  map[string]any
	notes  []note
}

var parts = []part{
	{preset: "epiano", knobs: map[string]any{"keys-lvl": 90}, notes: chords()},
	{preset: "sine", knobs: map[string]any{"keys-lvl": 90, "syn-atk": 0.09, "syn-rel": 0.7}, notes: []note{
		{0, 2.8, 38, 84}, {3, 2.8, 35, 84}, {6, 2.8, 31, 84}, {9, 2.8, 33, 84},
		// Held over the loop's end, from the last bar into the first.
		{10, 4, 57, 60}, {4, 1.8, 54, 50}, {7, 1.8, 55, 50},
	}},
	{preset: "tri", knobs: map[string]any{"keys-lvl": 90, "syn-atk": 0.025, "syn-rel": 0.35}, notes: []note{
		{0, 1.9, 78, 72}, {2, 0.9, 76, 62}, {3, 1.4, 74, 68}, {4.5, 0.45, 73, 56}, {5, 0.9, 74, 62},
		{6, 1.9, 71, 72}, {8, 0.9, 74, 62}, {9, 1.4, 76, 72}, {10.5, 0.45, 74, 56}, {11, 0.9, 73, 64},
	}},
	{preset: "epiano", knobs: map[string]any{"keys-lvl": 70, "syn-rel": 0.9}, notes: []note{
		{1.5, 0.4, 90, 58}, {1.75, 0.4, 93, 50}, {2, 0.8, 97, 56},
		{4.5, 0.4, 85, 56}, {4.75, 0.4, 90, 48}, {5, 0.8, 93, 54},
		{7.5, 0.4, 86, 56}, {7.75, 0.4, 90, 48}, {8, 0.8, 91, 54},
		{10.5, 0.4, 88, 56}, {10.75, 0.4, 93, 48}, {11, 0.8, 95, 54},
	}},
}

// chords are the first layer: Dmaj7, Bm7, Gmaj7 and A, rolled up and back.
func chords() []note {
	var out []note
	for bar, keys := range [][6]int{
		{50, 57, 61, 66, 61, 57}, {47, 54, 57, 62, 57, 54}, {43, 50, 54, 59, 54, 50}, {45, 52, 57, 61, 59, 57},
	} {
		for i, k := range keys {
			vel := 62
			if i == 0 {
				vel = 76
			}
			out = append(out, note{float64(3*bar) + float64(i)/2, 0.9, k, vel})
		}
	}
	return out
}

// begins is when layer i starts to be played.
func begins(i int) float64 { return float64(i) * (long + rest) }

// score are the notes as they are played, in the scene's seconds. A layer
// begun halfway through the loop plays what is on from there round.
var score = func() []scenekit.KeyNote {
	var out []scenekit.KeyNote
	for i, p := range parts {
		into := math.Mod(begins(i), long)
		for _, n := range p.notes {
			at := math.Mod(n.at*beat-into+long, long)
			out = append(out, scenekit.KeyNote{Midi: n.key, Vel: n.vel, At: begins(i) + at, Len: n.held * beat})
		}
	}
	return out
}()

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Rounds",
		Credit:      "chaosrack examples",
		Description: "A slow waltz built one layer at a time on the Looper, each layer drawn from its own sound in its own color.",
		Categories:  []string{"keys", "sound"},
	}
}

// pressed is 1 for the frame that time t falls in and 0 in the others, which
// is one press of a button.
func pressed(in scenekit.In, t float64) int {
	if in.T <= t+1e-6 && t+1e-6 < in.T+in.DT {
		return 1
	}
	return 0
}

func frame(in scenekit.In) scenekit.Out {
	set := map[string]any{"view-n": 2, "sweep-p": loops, "loop-rec": 0, "loop-stop": pressed(in, stop), "grid-ovl": 0, "takens-gain": 10.5,
		"camera-zoom": 66}
	sounding := 0
	for i := range parts {
		if pressed(in, begins(i)) == 1 || pressed(in, begins(i)+long) == 1 {
			set["loop-rec"] = 1
		}
		if in.T >= begins(i)-rest/2 {
			sounding = i
		}
	}
	set["syn-preset"] = parts[sounding].preset
	// A preset turns every knob, so the layer's own come a while after it.
	if in.T >= begins(sounding)-rest/4 {
		maps.Copy(set, parts[sounding].knobs)
	}
	switch {
	case in.T < long:
		set["view-n"] = 0 // nothing repeats yet, so what is played is drawn alone
	case in.T >= last:
		set["grid-ovl"] = 1
	}
	return scenekit.Out{
		Layers: []scenekit.Layer{{Model: "takens", Set: set, Pose: scenekit.Turn(in.T/40, [3]float64{0.5, 0, 0}, [3]int{0, 1, 0}), ListenSpeakers: true}},
		Keys:   scenekit.KeyNotesDue(score, in),
	}
}

// loops is the Grid's sweep over the Looper's layers, the last one Takens has.
const loops = 12

func main() {}
