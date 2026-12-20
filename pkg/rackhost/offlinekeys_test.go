package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/notesched"
)

// TestOfflineNotesQueueStartsOnItsSample: a note queued 10 ms into the
// next frame is silent before its sample and sounds after it, and a
// second queued later does not replace the first, as NotesPlay would.
func TestOfflineNotesQueueStartsOnItsSample(t *testing.T) {
	o, err := NewOffline(30)
	if err != nil {
		t.Fatal(err)
	}
	for id, v := range map[string]string{"mix-sl-ky": "1", "keys-lvl": "80", "syn-preset": "organ"} {
		if err := o.Set(id, v); err != nil {
			t.Fatal(err)
		}
	}
	const wait = sampleRate / 100
	o.NotesQueue([]notesched.Note{{Start: float64(wait) / sampleRate, Dur: 0.5, Key: 60, Velocity: 127}})
	o.NotesQueue([]notesched.Note{{Start: 0.02, Dur: 0.5, Key: 67, Velocity: 127}})
	_, l, _, err := o.Frame(16, 16, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, x := range l[:wait] {
		if x != 0 {
			t.Fatalf("sample %d is %g, before the note", i, x)
		}
	}
	peak := 0.0
	for _, x := range l[wait:] {
		peak = math.Max(peak, math.Abs(float64(x)))
	}
	if peak < 0.01 {
		t.Fatalf("the note peaks at %g", peak)
	}
	o.r.sound.mu.Lock()
	n := len(o.r.sound.keys.voices)
	o.r.sound.mu.Unlock()
	if n != 2 {
		t.Errorf("%d notes sounding, want both", n)
	}
}

// TestOfflineCaptureSpeakersDrawsTheKeys: Takens hears the capture, which
// is silent in a render with no sound fed; with the speakers in it, it
// draws the Keys.
func TestOfflineCaptureSpeakersDrawsTheKeys(t *testing.T) {
	lit := func(speakers bool) int {
		o, err := NewOffline(30)
		if err != nil {
			t.Fatal(err)
		}
		if err := o.SelectModel("takens"); err != nil {
			t.Fatal(err)
		}
		for _, s := range [][2]string{{"mix-rl-cl", "1"}, {"mix-rr-cr", "1"}, {"mix-rl-ky", "0"}, {"mix-rr-ky", "0"}, {"mix-sl-ky", "1"}, {"mix-sr-ky", "1"}, {"syn-preset", "organ"}} {
			if err := o.Set(s[0], s[1]); err != nil {
				t.Fatal(err)
			}
		}
		o.CaptureSpeakersSet(speakers)
		o.NotesQueue([]notesched.Note{{Dur: 2, Key: 57, Velocity: 127}})
		n := 0
		for range 20 {
			img, _, _, err := o.Frame(96, 96, nil, nil)
			if err != nil && img == nil {
				t.Fatal(err)
			}
			n = litPixels(img.Px)
		}
		return n
	}
	off, on := lit(false), lit(true)
	if on < 10 || on < 4*off {
		t.Fatalf("Takens lit %d pixels hearing the speakers, %d not hearing them", on, off)
	}
}
