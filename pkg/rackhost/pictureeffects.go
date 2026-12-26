package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/videochain"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The effects of the Video bay's Picture and Feedback modules (pkg/videochain) on
// this rack: on the newest frame of the camera or the video, once a frame of the
// rack, for all that reads the camera.

// pictureSeqs is what the numbers of the frames made here begin at, so that none is
// taken for one of the camera's.
const pictureSeqs = 1 << 40

// pictureBank is the effects, and the frame they last made. The camera's lock
// guards it.
type pictureBank struct {
	chain   videochain.Chain
	shown   *videoin.Frame // nil with nothing on
	seq     uint64         // of the frame it was made of
	made    uint64
	as      videochain.Settings
	since   float64 // how long after the one before it came
	last    float64 // when that was, in seconds
	looked  float64
	resting float64 // how long a still picture still runs for, in seconds
}

// pictureSync puts the effects on the newest frame. Called with r.mu held, once a
// frame, after the Mod matrix has moved the knobs.
func (r *Rack) pictureSync() {
	s := attractor.PictureEffectsFrom(func(id string) (float64, bool) {
		if _, ok := r.byID[id]; !ok {
			return 0, false
		}
		return r.number(id), true
	})
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	b := &c.picture
	f := r.camRaw()
	if !s.Up() || f == nil {
		if b.shown != nil {
			*b = pictureBank{made: b.made}
		}
		return
	}
	now := float64(r.sound.now().UnixNano()) / 1e9
	first := b.shown == nil || b.shown.W != f.W || b.shown.H != f.H
	if first {
		b.last, b.looked = now-1./videoin.FPS, now
	}
	turned := first || s != b.as
	another := first || f.Seq != b.seq
	if f.Still {
		if turned || another {
			b.resting = videochain.StillSeconds
		}
		another = b.resting > 0
		b.resting -= now - b.looked
	}
	b.looked = now
	if !turned && !another {
		return
	}
	if another {
		b.since, b.last = now-b.last, now
	}
	b.made++
	b.as, b.seq = s, f.Seq
	b.shown = &videoin.Frame{
		W: f.W, H: f.H, Seq: pictureSeqs + b.made, Holes: s.Keyed(),
		Pix: b.chain.Next(f.Pix, f.W, f.H, s.Step(b.since, f.W, f.H), another),
	}
}
