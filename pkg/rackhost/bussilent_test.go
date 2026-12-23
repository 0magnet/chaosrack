package rackhost

import (
	"math"
	"testing"
)

// The machine's capture that brings nothing, or digital silence, leaves the
// rack's own sound on RACK, though no pin of its own puts it there; music in
// the capture is heard, and the Keys coming back in it late are not drawn a
// second time.
func TestTheKeysReachRackBesideASilentCapture(t *testing.T) {
	const block, late = 480, 4800
	for _, c := range []struct {
		name  string
		write func(i int, played []float32) (float32, bool) // the capture's sample i, false for none
		music bool
	}{
		{"nothing", func(int, []float32) (float32, bool) { return 0, false }, false},
		{"silence", func(int, []float32) (float32, bool) { return 0, true }, false},
		{"its own output", func(i int, played []float32) (float32, bool) {
			if i < late {
				return 0, true
			}
			return played[i-late], true
		}, false},
		{"music", func(i int, _ []float32) (float32, bool) {
			return 0.5 * float32(math.Sin(0.02*float64(i))), true
		}, true},
	} {
		f := &fakeCapture{}
		withCapture(t, f)
		r, _ := idleRack(t, "takens")
		r.mu.Lock()
		r.needCapture()
		r.mu.Unlock()
		s := r.sound
		s.mu.Lock()
		var played []float32
		var wrong float64
		for b := range 40 {
			if b == 10 {
				s.keys.down(60, 0)
			}
			if b == 20 {
				s.keys.up(60)
			}
			var p []float32
			for k := range block {
				if v, ok := c.write(b*block+k, played); ok {
					p = append(p, v, v)
				}
			}
			s.mu.Unlock()
			_ = f.write(p) //nolint:errcheck // the rack's own writer never fails
			s.mu.Lock()
			l, rt := make([]float32, block), make([]float32, block)
			s.render(l, rt)
			played = append(played, l...)
			got, _ := s.rack.window(block)
			for k := range got {
				want := l[k]
				if c.music {
					want, _ = c.write(b*block+k, nil)
				}
				// A sound under -60 dB may be read either way.
				wrong = max(wrong, math.Abs(float64(got[k]-want))-0.0011)
			}
		}
		top := float32(0)
		for _, v := range played {
			top = max(top, v)
		}
		s.mu.Unlock()
		if top < 0.05 {
			t.Fatalf("%s: the Keys play at %.4f only", c.name, top)
		}
		if wrong > 0 {
			t.Errorf("%s: RACK is %.4f off", c.name, wrong)
		}
	}
}
