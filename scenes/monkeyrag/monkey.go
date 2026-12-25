package main

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// phrase is the beats one roll of the dice lasts.
const phrase = 16

// rolls are the seeds of the monkey's phrases, from takesOver on. Another
// number is another phrase, and leaves the others as they were.
var rolls = [...]int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

// toy is a model the monkey plays with: how it opens, and the knobs of its own
// there are to turn, each between two values.
type toy struct {
	model string
	// odds is how often it is taken, against the others.
	odds  int
	open  func(rng *rand.Rand, s *shot)
	knobs []knob
}

type knob struct {
	id     string
	lo, hi float64
	whole  bool // a selector, or a count
}

// The sound's own models are most of it.
var toys = []toy{
	{model: "takens", odds: 8, open: embedding("takens"), knobs: []knob{{"takens-tau", 24, 420, true}, {"takens-win", 40, 300, true}, {"takens-gain", 14, 26, false}, {"takens-smooth", 2, 14, true}, {"takens-axes", 0, 5, true}}},
	{model: "polar", odds: 7, open: embedding("polar"), knobs: []knob{{"polar-drive", 0.5, 9, false}, {"polar-win", 50, 400, true}, {"polar-map", 0, 3, true}}},
	{model: "stereo", odds: 3, open: embedding("stereo"), knobs: []knob{{"stereo-tau", 10, 300, true}, {"stereo-win", 40, 240, true}, {"stereo-width", 1, 3, false}, {"stereo-axes", 0, 2, true}}},
	{model: "takens", odds: 6, open: cells, knobs: []knob{{"takens-tau", 60, 300, true}, {"takens-gain", 30, 48, false}}},
	{model: "songsphere", odds: 1, open: func(_ *rand.Rand, s *shot) { s.set["songsphere-fade"], s.set["camera-zoom"] = 12, 18 }, knobs: []knob{{"songsphere-lag", 20, 160, true}, {"songsphere-wide", 1.5, 7, false}}},
	{model: "soundtube", odds: 1, open: func(_ *rand.Rand, s *shot) { s.set["camera-zoom"] = 15 }, knobs: []knob{{"soundtube-win", 2, 12, false}, {"soundtube-thick", 0.4, 2, false}, {"soundtube-round", 0.2, 1, false}}},
	{model: "pitchspiral", odds: 1, open: func(_ *rand.Rand, s *shot) { s.set["camera-zoom"], s.set["gradient-source"] = 45, 15 }, knobs: []knob{{"pitchspiral-link", 2, 8, true}, {"pitchspiral-rise", 0.05, 0.5, false}}},
	{model: "harmony", odds: 1, open: func(_ *rand.Rand, s *shot) { s.set["camera-zoom"] = 25 }, knobs: []knob{{"harmony-path", 3, 20, true}, {"harmony-fat", 0.3, 0.8, false}}},
	{model: "globe", odds: 2, open: smear},
	{model: "torus", odds: 1, open: smear},
	{model: "aizawa", odds: 1, open: flow},
	{model: "halvorsen", odds: 1, open: flow},
	{model: "lorenz", odds: 1, open: flow},
	{model: "hopf", odds: 1, open: figure, knobs: []knob{{"hopf-rings", 8, 40, true}, {"hopf-torus", -50, 60, true}}},
	{model: "billiard3", odds: 1, open: figure, knobs: []knob{{"billiard3-bounces", 20, 300, true}}},
}

// embedding opens the sound drawn against itself, as points more often than as
// a line.
func embedding(model string) func(*rand.Rand, *shot) {
	return func(rng *rand.Rand, s *shot) {
		if rng.Float64() < 0.75 {
			s.set["use-points"] = 1
		}
		switch model {
		case "takens":
			s.set["takens-tau"], s.set["takens-win"], s.set["takens-gain"], s.set["camera-zoom"] = between(rng, 40, 300), between(rng, 60, 220), 18, 54
		case "polar":
			s.set["polar-win"], s.set["polar-drive"], s.set["polar-map"] = between(rng, 80, 300), 3, rng.Intn(4)
		case "stereo":
			s.set["stereo-win"], s.set["stereo-tau"], s.set["stereo-gain"], s.set["stereo-width"], s.set["camera-zoom"] = between(rng, 60, 200), between(rng, 40, 200), 24, 2, 50
		}
	}
}

