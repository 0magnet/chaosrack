package rackhost

import (
	"math"
	"strconv"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// chordFrame is the last frame of model key's scene two seconds into a chord on the
// Keys, with controls set on it and no other sound.
func chordFrame(t *testing.T, link string, seconds, w int, opening bool, set ...[2]string) *rackpic.Image {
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
	for range seconds * fps {
		if m, _, _, err = o.Frame(w, w*9/16, nil, nil); err != nil {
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

// The view stands still however loud the sound is, so that the same notes played
// softer are drawn smaller. It may stand back once, for a loud note held on.
func TestTheViewHoldsWhateverTheLoudness(t *testing.T) {
	const fps, second = 20, 20
	for _, key := range []string{"xy", "takens", "stereo", "polar"} {
		o, err := NewOffline(fps)
		if err != nil {
			t.Fatal(err)
		}
		o.OpeningSet()
		if _, _, _, err := o.LinkLoad(key, false); err != nil {
			t.Fatal(err)
		}
		if err := o.Set("auto-rotate", "0"); err != nil {
			t.Fatal(err)
		}
		o.CaptureSpeakersSet(true)
		var scales []float64
		for _, level := range []string{"80", "20", "80"} {
			if err := o.Set("keys-lvl", level); err != nil {
				t.Fatal(err)
			}
			if err := o.NotesPlay([]notesched.Note{{Start: 0, Dur: 2, Key: 57, Velocity: 100}}); err != nil {
				t.Fatal(err)
			}
			for range 2 * second {
				if _, _, _, err = o.Frame(480, 270, nil, nil); err != nil {
					t.Fatal(err)
				}
				scales = append(scales, o.CameraScale())
			}
		}
		held, moved := scales[second/2:], 0
		for i, s := range held[1:] {
			if s > held[i]*1.001 {
				t.Fatalf("%s: the view closed in from %v to %v with the sound", key, held[i], s)
			}
			if s < held[i]*0.999 {
				moved++
			}
		}
		if held[0] <= 0 || moved > 1 {
			t.Errorf("%s: the view stood back %d times", key, moved)
		}
	}
}

// The part of the spectrogram that is drawn fills the view, and the recurrence
// plot of a chord is no white square.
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
	for _, c := range []struct {
		key, fx    string
		seconds, w int // a spectrogram takes a second to cross 47 pixels
		least      float64
	}{{"spectrogram", "0", 4, 160, 0.005}, {"spectrogram", "1", 4, 160, 0.02}, {"recurrence", "0", 2, 480, 0.01}} {
		m := chordFrame(t, c.key, c.seconds, c.w, true, [2]string{attractor.WobbulatorSwitch, c.fx})
		if got := lit(m); got < c.least || got > 0.7 {
			t.Errorf("%s with the wobbulator at %s: %.2f of the scene is lit", c.key, c.fx, got)
		}
		if got := filled(m); got < 0.85 {
			t.Errorf("%s with the wobbulator at %s reaches over %.2f of the scene", c.key, c.fx, got)
		}
	}
	if got := lit(chordFrame(t, "recurrence&p.rec-eps=0.2", 2, 480, false)); got < 0.2 {
		t.Errorf("a link's own threshold is of full scale: %.2f of the scene is lit", got)
	}
}

// Every sound model that is drawn at the sound's size is framed for a note on
// the Keys in its opening view, and at full scale in a link's own.
func TestTheSoundModelsAreFramedForANote(t *testing.T) {
	for _, key := range []string{"xy", "takens", "stereo", "polar"} {
		r, _ := idleRack(t, key)
		if got := r.soundLevel(nil, 1); got != 1.0/4 {
			t.Errorf("%s opens framed for %v of full scale, want 1/4", key, got)
		}
		r.opening.off = true
		if got := r.soundLevel(nil, 1); got != 1 {
			t.Errorf("%s in a link's own view is framed for %v, want full scale", key, got)
		}
	}
}

// With no signal the sound models draw nothing, in points as in lines, and a spot
// with the beam shown at rest.
func TestTheBeamIsBlankedInSilence(t *testing.T) {
	for _, key := range []string{"xy", "takens", "stereo", "polar"} {
		r, c := idleRack(t, key)
		for _, dots := range []string{"0", "1"} {
			for rest, want := range []int{0, 1} {
				set(t, r, "use-points", dots, "beam-rest", strconv.Itoa(rest))
				looks(t, r, c, 0.2)
				if fig, _, _ := r.audioFigure(key); len(fig.Points) != want {
					t.Errorf("%s, points %s, rest %d: %d points are drawn, want %d", key, dots, rest, len(fig.Points), want)
				}
			}
		}
	}
}

// S sweeps what M keeps, so it is never on alone.
func TestSweepKeepsWhatItSweeps(t *testing.T) {
	r, _ := idleRack(t, "globe")
	set(t, r, "persist-sweep", "1")
	if r.value("persist-model") != "1" {
		t.Error("S leaves M off")
	}
	set(t, r, "persist-model", "0")
	if r.value("persist-sweep") != "0" {
		t.Error("M off leaves S on")
	}
}
