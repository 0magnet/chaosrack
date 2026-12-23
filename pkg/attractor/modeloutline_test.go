package attractor

import (
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/outline"
)

// knobsOf is model key's knobs at their defaults, but for set.
func knobsOf(key string, set map[string]float64) func(string) float64 {
	m := ModelOf(key)
	return func(id string) float64 {
		if v, ok := set[id]; ok {
			return v
		}
		return m.figureKnob(id)
	}
}

func TestModelsWithAClosedCurveHaveAnOutline(t *testing.T) {
	for _, k := range []struct {
		key   string
		set   map[string]float64
		words string
		name  string
	}{
		{"lissajou", map[string]float64{"lissajou-a": 2, "lissajou-b": 3, "lissajou-c": 5}, "", "2-3-5"},
		{"lissajou", map[string]float64{"lissajou-a": 2, "lissajou-b": 4, "lissajou-c": 2}, "", "1-2"},
		{"polyhedron", map[string]float64{"polyhedron-p": 4, "polyhedron-dim": 2}, "", "1"},
		{"polyhedron", map[string]float64{"polyhedron-p": 4, "polyhedron-q": 3}, "", "1-2-3-4"},
		{"scopetext", nil, "S", ""},
		{"graphicartist", nil, "", ""},
	} {
		c, err := ModelOutline(k.key, knobsOf(k.key, k.set), k.words)
		if err != nil {
			t.Errorf("%s %v: %v", k.key, k.set, err)
			continue
		}
		if k.name != "" && c.Name() != k.name {
			t.Errorf("%s %v is %s, want %s", k.key, k.set, c.Name(), k.name)
		}
	}
}

func TestModelsWithNoClosedCurveSayWhy(t *testing.T) {
	for _, k := range []struct{ key, words, why string }{
		{"lorenz", "", "never closes"},
		{"henon", "", "separate dots"},
		{"globe", "", "separate pieces"},
		{"gyroid", "", "too many"},
		{"quad", "", "FREEZE"},
		{"scopetext", "HELLO", "one letter"},
		{"terminal", "", "no closed curve"},
	} {
		if _, err := ModelOutline(k.key, knobsOf(k.key, nil), k.words); err == nil || !strings.Contains(err.Error(), k.why) {
			t.Errorf("%s says %v, want %q", k.key, err, k.why)
		}
	}
	for _, g := range modelGroups {
		for _, m := range g.Models {
			if c, err := ModelOutline(m.Key, knobsOf(m.Key, nil), "A"); err == nil && c.Encode() == "" {
				t.Errorf("%s has an outline that is a point", m.Key)
			}
		}
	}
}

// A C major in equal temperament, frozen from each model that draws a sound,
// is its three notes: the fourth, fifth and sixth harmonics of a cycle of four
// turns of the C.
// harmonicDB is how strong harmonic k of c is on its three axes together.
func harmonicDB(c *outline.Cycle, k int) float64 {
	sum := 0.0
	for _, h := range c.Harmonics[k-1] {
		sum += real(h)*real(h) + imag(h)*imag(h)
	}
	return 10 * math.Log10(sum)
}

// A note whose turn lies along the dimension that the quad does not draw is
// hardly in its figure, and is in the frozen one as loud as it was played.
func TestAFrozenChordKeepsTheNotesTheDrawingHides(t *testing.T) {
	const rate = 48000
	x := make([]float32, rate)
	for i := range x {
		for k, hz := range []float64{130.8128, 164.8138, 195.9977} {
			x[i] += float32(0.1 * math.Sin(2*math.Pi*hz*float64(i)/rate+float64(k)))
		}
	}
	for lag := 30.0; lag <= 180; lag += 30 {
		q := NewSoundFigure("quad").(*QuadEmbedding)
		q.Lag = lag
		for at := 0; at+800 <= rate; at += 800 {
			q.Hear([4][]float32{x[at : at+800], x[at : at+800]}, rate)
			q.FigureNext(1.0 / 60)
		}
		c, _, err := OutlineFreeze("quad", q, x, x, AudioOptions{SampleRate: rate})
		if err != nil {
			t.Errorf("at %v degrees: %v", lag, err)
			continue
		}
		for _, k := range []int{5, 6} {
			if db := harmonicDB(c, k) - harmonicDB(c, 4); math.Abs(db) > 3 {
				t.Errorf("at %v degrees harmonic %d is %.1f dB from the C", lag, k, db)
			}
		}
	}
}

func TestAFrozenCMajorIsItsThreeNotes(t *testing.T) {
	const rate = 48000
	n := rate
	x := make([]float32, n)
	for i := range x {
		for k, hz := range []float64{261.6256, 329.6276, 391.9954} {
			x[i] += float32(0.1 * math.Sin(2*math.Pi*hz*float64(i)/rate+float64(k)))
		}
	}
	for _, key := range []string{"quad", "soundtube", "takens"} {
		var f SoundFigure
		if key != "takens" {
			f = NewSoundFigure(key)
			for at := 0; at+800 <= n; at += 800 {
				f.Hear([4][]float32{x[at : at+800], x[at : at+800]}, rate)
				f.FigureNext(1.0 / 60)
			}
		}
		if !OutlineFreezes(key) {
			t.Errorf("%s does not freeze", key)
		}
		c, closing, err := OutlineFreeze(key, f, x, x, AudioOptions{SampleRate: rate})
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		code := c.Encode()
		t.Logf("%s: once round %.2f ms, moved %.1f cents, %d letters", key, 1000*closing.Seconds, closing.Cents, len(code))
		if c.Name() != "4-5-6" || c.Note != 4 {
			t.Errorf("%s is %s with the key on %d, want 4-5-6 on 4", key, c.Name(), c.Note)
		}
		for _, k := range []int{5, 6} {
			if db := harmonicDB(c, k) - harmonicDB(c, 4); math.Abs(db) > 6 {
				t.Errorf("%s has harmonic %d %.1f dB from the C, that were as loud", key, k, db)
			}
		}
		if math.Abs(closing.Seconds-4/261.6256) > 1e-4 || closing.Cents > 16 {
			t.Errorf("%s is closed at %v s, moved %v cents", key, closing.Seconds, closing.Cents)
		}
		if len(code) > outline.CodeLettersMost {
			t.Errorf("%s is %d letters", key, len(code))
		}
	}
}
