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

// Whitney's Dots play by themselves only with PLAY and RUN both turned.
func TestWhitneysDotsPlay(t *testing.T) {
	for link, plays := range map[string]bool{
		"whitney":                                  false,
		"whitney&p.whitney-play=1":                 false,
		"whitney&p.whitney-run=1":                  false,
		"whitney&p.whitney-run=1&p.whitney-play=1": true,
	} {
		o := shapeRack(t, link)
		framesFor(t, o, 1)
		at := 0
		if n := len(o.r.sound.keys.strikes.Since(&at)); (n > 0) != plays {
			t.Errorf("%s: %d notes in a second", link, n)
		}
	}
}
