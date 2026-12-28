package rackhost

import (
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The native rack draws the text of the TEXT field, still until RATE is turned.
func TestTheScanimateIsDrawn(t *testing.T) {
	r := newRack(t)
	if !slices.Contains(r.ctls[r.byID[r.modelControl()]].Options, attractor.ScanimateModel) {
		t.Skip("the catalog is from before the model")
	}
	at := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return at }
	set(t, r, r.modelControl(), attractor.ScanimateModel)
	frame := func() []uint8 {
		at = at.Add(100 * time.Millisecond)
		return slices.Clone(scenePicture(t, r, 160, 90).Px)
	}
	first := frame()
	lit := 0
	for i := 0; i+2 < len(first); i += 3 {
		if first[i] > 120 {
			lit++
		}
	}
	if lit < 100 {
		t.Errorf("%d bright pixels", lit)
	}
	if !slices.Equal(first, frame()) {
		t.Error("it moves by itself")
	}
	set(t, r, "stext-in", "OTHER WORDS")
	if other := frame(); slices.Equal(first, other) {
		t.Error("the text is not its artwork")
	}
	set(t, r, "stext-in", "", attractor.ScanimateRate, "1")
	if slices.Equal(frame(), frame()) {
		t.Error("RATE does not move it")
	}
}
