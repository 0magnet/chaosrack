// Command rounds builds a slow waltz on the Looper, one part at a time: a hand
// rolling chords, a low part under it, a tune over them, and bells. Each part
// is played once on the Keys with LOOP pressed around it, as a hand would, and
// repeats from then on. Each is drawn from its own sound, large as it comes in
// and then beside the others, and at the end they are all drawn together.
//
// The Keys are in pure tuning, so that a chord is a figure that stands still.
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o rounds.wasm .
//	chaosrack render --scene rounds.wasm --duration 72 -o rounds.mp4
//
// It is not a loop, so a render gives its length.
package main

import (
	"maps"
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

const (
	beat = 2.0 / 3   // seconds, 90 beats a minute
	long = 12 * beat // the loop, four bars of three
	rest = long / 2  // what is heard repeating before the next part begins

	alone    = long / 2          // how long a part has the picture to itself
	together = 4 * (long + rest) // when they are drawn over one another
	stop     = together + 2*long // where the loop begins again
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

// The chords are D, B minor, G and A, the ratios counted from D. The e-piano at
// its own FM ratio of 1 puts out a steady level that pushes its figure aside.
var parts = []part{
	{preset: "epiano", knobs: map[string]any{"keys-lvl": 76, "syn-rato": 2, "syn-rel": 0.5, "syn-verb": 0.18}, notes: rolled()},
	{preset: "tri", knobs: map[string]any{"keys-lvl": 56, "syn-atk": 0.1, "syn-rel": 0.5}, notes: []note{
		{0, 2.9, 38, 112}, {0, 2.9, 45, 92},
		{3, 2.9, 35, 112}, {3, 2.9, 42, 92},
		{6, 2.9, 31, 116}, {6, 2.9, 43, 86},
		{9, 2.9, 33, 112}, {9, 2.9, 40, 92},
	}},
	{preset: "tri", knobs: map[string]any{"keys-lvl": 92, "syn-atk": 0.03, "syn-rel": 0.4, "syn-verb": 0.22}, notes: tune()},
	{preset: "epiano", knobs: map[string]any{"keys-lvl": 96, "syn-rel": 1.2, "syn-rato": 4, "syn-indx": 1.2, "syn-verb": 0.3}, notes: []note{
		{1.5, 2.9, 86, 58}, {2, 2.4, 93, 50},
		{4.5, 2.9, 83, 58}, {5, 2.4, 90, 50},
		{7.5, 2.9, 83, 58}, {8, 2.4, 86, 52},
		{10.5, 2.9, 85, 58}, {11, 2.4, 88, 52},
	}},
}

// rolled are the first part's chords, struck low to high and held together.
func rolled() []note {
	var out []note
	for bar, keys := range [][4]int{{50, 57, 62, 66}, {47, 54, 62, 66}, {43, 50, 59, 62}, {45, 52, 61, 64}} {
		at := float64(3 * bar)
		out = append(out, note{at, 2.9, keys[0], 78}, note{at + 0.5, 2.4, keys[1], 60},
			note{at + 1, 1.9, keys[2], 66}, note{at + 2, 0.9, keys[3], 60})
	}
	return out
}

// tune is the third part, in thirds and sixths.
func tune() []note {
	var out []note
	for _, n := range []struct {
		at, held   float64
		high, with int
	}{
		{0, 1.95, 78, 74}, {2, 0.95, 81, 78},
		{3, 1.95, 83, 78}, {5, 0.95, 81, 78},
		{6, 1.95, 79, 74}, {8, 0.95, 78, 74},
		{9, 1.95, 76, 73}, {11, 0.95, 73, 69},
	} {
		out = append(out, note{n.at, n.held, n.high, 80}, note{n.at, n.held, n.with, 58})
	}
	return out
}

// last is the chord after the loop has stopped, on the sound of ending.
var (
	last   = []note{{0, 8, 38, 70}, {0.1, 7.9, 45, 56}, {0.2, 7.8, 50, 56}, {0.3, 7.7, 57, 56}, {0.4, 7.6, 66, 60}, {0.5, 7.5, 74, 56}}
	ending = part{preset: "tri", knobs: map[string]any{"keys-lvl": 80, "syn-atk": 0.05, "syn-rel": 1.8, "syn-verb": 0.3}}
)

// begins is when part i starts to be played.
func begins(i int) float64 { return float64(i) * (long + rest) }

// score are the notes as they are played, in the scene's seconds. A part begun
// halfway through the loop plays what is on from there round.
var score = func() []scenekit.KeyNote {
	var out []scenekit.KeyNote
	for i, p := range parts {
		into := math.Mod(begins(i), long)
		for _, n := range p.notes {
			at := math.Mod(n.at*beat-into+long, long)
			out = append(out, scenekit.KeyNote{Midi: n.key, Vel: n.vel, At: begins(i) + at, Len: n.held * beat})
		}
	}
	for _, n := range last {
		out = append(out, scenekit.KeyNote{Midi: n.key, Vel: n.vel, At: stop + n.at*beat, Len: n.held * beat})
	}
	return out
}()

// words are the captions, each from its time until the next.
var words = []struct {
	at   float64
	text string
}{
	{0.4, "One hand plays."},
	{begins(0) + long - 0.4, "Press once, and it repeats."},
	{begins(1), "Play a low part over it. It repeats too."},
	{begins(1) + long, ""},
	{begins(2), "Then a tune."},
	{begins(2) + long, ""},
	{begins(3), "And bells."},
	{begins(3) + long, "Four parts, played by one person."},
	{together + 0.5, "Each shape is the sound of one part."},
	{together + 5.5, ""},
	{stop + 1.5, "chaosrack: play, press LOOP, play over it."},
	{stop + 6.5, ""},
}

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

const fade = 0.4 // seconds the words take to come and go

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{ //nolint:gosec // Credit is the author's credit, not a credential
		Title:       "Rounds",
		Credit:      "chaosrack examples",
		Description: "A slow waltz built one part at a time on the Looper, each part drawn from its own sound in its own color.",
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
	set := map[string]any{
		"syn-tune": 1, "syn-root": "d",
		"loop-rec": 0, "loop-stop": pressed(in, stop),
		"view-n": 2, "sweep-p": loops, "sweep-lo": 0, "sweep-hi": 1, "grid-ovl": 0,
		"soundtube-win": 4, "soundtube-round": 0.6, "soundtube-thick": 1.3, "soundtube-loud": 0.45, "soundtube-look": 1,
	}
	playing := 0
	for i := range parts {
		if pressed(in, begins(i)) == 1 || pressed(in, begins(i)+long) == 1 {
			set["loop-rec"] = 1
		}
		if in.T >= begins(i)-rest/2 {
			playing = i
		}
	}
	sound, from := parts[playing], begins(playing)
	if in.T >= together {
		sound, from = ending, together+rest
	}
	set["syn-preset"] = sound.preset
	// A preset turns every knob, so the part's own come a while after it.
	if in.T >= from-rest/4 {
		maps.Copy(set, sound.knobs)
	}
	// What is shown, and how near: a cell is smaller than the whole picture,
	// and a tall one narrower.
	cue, zoom := "one", zoomBeside[0]
	switch {
	case in.T >= stop:
		cue, zoom = "last", 19
		set["view-n"] = 0
	case in.T >= together:
		cue, zoom = "together", 19
		set["grid-ovl"] = 1
	case playing > 0 && in.T >= begins(playing):
		cue, zoom = strconv.Itoa(playing)+" beside", zoomBeside[playing%len(zoomBeside)]
		if in.T < begins(playing)+alone {
			cue, zoom = strconv.Itoa(playing)+" alone", 20
			set["sweep-lo"] = 1 // the last of the layers there are
		}
	case playing > 0:
		cue, zoom = strconv.Itoa(playing-1)+" beside", zoomBeside[(playing-1)%len(zoomBeside)]
	}
	set["camera-zoom"] = zoom
	round := 2 * math.Pi * scenekit.Ease((in.T-together)/(stop-together)) // once, while all are together
	return scenekit.Out{
		Layers: []scenekit.Layer{{
			Model: "soundtube", Set: set, ListenSpeakers: true,
			Pose: &[3]float64{0.38 + 0.12*math.Sin(in.T/5), -0.35 + 0.3*math.Sin(in.T/7) + round, 0},
			Fade: scenekit.Ease((in.T - stop - 5.5) / 2),
		}},
		Keys:       scenekit.KeyNotesDue(score, in),
		Transition: &scenekit.Transition{Kind: scenekit.TransitionDissolve, Seconds: 0.8, Cue: cue},
		FX:         &scenekit.Effects{Bloom: 0.35},
		Caption:    caption(in.T),
	}
}

// zoomBeside is how near one, two, three and four parts beside each other are.
var zoomBeside = [...]int{17, 12, 18, 20}

// loops is the Grid's sweep over the Looper's layers, the last one the Sound
// Tube has.
const loops = 8

func main() {}
