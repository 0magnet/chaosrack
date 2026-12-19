package sceneplayer

import (
	"context"
	"math"

	"github.com/0magnet/chaosrack/pkg/scene"
)

// A playlist of scenes, each crossfading into the next as render's set
// does (scene.Set) and as the page's playlist does: the sound by equal
// power, both scenes playing through the crossfade, and the picture by the
// playlist's transition over the last picture of the scene it leaves. The
// next scene is loaded while one plays, and the playlist goes round for as
// long as it plays.

// playlist is the playlist playing and where it has got to.
type playlist struct {
	urls       []string
	index      int     // the scene playing
	each, fade float64 // seconds each plays (0 for its own length) and crosses
	step       scene.TransitionStep
	// next is the next scene once it has loaded, for entry nextIndex.
	next      *scene.Conductor
	nextIndex int
	loading   bool
	// switchAt is the clock's sample the next scene starts at, its
	// crossfade with it.
	switchAt int64
}

// listSchedule works out when the scene playing gives way to the next, and
// starts loading the next. p.mu is held.
func (p *Player) listSchedule(ctx context.Context) error {
	pl, v := p.list, p.cur
	tl, _ := v.cond.Track()
	secs, err := scene.SetPlaySeconds(v.cond.Plan(), v.cond.Source(), float64(len(tl))/float64(p.rate), pl.each)
	if err != nil {
		return err
	}
	// A scene crosses in and out, and the two must not meet.
	pl.fade = min(pl.fade, secs/2)
	pl.switchAt = v.start + int64(math.Round((secs-pl.fade)*float64(p.rate)))
	v.fadeOut = float64(pl.switchAt) / float64(p.rate)
	p.listPrepare(ctx)
	return nil
}

// listPrepare loads the scene after the one playing, in the background.
// p.mu is held.
func (p *Player) listPrepare(ctx context.Context) {
	pl := p.list
	i := (pl.index + 1) % len(pl.urls)
	if pl.loading || (pl.next != nil && pl.nextIndex == i) {
		return
	}
	pl.loading = true
	go func() {
		cond, err := p.conductorMake(ctx, pl.urls[i])
		p.mu.Lock()
		defer p.mu.Unlock()
		pl.loading = false
		if err != nil {
			if p.err == nil {
				p.err = err
			}
			return
		}
		pl.next, pl.nextIndex = cond, i
	}()
}

// listSwitch makes the next scene the one playing from now, and the one
// it leaves the tail that plays on through the crossfade. p.mu is held.
func (p *Player) listSwitch(ctx context.Context) error {
	pl := p.list
	at := p.made
	sec := float64(at) / float64(p.rate)
	p.cur.fadeOut = sec
	p.tail = p.cur
	p.cur = &voice{cond: pl.next, index: pl.nextIndex, start: at, fadeIn: sec, fadeOut: math.Inf(1)}
	pl.next, pl.index = nil, pl.nextIndex
	step := pl.step
	step.Start, step.Seconds = true, pl.fade
	p.cur.begin(&step)
	return p.listSchedule(ctx)
}
