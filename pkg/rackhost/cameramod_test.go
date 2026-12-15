package rackhost

import (
	"sync"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// flickerCamera gives a frame black and white in turn, a new one each
// time it is asked: as much motion as there can be.
type flickerCamera struct {
	mu  sync.Mutex
	seq uint64
}

func (c *flickerCamera) Frame() *videoin.Frame {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	f := &videoin.Frame{W: 8, H: 6, Pix: make([]byte, 4*8*6), Seq: c.seq}
	if c.seq%2 == 0 {
		for i := range f.Pix {
			f.Pix[i] = 255
		}
	}
	return f
}

func (*flickerCamera) Err() error   { return nil }
func (*flickerCamera) Close() error { return nil }

// A knob routed from the camera's motion moves while the picture changes
// and rests at its setting while CAM is off.
func TestACameraRouteMovesAKnobWithMotion(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "torus")
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	r.mod.routes["torus-R"] = modRoute{channel: "cm", level: 1}
	frames := func() float64 {
		for range 30 {
			now = now.Add(time.Second / 60)
			r.modulate("torus")
		}
		return r.mod.over["torus-R"]
	}
	if v := frames(); v != 1.5 {
		t.Fatalf("with CAM off torus-R reads %v, not its setting 1.5", v)
	}
	r.cam.mu.Lock()
	r.cam.src, r.cam.on = &flickerCamera{}, true
	r.cam.mu.Unlock()
	if v := frames(); v <= 1.5 {
		t.Errorf("with the picture flickering torus-R reads %v", v)
	}
}
