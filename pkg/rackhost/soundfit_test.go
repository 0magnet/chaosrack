package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// chordFrame is the last frame of model key's scene two seconds into a chord on the
// Keys, with controls set on it and no other sound.
func chordFrame(t *testing.T, link string, opening bool, set ...[2]string) *rackpic.Image {
	t.Helper()
	const fps = 20
	o, err := NewOffline(fps)
	if err != nil {
		t.Fatal(err)
	}
	if opening {
		o.OpeningSet()
	}
	if _, _, _, err := o.LinkLoad(link, false); err != nil {
		t.Fatal(err)
	}
	for _, s := range set {
		if err := o.Set(s[0], s[1]); err != nil {
			t.Fatal(err)
		}
	}
	o.CaptureSpeakersSet(true)
	var notes []notesched.Note
	for _, k := range []int{48, 55, 64, 71} {
		notes = append(notes, notesched.Note{Start: 0.1, Dur: 60, Key: k, Velocity: 100})
	}
	if err := o.NotesPlay(notes); err != nil {
		t.Fatal(err)
	}
	var m *rackpic.Image
	for range 2 * fps {
		if m, _, _, err = o.Frame(480, 270, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	return m
}

// filled is the larger share of the scene's width and height the picture
// reaches over.
func filled(m *rackpic.Image) float64 {
	x, y := litReach(m.Px, m.W, m.H)
	return math.Max(2*x/float64(m.W), 2*y/float64(m.H))
}

// A chord fills the scene in the models that draw its waveform, in a rack and
// in a render. One framed by hand is drawn as it always was.
func TestAChordFillsTheScene(t *testing.T) {
	for _, key := range []string{"xy", "takens", "stereo", "polar"} {
		for _, opening := range []bool{true, false} {
			if got := filled(chordFrame(t, key, opening)); got < 0.4 || got > 1 {
				t.Errorf("%s (opening %v): a chord reaches over %.2f of the scene", key, opening, got)
			}
		}
		if got := filled(chordFrame(t, key+"&z=1", false)); got > 0.3 {
			t.Errorf("%s: a link with a zoom shows a chord over %.2f of the scene", key, got)
		}
		if got := filled(chordFrame(t, key, false, [2]string{"camera-zoom", "1"})); got > 0.3 {
			t.Errorf("%s: a scene with a zoom shows a chord over %.2f of the scene", key, got)
		}
	}
}

// The part of the scene that is lit is no small corner of the spectrogram, and
// the recurrence plot of a chord is no white square.
func TestAChordsPicturesShowIt(t *testing.T) {
	lit := func(m *rackpic.Image) float64 {
		n := 0
		for i := 0; i < len(m.Px); i += 3 {
			if max(m.Px[i], m.Px[i+1], m.Px[i+2]) > 60 {
				n++
			}
		}
		return float64(n) / float64(m.W*m.H)
	}
	for key, least := range map[string]float64{"spectrogram": 0.15, "fvf": 0.15, "recurrence": 0.01} {
		m := chordFrame(t, key, true)
		if got := lit(m); got < least || got > 0.7 {
			t.Errorf("%s: %.2f of the scene is lit", key, got)
		}
		if got := filled(m); got < 0.85 {
			t.Errorf("%s reaches over %.2f of the scene", key, got)
		}
	}
	if got := lit(chordFrame(t, "recurrence&p.rec-eps=0.2", false)); got < 0.2 {
		t.Errorf("a link's own threshold is of full scale: %.2f of the scene is lit", got)
	}
}
