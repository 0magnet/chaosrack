package rackhost

import (
	"math"
	"testing"
	"time"
)

// With the rack's own sound left out of the capture, RACK is the rest of the
// machine and the speakers together, as they are made; ECHO asks for the
// capture with everything instead.
func TestTheRacksOwnSoundIsAddedToACaptureWithoutIt(t *testing.T) {
	const block = 480
	f := &fakeCapture{}
	withCapture(t, f)
	old := startCaptureApart
	t.Cleanup(func() { startCaptureApart = old })
	startCaptureApart = func(source string, write func([]float32) error, apart func(bool)) (func(), error) {
		apart(true)
		return f.start(source, write)
	}
	r, _ := idleRack(t, "takens")
	r.mu.Lock()
	r.needCapture()
	r.mu.Unlock()
	s := r.sound
	var wrong, top float64
	for b := range 40 {
		s.mu.Lock()
		if b == 10 {
			s.keys.down(60, 0)
		}
		s.mu.Unlock()
		p := make([]float32, 2*block)
		for i := range p {
			p[i] = 0.25
		}
		_ = f.write(p) //nolint:errcheck // the rack's own writer never fails
		s.mu.Lock()
		l, rt := make([]float32, block), make([]float32, block)
		s.render(l, rt)
		got, _ := s.rack.window(block)
		s.mu.Unlock()
		if b < 5 {
			continue // the capture's queue fills
		}
		for k := range got {
			top = max(top, math.Abs(float64(l[k])))
			wrong = max(wrong, math.Abs(float64(got[k]-l[k])-0.25))
		}
	}
	if top < 0.05 || wrong > 0.0011 {
		t.Errorf("the Keys play at %.3f, and RACK is %.4f off them and the capture together", top, wrong)
	}
	set(t, r, "mixer-echo", "1")
	if !s.capt.echo {
		t.Error("ECHO is not on")
	}
	r.mu.Lock()
	r.needCapture()
	r.mu.Unlock()
	if s.capt.apart.Load() {
		t.Error("ECHO is on and the rack's own sound is still left out")
	}
}

// aheadSpeaker is a player with so much waiting to be heard.
type aheadSpeaker struct {
	fakeSpeaker
	ahead time.Duration
}

func (a *aheadSpeaker) Latency() time.Duration { return a.ahead }

// A sound is drawn before it is heard, by drawnAheadMost at most: no more
// than the rest of what the player keeps ahead is held back.
func TestASoundIsDrawnAheadOfItsPlayer(t *testing.T) {
	r, c := idleRack(t, "takens")
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	s.told, s.filled = true, c.now()
	for _, w := range []struct {
		ahead time.Duration
		held  int
	}{{30 * time.Millisecond, 0}, {50 * time.Millisecond, sampleRate / 100}, {200 * time.Millisecond, 16 * sampleRate / 100}} {
		s.speaker = &aheadSpeaker{ahead: w.ahead}
		s.leadSet()
		if s.rack.lead != w.held || s.heardLead != int(w.ahead.Seconds()*sampleRate) {
			t.Errorf("%v ahead: %d samples held back and %d to be heard, want %d held back", w.ahead, s.rack.lead, s.heardLead, w.held)
		}
	}
}
