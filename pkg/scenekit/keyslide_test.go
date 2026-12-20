package scenekit

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

func TestKeySlideCrossesEveryKeyInOrder(t *testing.T) {
	for _, c := range []struct {
		name  string
		slide KeySlide
		want  []int
	}{
		{"white up", KeySlide{From: 60, To: 72, Seconds: 2, Curve: CurveLinear, White: true}, []int{60, 62, 64, 65, 67, 69, 71, 72}},
		{"chromatic down", KeySlide{From: 64, To: 60, Seconds: 1, Curve: CurveLinear}, []int{64, 63, 62, 61, 60}},
		// Faster than the pointer's events: several keys an event.
		{"fast white", KeySlide{From: 48, To: 72, At: 3, Seconds: 0.25, Curve: CurveLinear, White: true}, KeySlide{From: 48, To: 72, White: true}.KeysCrossed()},
	} {
		t.Run(c.name, func(t *testing.T) {
			notes := c.slide.Notes()
			var got []int
			for i, n := range notes {
				got = append(got, n.Midi)
				if i > 0 && n.At < notes[i-1].At {
					t.Fatalf("note %d at %g before the one before it at %g", i, n.At, notes[i-1].At)
				}
				if n.At < c.slide.At || n.At > c.slide.At+c.slide.Seconds+0.15 || n.Len < 0 {
					t.Fatalf("note %+v outside the slide %+v", n, c.slide)
				}
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("keys %v, want %v", got, c.want)
			}
		})
	}
}

// At an even speed each key sounds for about its share of the slide.
func TestKeySlideEvenSpeed(t *testing.T) {
	s := KeySlide{From: 60, To: 72, At: 1, Seconds: 3, Curve: CurveLinear}
	notes := s.Notes()
	per := s.Seconds / 12
	for i, n := range notes[1 : len(notes)-1] {
		want := s.At + (float64(i)+0.5)*per
		if d := n.At - want; d < -1.0/KeySlideEventRate || d > 1.0/KeySlideEventRate {
			t.Errorf("key %d at %.3f s, want about %.3f", n.Midi, n.At, want)
		}
	}
}

func TestKeyNotesDue(t *testing.T) {
	notes := KeySlide{From: 40, To: 80, Seconds: 2, Curve: CurveLinear}.Notes()
	var all []KeyNote
	dt := 1.0 / 30
	for f := range 61 {
		in := In{T: float64(f) * dt, DT: dt}
		for _, n := range KeyNotesDue(notes, in) {
			if n.At < 0 || n.At >= dt {
				t.Fatalf("frame %d: note at %g, outside the frame", f, n.At)
			}
			n.At += in.T
			all = append(all, n)
		}
	}
	if len(all) != len(notes) {
		t.Fatalf("%d notes due over the frames, want %d", len(all), len(notes))
	}
}

// A host from before Keys reads an Out without them, and one after reads
// what a scene sends.
func TestOutKeysWire(t *testing.T) {
	b, err := json.Marshal(Out{Keys: []KeyNote{{Midi: 60, At: 0.01, Len: 0.1, Layer: 1}}, Layers: []Layer{{ListenSpeakers: true}}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"layers":[{"listen_speakers":true}],"keys":[{"midi":60,"at":0.01,"len":0.1,"layer":1}]}`
	if string(b) != want {
		t.Fatalf("got %s\nwant %s", b, want)
	}
}

// scenekit carries its own copy of the page's glide span.
func TestKeySlideSpanIsKeysynths(t *testing.T) {
	for _, dt := range []float64{-1, 0, 0.01, 0.02, 0.05, 0.15, 0.4} {
		if a, b := keySlideSpan(dt), keysynth.GlideSpan(dt); a != b {
			t.Errorf("at %g s scenekit spreads a run over %g s, keysynth over %g", dt, a, b)
		}
	}
}
