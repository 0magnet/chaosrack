package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/differentialmotion"
)

// The dots' notes sound on the Keys, and light them as a played key does.
func TestFigureNotesSoundOnTheKeys(t *testing.T) {
	r, _ := idleRack(t, "lorenz")
	r.mu.Lock()
	r.figureNotes(nil)
	quiet := len(r.sound.keys.voices)
	r.figureNotes([]differentialmotion.Strike{{Key: 60, Level: 0.7}, {Key: 64, Wait: 0.01, Level: 0.7}})
	r.mu.Unlock()
	if n := len(r.sound.keys.voices); quiet != 0 || n != 2 {
		t.Errorf("%d voices without notes and %d with two", quiet, n)
	}
	if at := 0; len(r.sound.keys.strikes.Since(&at)) != 2 {
		t.Error("the notes were not struck")
	}
}

// Whitney's Dots play by themselves only with PLAY and RUN both turned. The
// knobs are given as routed ones, which need no panel.
func TestWhitneysDotsPlay(t *testing.T) {
	for _, c := range []struct {
		run, play float64
		plays     bool
	}{{0, 0, false}, {0, 1, false}, {1, 0, false}, {1, 1, true}} {
		o, err := NewOffline(30)
		if err != nil {
			t.Fatal(err)
		}
		r := o.r
		for end := o.FrameTime() + 1; o.FrameTime() < end; {
			framesFor(t, o, 0.03)
			r.mu.Lock()
			over := r.mod.over
			r.mod.over = map[string]float64{
				"whitney-dots": 48, "whitney-phase": 0.335, "whitney-spread": 1, "whitney-low": 36,
				"whitney-run": c.run, "whitney-play": c.play,
			}
			r.soundFigure("whitney")
			r.mod.over = over
			r.mu.Unlock()
		}
		at := 0
		if n := len(r.sound.keys.strikes.Since(&at)); (n > 0) != c.plays {
			t.Errorf("run %v, play %v: %d notes in a second", c.run, c.play, n)
		}
	}
}