// cells opens four, nine or sixteen embeddings, each at settings of its own.
func cells(rng *rand.Rand, s *shot) {
	across := 2 + rng.Intn(3)
	s.set["view-n"] = map[int]int{2: 2, 3: 3, 4: 4}[across]
	s.set["use-points"], s.set["takens-gain"] = rng.Intn(3)/2, 40
	var text []string
	for i := range across * across {
		var c string
		switch rng.Intn(5) {
		case 0, 1:
			c = fmt.Sprintf(".m:polar,win:%d,drive:%d,map:%d,.gs:%d,.gc:4", 40+rng.Intn(200), 1+rng.Intn(8), rng.Intn(4), []int{4, 12}[rng.Intn(2)])
		case 2:
			c = fmt.Sprintf(".m:stereo,axes:%d,gain:42,win:%d,.gc:4", rng.Intn(3), 60+rng.Intn(120))
		default:
			c = fmt.Sprintf("win:%d,tau:%d,.gs:%d", 30+rng.Intn(260), 40+rng.Intn(400), []int{4, 12, 6}[rng.Intn(3)])
		}
		text = append(text, fmt.Sprintf("%c:%s,.ps:%.2f", 'A'+i, c, rng.Float64()))
	}
	s.set["grid-cells"] = strings.Join(text, ";")
}

// smear opens a solid that turns under a screen that keeps what was drawn on
// it, so that its colors pile up.
func smear(rng *rand.Rand, s *shot) {
	s.set["persist-trail"], s.set["gradient-source"], s.set["camera-zoom"] = 1, rng.Intn(3), 8
	s.set["palette-drift"] = 0.5 + rng.Float64()
	s.spin = [3]float64{0.1 + 0.2*rng.Float64(), 0.25 + 0.2*rng.Float64(), 0}
	s.tuned = rng.Intn(2) == 0
}

// flow opens an attractor whose color and turning are the music's.
func flow(rng *rand.Rand, s *shot) {
	s.set["trail-slider"], s.set["gradient-source"], s.set["camera-zoom"] = 9000+rng.Intn(12000), 3, 18
	s.set["use-points"] = rng.Intn(2)
	s.tuned = true
	s.spin = [3]float64{0.03, 0.12, 0}
}

// figure opens a piece of mathematics, whose color is the tune's.
func figure(_ *rand.Rand, s *shot) {
	s.set["gradient-source"], s.set["camera-zoom"], s.tuned = 3, 18, true
	s.spin = [3]float64{0.06, 0.15, 0}
}

func between(rng *rand.Rand, lo, hi float64) float64 {
	return math.Round(lo + rng.Float64()*(hi-lo))
}

// colorKnobs are the Colors module's.
var colorKnobs = []knob{{"rainbow-freq", 0.8, 5, false}, {"palette-shift", -1, 1, false}}

// colorMaps are the color maps taken, the sweep of every hue most.
var colorMaps = []int{4, 4, 4, 4, 4, 8, 8, 10, 5, 9}

// colorSources are what the colors follow in the sound's models: its brightness
// most, the way along the line, and its pitch.
var colorSources = []int{4, 4, 4, 4, 3, 3, 12}

func monkeyShots() (out []shot) {
	var last []string
	for p := range rolls {
		from := takesOver + float64(p)*phrase
		if from >= nameAgain {
			break
		}
		rng := rand.New(rand.NewSource(rolls[p])) //nolint:gosec // dice, the same every time
		for beat := from; beat < min(from+phrase, nameAgain); {
			long := float64([]int{4, 4, 6, 8}[rng.Intn(4)])
			if from+phrase-beat-long < 4 {
				long = from + phrase - beat
			}
			s := take(rng, beat, long, last)
			last = append(last, s.model)
			last = last[max(len(last)-4, 0):]
			out = append(out, s)
			beat += long
		}
	}
	return out
}

