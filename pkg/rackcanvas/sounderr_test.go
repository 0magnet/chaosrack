package rackcanvas

import (
	"errors"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
)

// soundErrRack is a rack whose sound is off for err.
type soundErrRack struct {
	controlsurface.Rack
	err error
}

func (r soundErrRack) SoundErr() error { return r.err }

// Why the rack's sound is off, as a refused microphone, is on the status
// line until the rack stops saying it.
func TestTheRackSaysWhyItsSoundIsOff(t *testing.T) {
	c := canvasNew(t)
	if !c.soundErrTake(soundErrRack{err: errors.New("the microphone: permission refused")}) {
		t.Fatal("a new reason is not a change")
	}
	if s := c.statusText(); !strings.Contains(s, "permission refused") {
		t.Errorf("the status line says %q", s)
	}
	c.soundErrTake(soundErrRack{})
	if s := c.statusText(); strings.Contains(s, "refused") {
		t.Errorf("the status line still says %q", s)
	}
}
