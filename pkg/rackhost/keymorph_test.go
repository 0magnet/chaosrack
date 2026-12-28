package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// morphStar is a five pointed star and morphCircle a circle, as frozen.
var morphStar, morphCircle = func() (star, circle string) {
	points, round := make([]outline.Point, 10), make([]outline.Point, 200)
	for i := range points {
		s, c := math.Sincos(math.Pi * (0.5 + float64(i)/5))
		points[i] = outline.Point{c, s}
		if i%2 == 1 {
			points[i] = outline.Point{0.4 * c, 0.4 * s}
		}
	}
	for i := range round {
		s, c := math.Sincos(2 * math.Pi * float64(i) / float64(len(round)))
		round[i] = outline.Point{c, s}
	}
	c, _ := outline.CyclePolygon(points)
	return c.Encode(), outline.CycleSampled(round).Encode()
}()

// morphCycles are the two as MORPH has them, the star lined up with the circle.
func morphCycles() (circle, star *outline.Cycle) {
	circle, _ = outline.Decode(morphCircle) //nolint:errcheck // just encoded
	star, _ = outline.Decode(morphStar)     //nolint:errcheck // so is this
	return circle, star.Toward(circle)
}

func morphWave() *outline.Wave { return outline.NewWavePair(morphCycles()) }

// morphBetween is the figure at morph of the way.
func morphBetween(morph float64) *outline.Cycle {
	a, b := morphCycles()
	c := &outline.Cycle{Note: 1, Harmonics: make([][3]complex128, max(len(a.Harmonics), len(b.Harmonics)))}
	for i, from := range []*outline.Cycle{a, b} {
		for k, h := range from.Harmonics {
			for axis, x := range h {
				c.Harmonics[k][axis] += x * complex([]float64{1 - morph, morph}[i], 0)
			}
		}
	}
	return c
}

// Left against right is the circle at 0, the star at 1, and halfway the figure
// halfway between them, at the pitch of the key and as loud.
func TestMorphDrawsTheShapeBetween(t *testing.T) {
	level := 0.0
	for _, at := range []string{"0", "0.5", "1"} {
		r := outlineRack(t, "xy", attractor.OutlineFrozenID, outline.CodeJoin(morphCircle, morphStar))
		set(t, r, "syn-mrph", at)
		r.viewAngle = [3]float64{}
		r.outlineLook()
		l, rt := outlinePlay(r, sampleRate/2, 48)
		away := outlineAway(morphBetween(r.number("syn-mrph")), outline.Facing, l, rt, keysynth.Hz(48))
		loud := math.Hypot(outlineLevel(l[sampleRate/4:]), outlineLevel(rt[sampleRate/4:]))
		t.Logf("MORPH %s: %.3f off, level %.4f", at, away, loud)
		if away > 0.05 {
			t.Errorf("MORPH %s: left against right is %.3f off the figure", at, away)
		}
		if at == "0" {
			level = loud
		} else if db := 20 * math.Log10(loud/level); math.Abs(db) > 0.5 {
			t.Errorf("MORPH %s is %.2f dB from 0", at, db)
		}
	}
}

// With only one kept, MORPH goes to the model on the screen, and with only the
// second kept from the model to it. With neither it does nothing.
func TestMorphWithOneFrozenGoesToTheModel(t *testing.T) {
	alone, _ := outlinePlay(outlineRack(t, "polyhedron"), sampleRate/5, 48)
	r := outlineRack(t, "polyhedron")
	set(t, r, "syn-mrph", "1")
	if got, _ := outlinePlay(r, sampleRate/5, 48); !sameSamples(alone, got) {
		t.Error("with nothing frozen MORPH is heard")
	}
	for _, k := range []struct{ text, morph string }{{morphCircle, "1"}, {outline.CodeJoin("", morphCircle), "0"}} {
		r := outlineRack(t, "polyhedron", attractor.OutlineFrozenID, k.text)
		set(t, r, "syn-mrph", k.morph)
		r.outlineLook()
		if _, to := r.outline.Ends(); to == nil {
			t.Fatalf("%.12q has nothing to go to: %v", k.text, r.SoundErr())
		}
		got, _ := outlinePlay(r, sampleRate/5, 48)
		if a, b := outlineBuzz(alone), outlineBuzz(got); math.Abs(a/b-1) > 0.2 {
			t.Errorf("%.12q at %s: the tetrahedron has a buzz of %v, this %v", k.text, k.morph, a, b)
		}
	}
}

