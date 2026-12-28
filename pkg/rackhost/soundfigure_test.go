package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/notesched"
)

// chordRack is an offline rack showing model, with the chord of notes just
// struck on the Keys and held for longer than any test looks.
func chordRack(t *testing.T, model string, notes ...int) *Offline {
	t.Helper()
	o, err := NewOffline(30)
	if err != nil {
		t.Fatal(err)
	}
	set(t, o.r, o.r.selector, model, "syn-preset", "sine")
	var ns []notesched.Note
	for _, k := range notes {
		ns = append(ns, notesched.Note{Key: k, Velocity: 100, Dur: 60})
	}
	o.NotesQueue(ns)
	return o
}

// framesFor draws o for secs.
func framesFor(t *testing.T, o *Offline, secs float64) {
	t.Helper()
	for end := o.FrameTime() + secs; o.FrameTime() < end; {
		if _, _, _, err := o.Frame(48, 48, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
}

// SPREAD puts each note of a chord on a row of its own, and takes it off the
// others; the speakers have the whole chord either way.
func TestSpreadDealsAChordAcrossTheRows(t *testing.T) {
	o := chordRack(t, "quad", 60, 64, 67)
	r := o.r
	set(t, r, attractor.MixSpreadID, "1")
	for _, id := range []string{"mix-rl-ky", "mix-rr-ky", "mix-ma-ky", "mix-mb-ky"} {
		if r.value(id) != "1" {
			t.Errorf("SPREAD left %s at %s", id, r.value(id))
		}
	}
	framesFor(t, o, 0.5)
	var read [2]int
	rows := [4][]float32{}
	rows[0], rows[1], rows[2], rows[3] = r.sound.fourSince(&read)
	for c, hz := range []float64{261.63, 329.63, 392} {
		x := rows[c][max(len(rows[c])-sampleRate/5, 0):]
		if got, _ := pitch(x); math.Abs(got-hz) > 5.5 {
			t.Errorf("row %d has %.1f Hz, want %.1f", c, got, hz)
		}
	}
	for _, x := range rows[3] {
		if x != 0 {
			t.Fatal("three notes reached the fourth row")
		}
	}
	set(t, r, attractor.MixSpreadID, "0")
	if r.value("mix-ma-ky") != "0" || r.value("mix-rl-cl") == "0" {
		t.Error("SPREAD off did not put the pins back")
	}
}

// Every sound figure is drawn from a chord, and at rest unless a beam draws it, with no NaN and
// inside its reach, or struck no more than a quarter past it.
func TestSoundFiguresHoldTogether(t *testing.T) {
	for _, key := range attractor.SoundFigures {
		for _, notes := range [][]int{{60, 64, 67}, nil} {
			o := chordRack(t, key, notes...)
			o.CaptureSpeakersSet(true)
			framesFor(t, o, 0.4)
			o.r.mu.Lock()
			fig, fit := o.r.soundFigure(key)
			o.r.mu.Unlock()
			blanked := notes == nil && (key == "quad" || key == "soundtube" || key == "videomusic")
			if len(fig.Points) == 0 != blanked || len(fit) == 0 {
				t.Errorf("%s of %v draws %d points", key, notes, len(fig.Points))
			}
			reach := math.Abs(fit[0][0]) * 1.25
			for _, p := range fig.Points {
				if d := math.Sqrt(p[0]*p[0] + p[1]*p[1] + p[2]*p[2]); !(d <= reach) {
					t.Fatalf("%s of %v has a point %.2f out of %.2f", key, notes, d, reach)
				}
			}
		}
	}
}