// take is the monkey at another model for long beats: one knob or two on every
// beat.
func take(rng *rand.Rand, from, long float64, before []string) shot {
	var t *toy
	for t == nil || seenLately(t, before) {
		sum := 0
		for i := range toys {
			sum += toys[i].odds
		}
		at := rng.Intn(sum)
		for i := range toys {
			if at -= toys[i].odds; at < 0 {
				t = &toys[i]
				break
			}
		}
	}
	s := shot{from: from, model: t.model, set: map[string]any{
		"gradient-colors": colorMaps[rng.Intn(len(colorMaps))],
		"gradient-source": colorSources[rng.Intn(len(colorSources))],
		"rainbow-freq":    1 + 2*rng.Float64(),
		"palette-shift":   rng.Float64(),
		"line-width":      1,
	}, pose: [3]float64{rng.Float64()*1.2 - 0.3, rng.Float64()*2 - 1, 0}, enter: way(rng)}
	t.open(rng, &s)
	turned := false
	for beat := from + 1; beat < from+long-0.5; beat++ {
		for range 1 + rng.Intn(2) {
			knobs := t.knobs
			if len(knobs) == 0 || rng.Intn(3) == 0 {
				knobs = colorKnobs
			}
			s.turns = append(s.turns, reach(rng, knobs, beat+0.5*float64(rng.Intn(2))))
		}
		switch {
		case !turned && rng.Intn(6) == 0:
			// Now and then it takes hold of the model and swings it round.
			turned = true
			s.spin[rng.Intn(2)] += 0.35 * float64(1-2*rng.Intn(2))
		case s.model != "globe" && s.model != "torus" && rng.Intn(7) == 0:
			s.turns = append(s.turns, turn{at: beat, id: "persist-trail", to: float64(rng.Intn(2))})
		}
	}
	order(s.turns)
	return s
}

// seenLately is whether t is one of the models before: the last one, or for one
// that is not an embedding any of them.
func seenLately(t *toy, before []string) bool {
	i := slices.Index(before, t.model)
	return i >= 0 && (t.odds == 1 || before[len(before)-1] == t.model)
}

func reach(rng *rand.Rand, knobs []knob, at float64) turn {
	k := knobs[rng.Intn(len(knobs))]
	to, over := k.lo+rng.Float64()*(k.hi-k.lo), 0.5+0.5*rng.Float64()
	if k.whole {
		to = math.Round(to)
		if k.hi < 10 {
			over = 0
		}
	}
	return turn{at: at, id: k.id, to: to, over: over}
}

// order sorts turns by when they start, those at once as they were.
func order(turns []turn) {
	for i := range turns {
		for j := i; j > 0 && turns[j].at < turns[j-1].at; j-- {
			turns[j], turns[j-1] = turns[j-1], turns[j]
		}
	}
}

// way is how one model gives way to the next.
func way(rng *rand.Rand) *scenekit.Transition {
	t := &scenekit.Transition{Seconds: 0.35 + 0.35*rng.Float64()}
	switch rng.Intn(9) {
	case 0:
		t.Kind = scenekit.TransitionCut
	case 1:
		t.Kind, t.Zoom = scenekit.TransitionZoom, 3
	case 2:
		t.Kind, t.Angle = scenekit.TransitionWipe, math.Pi/2*float64(rng.Intn(4))
	case 3:
		t.Kind = scenekit.TransitionPixelate
	case 4:
		t.Kind = scenekit.TransitionRipple
	case 5:
		t.Kind = scenekit.TransitionGlitch
	case 6, 7:
		t.Kind = scenekit.TransitionMask
		t.Mask = &scenekit.Mask{Shape: []string{scenekit.MaskIris, scenekit.MaskHex, scenekit.MaskClock, scenekit.MaskChecker, scenekit.MaskStar, scenekit.MaskSpiral}[rng.Intn(6)], Seed: rng.Intn(100)}
	default:
		t.Kind = scenekit.TransitionDissolve
	}
	return t
}