// outlineBuzz is how much of x is high up, against how loud it is.
func outlineBuzz(x []float32) float64 {
	x = x[len(x)/2:]
	step := make([]float32, len(x)-1)
	for i := range step {
		step[i] = x[i+1] - x[i]
	}
	return outlineLevel(step) / outlineLevel(x)
}

// Turning MORPH, an LFO on it, and taking and letting go of either curve while
// a chord is held neither click nor clip.
func TestMorphOnAHeldChordDoesNotClick(t *testing.T) {
	bend := func(x []float32) (most, peak float64) {
		for i := 2; i < len(x); i++ {
			most = max(most, math.Abs(float64(x[i])-2*float64(x[i-1])+float64(x[i-2])))
			peak = max(peak, math.Abs(float64(x[i])))
		}
		return most, peak
	}
	still := outlineRack(t, "xy", attractor.OutlineFrozenID, morphStar)
	x, _ := outlinePlay(still, sampleRate/2, 48, 52, 55)
	plain, _ := bend(x[sampleRate/10:])

	r := outlineRack(t, "polyhedron", attractor.OutlineFrozenID, morphCircle)
	all, _ := outlinePlay(r, sampleRate/2, 48, 52, 55)
	for _, kv := range [][2]string{
		{"syn-mrph", "0.5"}, {"syn-mrph", "1"}, {attractor.OutlineFrozenID, outline.CodeJoin(morphCircle, morphStar)},
		{"syn-mrph", "0.2"}, {"syn-lfot", keysynth.LFODestMorph}, {"syn-lfod", "1"}, {"syn-lfod", "0"}, {"syn-mrph", "0"},
	} {
		set(t, r, kv[0], kv[1])
		r.outlineLook()
		l, _ := outlinePlay(r, sampleRate/4)
		all = append(all, l...)
	}
	got, peak := bend(all[sampleRate/10:])
	t.Logf("bends by %.4f, the star held still by %.4f; peak %.3f", got, plain, peak)
	if got > 1.3*plain {
		t.Errorf("it bends by %v, the star held still by %v", got, plain)
	}
	if peak > 0.9 {
		t.Errorf("the chord reaches %v", peak)
	}
}

// Both curves are taken by a press each, come back from the link and a saved
// preset, and go one at a time.
func TestTwoFrozenOutlinesInLinksAndPresets(t *testing.T) {
	r := outlineRack(t, "polyhedron")
	r.StoreSet(mapStore{})
	set(t, r, attractor.OutlineFreezeID, "1", "polyhedron-p", "4", attractor.OutlineFreezeToID, "1", "syn-mrph", "0.5")
	both := r.value(attractor.OutlineFrozenID)
	from, to := outline.CodeSplit(both)
	if from == "" || to == "" || from == to {
		t.Fatalf("two presses froze %q", both)
	}
	want := func(when, text, a, b string) {
		t.Helper()
		if got := r.value(attractor.OutlineFrozenID); got != text || r.value(attractor.OutlineFreezeID) != a || r.value(attractor.OutlineFreezeToID) != b {
			t.Errorf("%s: %q, FREEZE %s, B %s", when, got, r.value(attractor.OutlineFreezeID), r.value(attractor.OutlineFreezeToID))
		}
	}
	want("frozen", both, "1", "1")
	set(t, r, synthPresetField, "both")
	r.mu.Lock()
	r.press("btn " + synthPresetSaveID)
	r.mu.Unlock()
	set(t, r, attractor.OutlineFreezeID, "0")
	want("the first let go", "~"+to, "0", "1")
	set(t, r, attractor.OutlineFreezeToID, "0")
	want("both let go", "", "0", "0")
	set(t, r, "syn-preset", "piano")
	if r.value("syn-mrph") != "0" {
		t.Error("PRST leaves MORPH up")
	}
	set(t, r, "syn-preset", keysynth.UserPresetOption("both"))
	want("the preset", both, "1", "1")
	if r.value("syn-mrph") != "0.5" {
		t.Errorf("the preset has MORPH at %s", r.value("syn-mrph"))
	}
	if _, _, _, err := r.LinkLoad("#polyhedron", false); err != nil {
		t.Fatal(err)
	}
	want("a link without them", "", "0", "0")
	if _, skipped, _, err := r.LinkLoad("#xy&yz=outline&ymph=0.25&yol="+both, false); err != nil || len(skipped) > 0 {
		t.Fatal(skipped, err)
	}
	want("a link", both, "1", "1")
	if r.value("syn-mrph") != "0.25" {
		t.Errorf("the link has MORPH at %s", r.value("syn-mrph"))
	}
}
