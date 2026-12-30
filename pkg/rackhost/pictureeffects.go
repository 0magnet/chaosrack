package rackhost

import (
	"runtime"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/ntsc"
	"github.com/0magnet/chaosrack/pkg/videochain"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Video bay's Broadcast (pkg/ntsc) and the effects of its Picture module
// (pkg/videochain) on this rack: on the newest frame of the camera or the video, once a
// frame of the rack, for all that reads the camera.

// pictureSeqs is what the numbers of the frames made here begin at, so that none is
// taken for one of the camera's.
const pictureSeqs = 1 << 40

// pictureBank is the effects, and the frame they last made. The camera's lock
// guards it.
type pictureBank struct {
	broadcast *ntsc.Broadcast // nil while the picture is not sent
	air       ntsc.Air
	received  []byte              // the last frame of it
	coming    chan broadcastFrame // the next, while it is worked out
	chain     videochain.Chain
	shown     *videoin.Frame // nil with nothing on
	straight  *videoin.Frame // as it is before the magnet, once it was asked for
	seq       uint64         // of the frame it was made of
	made      uint64
	as        videochain.Settings
	since     float64 // how long after the one before it came
	last      float64 // when that was, in seconds
	looked    float64
	resting   float64 // how long a still picture still runs for, in seconds
}

// broadcastFrame is a frame of the broadcast, and how many seconds it took, 0 where it
// took turns with the rack.
type broadcastFrame struct {
	pix  []byte
	took float64
}

// pictureSync puts the effects on the newest frame. Called with r.mu held, once a
// frame, after the Mod matrix has moved the knobs.
func (r *Rack) pictureSync() {
	s := r.pictureSettings()
	sent, aired := r.broadcastNow()
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	b := &c.picture
	f := r.camRaw()
	if !s.Up() && !aired || f == nil {
		if b.shown != nil {
			*b = pictureBank{made: b.made}
		}
		return
	}
	r.videoIn.inside.asked = true
	now := float64(r.sound.now().UnixNano()) / 1e9
	first := b.shown == nil || b.shown.W != f.W || b.shown.H != f.H
	if first {
		b.last, b.looked = now-1./videoin.FPS, now
	}
	if aired != (b.broadcast != nil) {
		first = true
		if !aired {
			b.broadcast = nil
		}
	}
	turned := first || s != b.as
	another := first || f.Seq != b.seq
	if aired {
		// The picture is sent over and over, whatever it does.
		if first {
			b.broadcast, b.air, b.coming = &ntsc.Broadcast{}, ntsc.Air{Frame: b.air.Frame}, nil
			b.received = f.Pix // till there is one
		}
		another = b.receive(f, sent, now, r.grid.offline) || first
	} else if f.Still {
		if turned || another {
			b.resting = s.StillSeconds()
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
	pix := f.Pix
	if aired {
		pix = b.received
	}
	b.as, b.seq = s, f.Seq
	if s.Up() {
		pix = b.chain.Next(pix, f.W, f.H, s.Step(b.since, f.W, f.H), another)
	} else {
		b.chain.Forget()
	}
	b.shown = &videoin.Frame{W: f.W, H: f.H, Seq: pictureSeqs + b.made, Holes: s.Keyed(), Pix: pix}
}

// pictureSettings are the effects' knobs as the Mod matrix has them, the levels no faster
// than is safe. Called with r.mu held.
func (r *Rack) pictureSettings() videochain.Settings {
	s := attractor.PictureEffectsFrom(func(id string) (float64, bool) {
		if _, ok := r.byID[id]; !ok {
			return 0, false
		}
		return r.number(id), true
	})
	return r.pictureCalm.Next(s, float64(r.sound.now().UnixNano())/1e9)
}

// broadcastNow is the Broadcast as the Mod matrix has it, and whether it is on. Called
// with r.mu held.
func (r *Rack) broadcastNow() (s ntsc.Settings, on bool) {
	if _, ok := r.byID[attractor.BroadcastDecoder]; !ok || !attractor.BroadcastUp(r.value) {
		return s, false
	}
	return attractor.BroadcastSettingsFrom(r.number, r.value(attractor.BroadcastDecoder)), true
}

// receive has a frame of the broadcast go by when it is time for one, with f sent as s
// says, and reports whether a new one is there. It is worked out beside the rack's own
// frames, which it would hold up, and for no more than half of the time. In a browser it
// takes turns with them. With wait the rack waits for it.
func (b *pictureBank) receive(f *videoin.Frame, s ntsc.Settings, now float64, wait bool) bool {
	if wait {
		if _, another := b.air.Next(now); !another {
			return false
		}
		b.received = b.broadcast.Next(f.Pix, f.W, f.H, s.Step(b.air.Frame))
		return true
	}
	came := false
	if b.coming != nil {
		select {
		case frame := <-b.coming:
			came, b.coming, b.received = true, nil, frame.pix
			b.air.Rest(2 * frame.took)
		default:
			return false
		}
	}
	if _, another := b.air.Next(now); another {
		b.coming = make(chan broadcastFrame, 1)
		go func(broadcast *ntsc.Broadcast, step ntsc.Step, to chan<- broadcastFrame) {
			if runtime.GOOS == "js" {
				broadcast.Pause = broadcastPause()
			}
			began := time.Now()
			frame := broadcastFrame{pix: broadcast.Next(f.Pix, f.W, f.H, step)}
			if runtime.GOOS != "js" {
				frame.took = time.Since(began).Seconds()
			}
			to <- frame
		}(b.broadcast, s.Step(b.air.Frame), b.coming)
	}
	return came
}

// broadcastPause has as much time for the browser after each 6 ms of work.
func broadcastPause() func() {
	const slice = 6 * time.Millisecond
	began := time.Now()
	return func() {
		if time.Since(began) > slice {
			time.Sleep(slice)
			began = time.Now()
		}
	}
}
