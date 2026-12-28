package attractor

import (
	"math"
	"runtime"
	"slices"
	"testing"
)

// beamFigureKeys are the models whose figure is a BeamFigure.
var beamFigureKeys = slices.DeleteFunc(slices.Clone(SoundFigures), func(key string) bool {
	_, beam := NewSoundFigure(key).(BeamFigure)
	return !beam
})

// At rest a figure stands still, in the beam look and in the solid one.
func TestBeamFiguresStandStill(t *testing.T) {
	for _, key := range beamFigureKeys {
		for _, look := range []float32{0, 1} {
			if look == 1 && !NewSoundFigure(key).Set(key+"-look", look) {
				continue
			}
			f := NewSoundFigure(key)
			f.Set(key+"-look", look)
			if s, slow := f.(interface{ Settle() }); slow {
				s.Settle() // or a picture made bit by bit is finer after ten seconds
			}
			points := func() []float64 {
				fig := f.FigureNext(1.0 / 60)
				var out []float64
				if fig.Surface != nil {
					for i, v := range fig.Surface.Verts {
						if i%5 < 3 {
							out = append(out, float64(v))
						}
					}
				}
				for _, p := range fig.Points {
					out = append(out, p[:]...)
				}
				return out
			}
			points()
			before := points()
			for range 600 {
				f.FigureNext(1.0 / 60)
				runtime.Gosched() // or in js the collector is now and then never let in
			}
			after := points()
			if len(before) == 0 || len(before) != len(after) {
				t.Fatalf("%s, look %v: %d numbers, then %d", key, look, len(before), len(after))
			}
			for i := range before {
				if math.Abs(before[i]-after[i]) > 1e-6 {
					t.Errorf("%s, look %v: moved from %v to %v in ten seconds", key, look, before[i], after[i])
					break
				}
			}
		}
	}
}

// A figure's look is the beam's unless it is set to solid, and the beam's has a
// light for every point.
func TestBeamFiguresLook(t *testing.T) {
	for _, key := range beamFigureKeys {
		f := NewSoundFigure(key)
		fig := f.FigureNext(1.0 / 60)
		_, backed := f.(BackedBeam)
		if fig.Kind != FigurePath || (fig.Surface != nil) != backed || len(fig.Lights) != len(fig.Points) || len(fig.Ages) != len(fig.Points) {
			t.Errorf("%s comes up as kind %v with %d points, %d ages and %d lights", key, fig.Kind, len(fig.Points), len(fig.Ages), len(fig.Lights))
		}
		for i, age := range fig.Ages {
			if age < 0 || age > 1 {
				t.Errorf("%s: the age at point %d is %v", key, i, age)
				break
			}
		}
		if !f.Set(key+"-look", 1) {
			continue // the beam is its only look
		}
		if fig := f.FigureNext(1.0 / 60); fig.Surface == nil {
			t.Errorf("%s has no solid look", key)
		}
	}
}

// Each note of a run of taps shorter than a tenth of a second is seen at once
// on every figure, with no sound heard, and no two alike.
func TestBeamFiguresShowTaps(t *testing.T) {
	for _, key := range beamFigureKeys {
		var seen [][]float32
		for _, note := range []int{60, 62, 64, 65, 67} {
			f := NewSoundFigure(key)
			f.FigureNext(1.0 / 60)
			KeysPressed(f, nil, []int{note})
			f.FigureNext(1.0 / 60)
			for range 4 {
				KeysPressed(f, nil, nil)
				f.FigureNext(1.0 / 60)
			}
			fig := f.FigureNext(1.0 / 60)
			picture := slices.Concat(fig.Lights, fig.Ages)
			for _, p := range fig.Points {
				picture = append(picture, float32(p[0]), float32(p[1]), float32(p[2]))
			}
			// Two notes may have the same direction nearest to theirs, the tube is
			// the sound alone, as the Video Music is, and a plate hears notes only with FOLLOW on.
			if key != "unitdist" && key != "soundtube" && key != "videomusic" && key != "vibration" && slices.ContainsFunc(seen, func(other []float32) bool { return slices.Equal(other, picture) }) {
				t.Errorf("%s: a tap of key %d looks like another", key, note)
			}
			seen = append(seen, picture)
		}
	}
}

// Links that name a knob a figure no longer has still open it.
func TestBeamFigureOldLinks(t *testing.T) {
	for _, link := range []string{"#padic&p.padic-turn=30", "#bands&p.turn=20", "#unitdist&ar=0", "harmony&z=40"} {
		if !LinkOpens(link) {
			t.Errorf("%s does not open in the model's own view", link)
		}
	}
	if LinkOpens("#lorenz&ar=0") {
		t.Error("an old link to a flow opens in its new view")
	}
}

func TestStrikeLog(t *testing.T) {
	var log StrikeLog
	log.Add(1)
	read := log.Count()
	log.Add(2)
	log.Add(3)
	if got := log.Since(&read); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("struck since: %v", got)
	}
	if got := log.Since(&read); len(got) != 0 {
		t.Errorf("struck since the last look: %v", got)
	}
}

func TestQuietNeeds(t *testing.T) {
	for _, c := range []struct {
		model          string
		opening, keyed bool
		want           string
	}{
		{"takens", true, false, ""},
		{"waterfall", true, false, ModelOf("waterfall").Needs},
		{"waterfall", false, false, ""},
		{"xfer", true, true, KeysUnheardHint},
		{"takens", false, false, ""},
		{"takens", false, true, KeysUnheardHint},
		{"songsphere", true, true, ""},
		{"lorenz", true, true, ""},
	} {
		if got := QuietNeeds(c.model, c.opening, c.keyed); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
	}
}
