package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/drawnsound"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Drawn sound on this rack (attractor's moduledrawnsound.go): the picture played on
// the Mixer's SOUNDS column.

// drawnSoundVoice is the player, and the picture it has. The sound's lock guards it.
type drawnSoundVoice struct {
	player *drawnsound.Player // nil until PLAY first is on
	on     bool
	buf    []float32

	score *drawnsound.Score
	of    *videoin.Frame
	ink   drawnsound.Ink
	taken float64
}

// sounding reports whether there is any of it to hear.
func (v *drawnSoundVoice) sounding() bool { return v.player != nil && v.player.Sounding() }

// render adds the next len(out) samples.
func (v *drawnSoundVoice) render(out []float32) {
	if !v.sounding() {
		return
	}
	v.buf = grown(v.buf, len(out))
	v.player.Next(v.buf)
	for i, x := range v.buf {
		out[i] += x
	}
}

// drawnSoundSet has the player be as the module is. Called with r.mu and the sound's
// lock held.
func (r *Rack) drawnSoundSet(string) [][2]string {
	v := &r.sound.drawn
	play := r.value(attractor.DrawnSoundPlay)
	if v.on = attractor.DrawnSoundPlays(play); !v.on && v.player == nil {
		return nil
	}
	if v.player == nil {
		v.player = drawnsound.NewPlayer(sampleRate)
	}
	clock := r.sound.mat.clockNow()
	set := attractor.DrawnSoundSettings(r.number, r.value, clock)
	v.player.Set(&set)
	if !v.on {
		return nil
	}
	if to, move := attractor.DrawnSoundOnBeat(play, set.Seconds, v.player.Run(), clock); move {
		v.player.Follow(to)
	}
	r.drawnSoundTake()
	return nil
}

// drawnSoundTake has the player go over to the picture on now, if it is another or is
// heard otherwise. Called with r.mu and the sound's lock held.
func (r *Rack) drawnSoundTake() {
	v, now := &r.sound.drawn, float64(r.sound.now().UnixNano())/1e9
	ink := attractor.DrawnSoundInk(r.number, r.value)
	if v.score != nil && now-v.taken < attractor.DrawnSoundEvery && now >= v.taken {
		return
	}
	f := r.camPicture()
	another := v.score == nil || f != v.of || f == r.cam.test // which is drawn over
	if !another && ink == v.ink {
		return
	}
	if another {
		v.score, v.of = drawnsound.ScoreOf(f.Pix, f.W, f.H), f
	}
	v.ink, v.taken = ink, now
	v.player.Hear(v.score.Heard(ink))
}

// drawnSoundSync has the player follow the picture, the routed knobs and the clock.
// Called with r.mu held, once a frame.
func (r *Rack) drawnSoundSync() {
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	if r.sound.drawn.on {
		r.drawnSoundSet("")
	}
}

// drawnSoundAt is the place in the picture that is played, 0 to 1. Called with r.mu held.
func (r *Rack) drawnSoundAt() (at float64, on bool) {
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	if v := &r.sound.drawn; v.on {
		return v.player.At(), true
	}
	return 0, false
}
